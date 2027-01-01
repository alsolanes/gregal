//go:build !android

package service

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func acquireLease(path string) (*Lease, error) {
	for attempt := 0; attempt < 2; attempt++ {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			if _, err := fmt.Fprintf(f, "%d\n", os.Getpid()); err != nil {
				_ = f.Close()
				_ = os.Remove(path)
				return nil, err
			}
			return &Lease{file: f, path: path, pid: os.Getpid()}, nil
		}
		if !os.IsExist(err) {
			return nil, fmt.Errorf("servei ja en marxa o lock ocupat: %w", err)
		}
		pid, ok := lockPID(path)
		// Un lock buit pot pertànyer a una arrencada que encara escriu el PID;
		// no el toquem per evitar una carrera en aquesta finestra curta.
		if !ok || processAlive(pid) {
			return nil, fmt.Errorf("servei ja en marxa o lock ocupat: PID %d", pid)
		}
		// El rename és la recuperació atòmica: si dos processos observen el
		// mateix PID mort, només un pot moure aquest nom i l'altre torna a
		// intentar adquirir el lock nou.
		stale := fmt.Sprintf("%s.stale-%d-%d", path, os.Getpid(), attempt)
		if err := os.Rename(path, stale); err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("no es pot recuperar el lock orfe: %w", err)
		}
		_ = os.Remove(stale)
	}
	return nil, fmt.Errorf("no es pot adquirir el lock del servei")
}

func lockPID(path string) (int, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	return pid, err == nil && pid > 0
}

func (l *Lease) Release() error {
	if l == nil {
		return nil
	}
	if l.file != nil {
		_ = l.file.Close()
	}
	if raw, err := os.ReadFile(l.path); err == nil && strings.TrimSpace(string(raw)) != fmt.Sprint(l.pid) {
		return nil
	}
	return os.Remove(l.path)
}
