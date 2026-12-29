//go:build !windows

package procs

import (
	"os/exec"
	"strconv"
	"syscall"
)

type unixProcessGroup struct{}

// newProcessGroup posa el procés en un grup propi: `sh -c "npm run dev"` crea
// fills, i matar només la shell deixaria els nets vius (i els pipes
// oberts, amb la sortida penjada per sempre).
func newProcessGroup(c *exec.Cmd) (processGroup, error) {
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return &unixProcessGroup{}, nil
}

func (*unixProcessGroup) start(*exec.Cmd) error { return nil }

// kill mata tot el grup del procés.
func (*unixProcessGroup) kill(c *exec.Cmd) {
	if c.Process == nil {
		return
	}
	if err := syscall.Kill(-c.Process.Pid, syscall.SIGKILL); err != nil {
		_ = c.Process.Kill()
	}
}

func (*unixProcessGroup) close() {}

// bindToParent engega un vigilant amb un pipe obert des d'aquest procés: si
// aquest procés mor, el pipe es tanca i el vigilant mata tot el grup de c.
// (PDEATHSIG només existeix a Linux, mira el fil i no el procés, i no arriba
// als fills.) El vigilant té grup propi perquè un Ctrl+C no se l'endugui.
func bindToParent(c *exec.Cmd) (func(), error) {
	w := exec.Command("/bin/sh", "-c", `read _; kill -9 "-$1"`, "sh", strconv.Itoa(c.Process.Pid))
	w.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if _, err := w.StdinPipe(); err != nil { // Wait tanca el nostre extrem
		return nil, err
	}
	if err := w.Start(); err != nil {
		return nil, err
	}
	return func() {
		_ = w.Process.Kill()
		_ = w.Wait()
	}, nil
}
