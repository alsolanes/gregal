package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"time"

	"gregal/internal/news"
)

// Share the bounded poller across tabs. The store is still keyed by the
// caller's exact profile, never by IDs or paths supplied in the request.
func (h *Hub) newsroom() *news.Service {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.news == nil {
		h.news = news.New(news.Source(newsHTTPClient()))
	}
	return h.news
}

func newsHTTPClient() *http.Client {
	return &http.Client{
		Timeout:   14 * time.Second,
		Transport: &http.Transport{DialContext: logoDialContext, TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 10 * time.Second, IdleConnTimeout: 60 * time.Second, MaxIdleConnsPerHost: 3},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > 1 || req.URL.Scheme != "https" || req.URL.Host != via[0].URL.Host || req.URL.Path != via[0].URL.Path || req.URL.User != nil {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}
}

// The desk does not use a model or take the project's execution lock.
// Never create an account, a wind or a file just to check the schedule.
func (s *Server) newsLoop(ctx context.Context) {
	if ExternalJobScheduler() {
		return
	}
	service := s.Hub().newsroom()
	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		func() {
			defer recoverGo("newsLoop")
			if s.goalDir != "" {
				service.Due(ctx, s.goalDir)
			}
			if s.users != nil {
				for _, name := range s.users.Noms() {
					if ctx.Err() != nil {
						return
					}
					root := userStateDir(s.cfgPath, name)
					service.Due(ctx, root)
				}
			}
		}()
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (s *Server) handleNews(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	root := s.windStateDir()
	if root == "" || !filepath.IsAbs(root) {
		http.Error(w, "storage", http.StatusServiceUnavailable)
		return
	}
	service := s.Hub().newsroom()
	var d news.Desk
	var err error
	switch r.Method {
	case http.MethodGet:
		// Opening the desk also catches up after sleep or on embedded
		// servers that do not run the desktop background loop.
		d, err = service.Open(context.Background(), root)
	case http.MethodPost:
		var c news.Command
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		dec.DisallowUnknownFields()
		if dec.Decode(&c) != nil || dec.Decode(new(any)) != io.EOF {
			http.Error(w, "invalid", 400)
			return
		}
		d, err = service.Change(root, c)
	default:
		http.Error(w, "GET or POST", http.StatusMethodNotAllowed)
		return
	}
	if err != nil {
		status := http.StatusBadRequest
		switch {
		case errors.Is(err, news.ErrStorage):
			status = 500
		case errors.Is(err, news.ErrMissing):
			status = 404
		case errors.Is(err, news.ErrCooling):
			status = 429
			w.Header().Set("Retry-After", "30")
		case errors.Is(err, news.ErrConflict), errors.Is(err, news.ErrFull), errors.Is(err, news.ErrDuplicate):
			status = 409
		}
		http.Error(w, err.Error(), status)
		return
	}
	tag := d.ETag()
	w.Header().Set("ETag", tag)
	if r.Method == http.MethodGet && r.Header.Get("If-None-Match") == tag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	writeJSON(w, d)
}
