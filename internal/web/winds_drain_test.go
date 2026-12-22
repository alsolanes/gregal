package web

import "testing"

func TestWindDrainWaitsForEveryAcceptedTurn(t *testing.T) {
	var d windDrain
	if !d.begin() || !d.begin() {
		t.Fatal("turn rejected")
	}
	idle := d.drain()
	if d.begin() {
		t.Fatal("accepted during restart")
	}
	d.end()
	select {
	case <-idle:
		t.Fatal("still writing the second reply")
	default:
	}
	d.end()
	select {
	case <-idle:
	default:
		t.Fatal("did not release after last save")
	}
	var empty windDrain
	select {
	case <-empty.drain():
	default:
		t.Fatal("idle restart blocked")
	}
}
