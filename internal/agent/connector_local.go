package agent

import (
	"context"
	"sync"
)

// L'eina connector, quan l'agent corre dins del procés (TUI, Telegram) i no
// hi ha servidor web que la serveixi: qui arrenca hi posa els comptes locals
// (googlelocal.Accounts.RunConnector). El servidor web la serveix ell mateix
// (runServerTool) i no passa per aquí.
var (
	localConnectorMu sync.RWMutex
	localConnector   func(ctx context.Context, argsJSON string) (string, error)
)

// SetLocalConnector instal·la (o treu, amb nil) l'eina connector del procés.
func SetLocalConnector(fn func(ctx context.Context, argsJSON string) (string, error)) {
	localConnectorMu.Lock()
	localConnector = fn
	localConnectorMu.Unlock()
}

// runLocalConnector executa l'eina connector del procés; ok=false si no n'hi ha.
func runLocalConnector(ctx context.Context, argsJSON string) (out string, ok bool, err error) {
	localConnectorMu.RLock()
	fn := localConnector
	localConnectorMu.RUnlock()
	if fn == nil {
		return "", false, nil
	}
	out, err = fn(ctx, argsJSON)
	return out, true, err
}
