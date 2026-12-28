package tools

import "testing"

// The agent names its scratch folder once and cleans it up: the path is in the
// command, so there is nothing to ask. Any doubt about the value still asks.
func TestDeleteThroughVariableIsJudgedByItsPath(t *testing.T) {
	for cmd, asks := range map[string]bool{
		`tmp=/tmp/prova; rm -rf "$tmp"; mkdir -p "$tmp"`:                   false,
		"a='/tmp/x'\nb=/tmp/y && rm -rf \"${a}/z\" $b":                     false,
		`tmp=/tmp/prova; cd "$tmp" && rm -rf dades`:                        false,
		"set -e\nscratch=/tmp/my-scratch\nrm -rf \"$scratch/a\"":           false,
		"set -e\ncd '/home/u/proj'\nnpm test\nt='/tmp/x/y'\nrm -rf \"$t\"": false,
		"if a; then\ntmp=/tmp/x\nfi\nrm -rf \"$tmp\"/a":                    true,
		"(\ntmp=/tmp/x\n)\nrm -rf \"$tmp\"/a":                              true,
		"a || {\ntmp=/tmp/x\n}\nrm -rf \"$tmp\"/a":                         true,
		"a &&\ntmp=/tmp/x\nrm -rf \"$tmp\"/a":                              true,
		"echo \"\ntmp=/tmp/x\n\"; rm -rf \"$tmp\"/a":                       true,
		"ls # neteja; tmp=/tmp/x\nrm -rf \"$tmp\"/a":                       true,
		`tmp=/var/lib/x; rm -rf "$tmp"`:                                    true,
		`tmp=/tmp; rm -rf "$tmp"`:                                          true,
		`tmp=/tmp; rm -rf "$tmp"/*`:                                        true,
		`tmp=; rm -rf "$tmp"/etc`:                                          true,
		`tmp=/tmp/x; tmp=/home/u; rm -rf "$tmp"`:                           true,
		`tmp=/tmp/x; read tmp; rm -rf "$tmp"`:                              true,
		`tmp=/tmp/x; for tmp in /home/*; do rm -rf "$tmp"; done`:           true,
		`tmp=$(cat f); rm -rf "$tmp"`:                                      true,
		`tmp=/tmp/x true; rm -rf "$tmp"`:                                   true,
		`false && tmp=/tmp/x; rm -rf "$tmp"/a`:                             true,
		`tmp=/tmp/x; sh -c 'rm -rf $tmp/etc'`:                              true,
		`tmp=/tmp/x; rm -rf "${tmp%/*}"`:                                   true,
		`tmp=/tmp/x; rm -rf "$tmp/../../home"`:                             true,
		`tmp=/tmp/x; rm -rf "$tmpdir"`:                                     true,
		// The process number and what mktemp has just created.
		"t=\".prova-$$.json\"\nnode a.js \"$t\"\nrm -f \"$t\" \"$t.bak\"": false,
		// What trap cleans at the end, and a value that comes too late.
		"tmp=$(mktemp -d)\ntrap 'rm -rf \"$tmp\"' EXIT\nnode a.js":                      false,
		"t=.prova.json\ntrap \"rm -f \\\"$t\\\"\" EXIT\nnode a.js":                      false,
		`trap 'echo fet' EXIT; trap - INT`:                                              false,
		`trap 'rm -rf /home/u/x' EXIT; ls`:                                              true,
		`trap "ls; rm -rf /etc" EXIT`:                                                   true,
		"read tmp\ntrap 'rm -rf \"$tmp\"' EXIT":                                         true,
		`rm -rf "$tmp"/etc; tmp=/tmp/x; ls`:                                             true,
		`rm -rf /tmp/prova-$$`:                                                          false,
		"tmp=$(mktemp -d ./prova-XXXXXX)\nnode a.js > \"$tmp/a.json\"\nrm -rf \"$tmp\"": false,
		"a=\"$(mktemp)\"; b=$(mktemp -d -t x.XXXX) && rm -rf $a \"$b\"":                 false,
		`t="/home/u/$$"; rm -rf "$t"`:                                                   true,
		`t="$$/../../altre"; rm -rf "$t"`:                                               true,
		`tmp=$(mktemp -d); rm -rf "$tmp"/etc`:                                           true,
		`tmp=$(mktemp -d); rm -rf "$tmp/"*`:                                             true,
		`tmp=$(mktemp -d); rm -rf /home/u/"$tmp"`:                                       true,
		`tmp=$(mktemp -d); rm -rf "$tmp/.."`:                                            true,
		`tmp=$(mktemp -u); rm -rf "$tmp"`:                                               true,
		`tmp=$(mktemp -d "$x/XXXX"); rm -rf "$tmp"`:                                     true,
		`tmp=$(mktemp -d); tmp=/home/u; rm -rf "$tmp"`:                                  true,
		`tmp=$(mktemp -d; cat f); rm -rf "$tmp"`:                                        true,
		`a && tmp=$(mktemp -d); rm -rf "$tmp" ~/x`:                                      true,
	} {
		if r, risky := Risky(cmd, "/home/u/proj", "/home/u"); risky != asks {
			t.Errorf("%q: asks=%v, want %v (%+v)", cmd, risky, asks, r)
		}
	}
}
