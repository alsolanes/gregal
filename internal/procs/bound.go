package procs

import (
	"os/exec"
	"sync"
)

// Bound és un procés que no sobreviu el Gregal: si el Gregal acaba, encara
// que el matin a la força, el sistema tanca el procés i tots els seus fills.
type Bound struct {
	cmd     *exec.Cmd
	group   processGroup
	release func()
	done    chan struct{}

	mu    sync.Mutex
	ended bool
}

// StartBound engega c lligat a la vida d'aquest procés.
func StartBound(c *exec.Cmd) (*Bound, error) {
	group, err := newProcessGroup(c)
	if err != nil {
		return nil, err
	}
	if err := c.Start(); err != nil {
		group.close()
		return nil, err
	}
	release := func() {}
	err = group.start(c)
	if err == nil {
		release, err = bindToParent(c)
	}
	if err != nil {
		group.kill(c)
		_ = c.Wait()
		group.close()
		return nil, err
	}
	b := &Bound{cmd: c, group: group, release: release, done: make(chan struct{})}
	go b.wait()
	return b, nil
}

// wait recull el procés i el que hagi deixat viu al grup.
func (b *Bound) wait() {
	_ = b.cmd.Wait()
	b.mu.Lock()
	defer b.mu.Unlock()
	b.group.kill(b.cmd)
	b.release()
	b.group.close()
	b.ended = true
	close(b.done)
}

// Kill mata tot l'arbre i espera que el procés hagi acabat. Un cop acabat no
// fa res: el pid ja pot ser d'un altre.
func (b *Bound) Kill() {
	b.mu.Lock()
	if !b.ended {
		b.group.kill(b.cmd)
	}
	b.mu.Unlock()
	<-b.done
}

// Done es tanca quan el procés ha acabat.
func (b *Bound) Done() <-chan struct{} { return b.done }
