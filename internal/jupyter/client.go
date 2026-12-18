package jupyter

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// Client parla amb un Jupyter Server per la seva API REST i el websocket de
// cada kernel (protocol de missatges v5 en JSON, el mateix que fa servir
// JupyterLab). El token va a la capçalera, mai a l'URL.
type Client struct {
	Base  *url.URL
	Token string
	HTTP  *http.Client
}

// NewClient fa un client per a base (http://127.0.0.1:8888/).
func NewClient(base, token string) (*Client, error) {
	u, err := url.Parse(strings.TrimRight(base, "/") + "/")
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, fmt.Errorf("jupyter: invalid server URL %q", base)
	}
	u.RawQuery, u.Fragment = "", ""
	return &Client{Base: u, Token: token, HTTP: &http.Client{Timeout: 20 * time.Second}}, nil
}

func (c *Client) endpoint(p string) string {
	u := *c.Base
	u.Path = path.Join(c.Base.Path, p)
	return u.String()
}

func (c *Client) do(ctx context.Context, method, p string, body, out any) error {
	var rd io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.endpoint(p), rd)
	if err != nil {
		return err
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "token "+c.Token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode/100 != 2 {
		msg := strings.TrimSpace(string(raw))
		var e struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(raw, &e) == nil && e.Message != "" {
			msg = e.Message
		}
		if len(msg) > 300 {
			msg = msg[:300]
		}
		return fmt.Errorf("jupyter %s %s: %s %s", method, p, resp.Status, msg)
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}

// Ping diu si el servidor respon i accepta el token.
func (c *Client) Ping(ctx context.Context) error {
	return c.do(ctx, http.MethodGet, "api/status", nil, nil)
}

// Session és la sessió del servidor que lliga un notebook al seu kernel.
type Session struct {
	ID     string `json:"id"`
	Path   string `json:"path"`
	Kernel struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"kernel"`
}

// Session torna la sessió del notebook relPath (relatiu a l'arrel del
// servidor, amb /), i la crea si no n'hi ha. Si VS Code o JupyterLab ja hi
// tenen el fitxer obert, és la seva: comparteixen kernel.
func (c *Client) Session(ctx context.Context, relPath, kernelName string) (Session, error) {
	var list []Session
	if err := c.do(ctx, http.MethodGet, "api/sessions", nil, &list); err != nil {
		return Session{}, err
	}
	for _, s := range list {
		if s.Path == relPath && s.Kernel.ID != "" {
			return s, nil
		}
	}
	var s Session
	body := map[string]any{
		"path": relPath, "name": path.Base(relPath), "type": "notebook",
		"kernel": map[string]any{"name": kernelName},
	}
	if err := c.do(ctx, http.MethodPost, "api/sessions", body, &s); err != nil {
		return Session{}, err
	}
	if s.Kernel.ID == "" {
		return Session{}, errors.New("jupyter: the server did not start a kernel")
	}
	return s, nil
}

// Interrupt atura la cel·la que s'executa.
func (c *Client) Interrupt(ctx context.Context, kernelID string) error {
	return c.do(ctx, http.MethodPost, "api/kernels/"+url.PathEscape(kernelID)+"/interrupt", nil, nil)
}

// Restart reinicia el kernel: es perden totes les variables.
func (c *Client) Restart(ctx context.Context, kernelID string) error {
	return c.do(ctx, http.MethodPost, "api/kernels/"+url.PathEscape(kernelID)+"/restart", nil, nil)
}

func randomHex(n int) string {
	b := make([]byte, n/2)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
