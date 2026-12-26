package tools

import "testing"

// The agent names its scratch folder once and cleans it up: the path is in the
// command, so there is nothing to ask. Any doubt about the value still asks.
func TestDeleteThroughVariableIsJudgedByItsPath(t *testing.T) {
	for cmd, asks := range map[string]bool{
		`tmp=/tmp/prova; rm -rf "$tmp"; mkdir -p "$tmp"`:         false,
		"a='/tmp/x'\nb=/tmp/y && rm -rf \"${a}/z\" $b":           false,
		`tmp=/tmp/prova; cd "$tmp" && rm -rf dades`:              false,
		"set -e\nscratch=/tmp/my-scratch\nrm -rf \"$scratch/a\"": false,
		`tmp=/var/lib/x; rm -rf "$tmp"`:                          true,
		`tmp=/tmp; rm -rf "$tmp"`:                                true,
		`tmp=/tmp; rm -rf "$tmp"/*`:                              true,
		`tmp=; rm -rf "$tmp"/etc`:                                true,
		`tmp=/tmp/x; tmp=/home/u; rm -rf "$tmp"`:                 true,
		`tmp=/tmp/x; read tmp; rm -rf "$tmp"`:                    true,
		`tmp=/tmp/x; for tmp in /home/*; do rm -rf "$tmp"; done`: true,
		`tmp=$(cat f); rm -rf "$tmp"`:                            true,
		`tmp=/tmp/x true; rm -rf "$tmp"`:                         true,
		`false && tmp=/tmp/x; rm -rf "$tmp"/a`:                   true,
		`tmp=/tmp/x; sh -c 'rm -rf $tmp/etc'`:                    true,
		`tmp=/tmp/x; rm -rf "${tmp%/*}"`:                         true,
		`tmp=/tmp/x; rm -rf "$tmp/../../home"`:                   true,
		`tmp=/tmp/x; rm -rf "$tmpdir"`:                           true,
	} {
		if r, risky := Risky(cmd, "/home/u/proj", "/home/u"); risky != asks {
			t.Errorf("%q: asks=%v, want %v (%+v)", cmd, risky, asks, r)
		}
	}
}
