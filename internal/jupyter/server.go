package jupyter

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"gregal/internal/procs"
)

// Config és la secció jupyter del config.
type Config struct {
	// URL d'un Jupyter Server que ja corre (http://127.0.0.1:8888). El token
	// es llegeix de JUPYTER_TOKEN, mai del config. Buit: el Gregal n'engega
	// un per projecte amb uv.
	URL string `yaml:"url,omitempty"`
	// Root és l'arrel del servidor extern (el seu root_dir), per calcular el
	// camí dels notebooks. Buit: el directori del projecte.
	Root string `yaml:"root,omitempty"`
}

var (
	cfgMu sync.Mutex
	cfg   Config
)

// Validate comprova la secció jupyter del config. El token no hi pot anar:
// el config no ha de dur més claus de les que ja duu.
func (c Config) Validate() error {
	if strings.TrimSpace(c.URL) == "" {
		if strings.TrimSpace(c.Root) != "" {
			return errors.New("jupyter.root only applies with jupyter.url")
		}
		return nil
	}
	u, err := url.Parse(c.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("jupyter.url %q: use http(s)://host:port", c.URL)
	}
	if u.Query().Has("token") || u.User != nil {
		return errors.New("jupyter.url must not carry the token: set it in the JUPYTER_TOKEN environment variable")
	}
	return nil
}

// Configure instal·la el config del procés (config.Load el crida).
func Configure(c Config) {
	if r := strings.TrimSpace(c.Root); r != "" {
		r = os.ExpandEnv(r)
		if r == "~" || strings.HasPrefix(r, "~/") || strings.HasPrefix(r, `~\`) {
			if home, err := os.UserHomeDir(); err == nil {
				r = filepath.Join(home, r[1:])
			}
		}
		c.Root = r
	}
	cfgMu.Lock()
	cfg = c
	cfgMu.Unlock()
}

func currentConfig() Config {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	return cfg
}

// Manager guarda un Jupyter Server per projecte durant la vida del procés.
type Manager struct {
	mu      sync.Mutex
	servers map[string]*server
	// starting evita que dues crides alhora n'engeguin dos.
	starting map[string]chan struct{}
}

type server struct {
	client *Client
	root   string
	cancel context.CancelFunc
	done   chan struct{}
	info   string // fitxer amb la connexió per a VS Code
}

var (
	sharedOnce sync.Once
	shared     *Manager
)

// Shared és el gestor del procés.
func Shared() *Manager {
	sharedOnce.Do(func() { shared = &Manager{servers: map[string]*server{}, starting: map[string]chan struct{}{}} })
	return shared
}

// Conn és un servidor a punt per a un notebook.
type Conn struct {
	Client *Client
	// Rel és el camí del notebook relatiu a l'arrel del servidor, amb /.
	Rel string
	// Info és el fitxer on hi ha l'URL i el token per connectar-hi VS Code
	// (buit si el servidor és extern).
	Info string
	URL  string
}

// For torna el servidor del projecte project per al notebook nbPath, i
// l'engega si cal.
func (m *Manager) For(ctx context.Context, project, nbPath string) (Conn, error) {
	c := currentConfig()
	if strings.TrimSpace(c.URL) != "" {
		root := c.Root
		if root == "" {
			root = project
		}
		rel, err := relInside(root, nbPath)
		if err != nil {
			return Conn{}, err
		}
		cl, err := NewClient(c.URL, os.Getenv("JUPYTER_TOKEN"))
		if err != nil {
			return Conn{}, err
		}
		if err := cl.Ping(ctx); err != nil {
			return Conn{}, fmt.Errorf("jupyter.url %s does not answer (is the server running, and JUPYTER_TOKEN set?): %w", c.URL, err)
		}
		return Conn{Client: cl, Rel: rel, URL: cl.Base.String()}, nil
	}
	root, err := filepath.Abs(project)
	if err != nil {
		return Conn{}, err
	}
	rel, err := relInside(root, nbPath)
	if err != nil {
		return Conn{}, err
	}
	s, err := m.server(ctx, root)
	if err != nil {
		return Conn{}, err
	}
	return Conn{Client: s.client, Rel: rel, Info: s.info, URL: s.client.Base.String()}, nil
}

func relInside(root, p string) (string, error) {
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("%s is outside the Jupyter server root %s; put the notebook inside the project", p, root)
	}
	return filepath.ToSlash(rel), nil
}

func (m *Manager) server(ctx context.Context, root string) (*server, error) {
	key := strings.ToLower(root)
	for {
		m.mu.Lock()
		if s := m.servers[key]; s != nil {
			select {
			case <-s.done:
				delete(m.servers, key) // ha mort: se n'engega un altre
			default:
				m.mu.Unlock()
				return s, nil
			}
		}
		if wait, ok := m.starting[key]; ok {
			m.mu.Unlock()
			select {
			case <-wait:
				continue
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		wait := make(chan struct{})
		m.starting[key] = wait
		m.mu.Unlock()
		s, err := start(ctx, root)
		m.mu.Lock()
		delete(m.starting, key)
		if err == nil {
			m.servers[key] = s
		}
		m.mu.Unlock()
		close(wait)
		return s, err
	}
}

// StartTimeout és quant s'espera que el servidor respongui. La primera
// vegada uv baixa jupyter-server i ipykernel.
var StartTimeout = 3 * time.Minute

// start engega `uv run --with jupyter-server --with ipykernel jupyter-server`
// al projecte. Amb pyproject.toml, uv fa servir l'entorn del projecte i el
// kernel hi veu les dependències. El servidor només escolta a 127.0.0.1, el
// token és aleatori i va per l'entorn (JUPYTER_TOKEN), no per la línia
// d'ordres, i el procés mor amb el Gregal (grup de processos / job object).
func start(ctx context.Context, root string) (*server, error) {
	uv, err := exec.LookPath("uv")
	if err != nil {
		return nil, errors.New("notebooks need uv (https://docs.astral.sh/uv/) to start a Jupyter server, or set jupyter.url to a running one")
	}
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	token := randomHex(48)
	cmd := exec.Command(uv, serverArgs(root, port)...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "JUPYTER_TOKEN="+token, "PYTHONUTF8=1")
	cmd.Env = append(cmd.Env, styleEnv()...)
	logs := &ringBuffer{max: 4096}
	cmd.Stdout, cmd.Stderr = logs, logs
	runCtx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	var runErr error
	go func() {
		runErr = procs.Run(runCtx, cmd)
		close(done)
	}()
	cl, err := NewClient(fmt.Sprintf("http://127.0.0.1:%d/", port), token)
	if err != nil {
		cancel()
		return nil, err
	}
	deadline := time.Now().Add(StartTimeout)
	for {
		pctx, pcancel := context.WithTimeout(ctx, 2*time.Second)
		err := cl.Ping(pctx)
		pcancel()
		if err == nil {
			break
		}
		select {
		case <-done:
			cancel()
			return nil, fmt.Errorf("the Jupyter server exited (%v):\n%s", runErr, logs.String())
		case <-ctx.Done():
			cancel()
			<-done
			return nil, ctx.Err()
		case <-time.After(300 * time.Millisecond):
		}
		if time.Now().After(deadline) {
			cancel()
			<-done
			return nil, fmt.Errorf("the Jupyter server did not answer in %s:\n%s", StartTimeout, logs.String())
		}
	}
	s := &server{client: cl, root: root, cancel: cancel, done: done}
	s.info = writeInfo(root, cl.Base.String(), token)
	return s, nil
}

// DataStack és el que té el kernel d'un projecte sense pyproject.toml. Sense
// això, l'entorn efímer d'uv només tenia ipykernel: a la prova real el model
// va gastar una dotzena de passos buscant pandas i el va acabar instal·lant
// en un entorn temporal que es perd en aturar el servidor.
var DataStack = []string{"pandas", "numpy", "scipy", "matplotlib"}

// serverArgs són els arguments d'uv. Amb pyproject.toml el kernel fa servir
// l'entorn del projecte tal com és (uv add hi afegeix paquets).
func serverArgs(root string, port int) []string {
	args := []string{"run", "--with", "jupyter-server", "--with", "ipykernel"}
	if _, err := os.Stat(filepath.Join(root, "pyproject.toml")); err != nil {
		for _, p := range DataStack {
			args = append(args, "--with", p)
		}
	}
	return append(args, "jupyter-server",
		"--no-browser", "--ServerApp.ip=127.0.0.1", fmt.Sprintf("--ServerApp.port=%d", port),
		"--ServerApp.port_retries=0", "--ServerApp.root_dir="+root)
}

// Close atura tots els servidors que ha engegat el Gregal.
func (m *Manager) Close() {
	m.mu.Lock()
	servers := m.servers
	m.servers = map[string]*server{}
	m.mu.Unlock()
	for _, s := range servers {
		s.cancel()
		select {
		case <-s.done:
		case <-time.After(5 * time.Second):
		}
		if s.info != "" {
			_ = os.Remove(s.info)
		}
	}
}

// writeInfo desa l'URL i el token perquè la persona hi connecti VS Code
// («Existing Jupyter Server»), fora del projecte (no s'ha de poder fer commit
// del token) i només llegible per ella. El token no passa mai pel model.
func writeInfo(root, url, token string) string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	dir = filepath.Join(dir, "gregal", "jupyter")
	if os.MkdirAll(dir, 0o700) != nil {
		return ""
	}
	sum := sha256.Sum256([]byte(strings.ToLower(root)))
	p := filepath.Join(dir, hex.EncodeToString(sum[:6])+".json")
	raw, _ := json.MarshalIndent(map[string]string{
		"root": root, "url": url + "?token=" + token,
	}, "", "  ")
	if os.WriteFile(p, raw, 0o600) != nil {
		return ""
	}
	return p
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// ringBuffer guarda els últims bytes de la sortida del servidor, per
// explicar per què no ha arrencat.
type ringBuffer struct {
	mu  sync.Mutex
	buf []byte
	max int
}

func (r *ringBuffer) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf = append(r.buf, p...)
	if len(r.buf) > r.max {
		r.buf = append([]byte(nil), r.buf[len(r.buf)-r.max:]...)
	}
	return len(p), nil
}

func (r *ringBuffer) String() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := string(r.buf)
	if runtime.GOOS == "windows" {
		s = strings.ReplaceAll(s, "\r\n", "\n")
	}
	return strings.TrimSpace(s)
}
