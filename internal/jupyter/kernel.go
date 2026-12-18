package jupyter

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path"
	"time"

	"golang.org/x/net/websocket"
)

// Kernel és una connexió websocket als canals d'un kernel.
type Kernel struct {
	c       *Client
	id      string
	session string
	conn    *websocket.Conn
	msgs    chan wireMsg
	readErr chan error
	done    chan struct{}
	closed  bool
}

// Connect obre el websocket del kernel.
func (c *Client) Connect(ctx context.Context, kernelID string) (*Kernel, error) {
	sess := randomHex(16)
	ws := *c.Base
	switch ws.Scheme {
	case "https":
		ws.Scheme = "wss"
	default:
		ws.Scheme = "ws"
	}
	ws.Path = path.Join(c.Base.Path, "api/kernels", kernelID, "channels")
	ws.RawQuery = url.Values{"session_id": {sess}}.Encode()
	origin := *c.Base
	origin.Path = ""
	cfg, err := websocket.NewConfig(ws.String(), origin.String())
	if err != nil {
		return nil, err
	}
	if c.Token != "" {
		cfg.Header.Set("Authorization", "token "+c.Token)
	}
	conn, err := cfg.DialContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("jupyter: kernel websocket: %w", err)
	}
	conn.MaxPayloadBytes = 64 << 20
	k := &Kernel{c: c, id: kernelID, session: sess, conn: conn, msgs: make(chan wireMsg, 64), readErr: make(chan error, 1), done: make(chan struct{})}
	go k.read()
	return k, nil
}

func (k *Kernel) read() {
	for {
		var raw []byte
		if err := websocket.Message.Receive(k.conn, &raw); err != nil {
			k.readErr <- err
			close(k.msgs)
			return
		}
		var m wireMsg
		if json.Unmarshal(raw, &m) != nil {
			continue // un frame binari (buffers de widgets): no ens afecta
		}
		select {
		case k.msgs <- m:
		case <-k.done:
			return
		}
	}
}

// Close tanca el websocket. El kernel continua viu al servidor.
func (k *Kernel) Close() error {
	if k.closed {
		return nil
	}
	k.closed = true
	close(k.done)
	return k.conn.Close()
}

// Execute executa code i en recull els outputs en format nbformat. Si passa
// timeout, interromp el kernel i torna el que hi hagi amb Status "timeout".
func (k *Kernel) Execute(ctx context.Context, code string, timeout time.Duration) (Result, error) {
	msgID := randomHex(16)
	req := wireMsg{
		Header: msgHeader{
			MsgID: msgID, MsgType: "execute_request", Session: k.session, Username: "gregal",
			Date: time.Now().UTC().Format(time.RFC3339Nano), Version: "5.3",
		},
		Metadata: json.RawMessage("{}"),
		Channel:  "shell",
	}
	req.Content, _ = json.Marshal(map[string]any{
		"code": code, "silent": false, "store_history": true,
		"user_expressions": map[string]any{}, "allow_stdin": false, "stop_on_error": true,
	})
	raw, _ := json.Marshal(req)
	if err := websocket.Message.Send(k.conn, string(raw)); err != nil {
		return Result{}, fmt.Errorf("jupyter: send: %w", err)
	}
	col := newCollector()
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	var grace <-chan time.Time
	interrupted := false
	interrupt := func() {
		if interrupted {
			return
		}
		interrupted = true
		ictx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = k.c.Interrupt(ictx, k.id)
		cancel()
		grace = time.After(10 * time.Second)
	}
	for !col.replied || !col.idle {
		select {
		case m, ok := <-k.msgs:
			if !ok {
				err := <-k.readErr
				k.readErr <- err
				return col.result(interrupted), fmt.Errorf("jupyter: the kernel connection closed (did the kernel die?): %v", err)
			}
			if m.ParentHeader.MsgID != msgID {
				continue // de VS Code, d'una altra cel·la o d'un altre client
			}
			col.add(m)
		case <-deadline.C:
			interrupt()
		case <-ctx.Done():
			// El torn s'ha aturat: la cel·la no ha de continuar sola.
			interrupt()
			return col.result(true), ctx.Err()
		case <-grace:
			return col.result(true), errors.New("jupyter: the kernel did not stop after an interrupt (on Windows a blocking call such as time.sleep cannot be interrupted); restart the kernel with op restart, which clears its variables")
		}
	}
	return col.result(interrupted), nil
}
