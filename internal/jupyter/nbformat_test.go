package jupyter

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// Un notebook tal com el desa JupyterLab (claus ordenades, sagnat d'un espai,
// salt final, no-ASCII sense escapar i metadades d'extensions).
const desatPerJupyter = `{
 "cells": [
  {
   "cell_type": "markdown",
   "id": "a1b2c3d4",
   "metadata": {
    "tags": [
     "deck:title"
    ]
   },
   "source": [
    "# Vendes <2026> & més\n",
    "Anàlisi"
   ]
  },
  {
   "cell_type": "code",
   "execution_count": 3,
   "id": "e5f6a7b8",
   "metadata": {
    "collapsed": false,
    "x-ext": {
     "a": [
      1,
      2
     ],
     "b": 1.50
    }
   },
   "outputs": [
    {
     "name": "stdout",
     "output_type": "stream",
     "text": [
      "hola\n"
     ]
    }
   ],
   "source": [
    "print('hola')"
   ]
  }
 ],
 "metadata": {
  "kernelspec": {
   "display_name": "Python 3 (ipykernel)",
   "language": "python",
   "name": "python3"
  },
  "x-unknown": true
 },
 "nbformat": 4,
 "nbformat_minor": 5
}
`

func TestRoundTripIsByteIdentical(t *testing.T) {
	nb, err := Parse([]byte(desatPerJupyter))
	if err != nil {
		t.Fatal(err)
	}
	got, err := nb.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte(desatPerJupyter)) {
		t.Fatalf("round trip changed the file:\n%s", got)
	}
}

func TestParseReadsCells(t *testing.T) {
	nb, err := Parse([]byte(desatPerJupyter))
	if err != nil {
		t.Fatal(err)
	}
	if len(nb.Cells) != 2 {
		t.Fatalf("cells = %d", len(nb.Cells))
	}
	c := nb.Cells[1]
	if c.ID != "e5f6a7b8" || c.Type != CellCode || c.Source != "print('hola')" || c.ExecCount == nil || *c.ExecCount != 3 || len(c.Outputs) != 1 {
		t.Fatalf("cell = %+v", c)
	}
	if nb.KernelName() != "python3" {
		t.Fatalf("kernel = %q", nb.KernelName())
	}
}

func TestMissingIDsAreDeterministicAndPersisted(t *testing.T) {
	old := `{"cells":[{"cell_type":"code","execution_count":null,"metadata":{},"outputs":[],"source":"x = 1"},{"cell_type":"markdown","id":"c1","metadata":{},"source":"t"}],"metadata":{},"nbformat":4,"nbformat_minor":2}`
	a, err := Parse([]byte(old))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := Parse([]byte(old))
	if a.Cells[0].ID != b.Cells[0].ID || a.Cells[0].ID == "c1" {
		t.Fatalf("ids: %q %q", a.Cells[0].ID, b.Cells[0].ID)
	}
	out, _ := a.Marshal()
	again, err := Parse(out)
	if err != nil {
		t.Fatal(err)
	}
	if again.Cells[0].ID != a.Cells[0].ID {
		t.Fatalf("id not persisted: %q", again.Cells[0].ID)
	}
	if !strings.Contains(string(out), `"nbformat_minor": 5`) {
		t.Fatalf("cell ids need nbformat 4.5:\n%s", out)
	}
}

func TestRejectsNonNotebooks(t *testing.T) {
	for _, s := range []string{`[]`, `{"nbformat":3,"worksheets":[]}`, `nope`} {
		if _, err := Parse([]byte(s)); err == nil {
			t.Fatalf("%s: accepted", s)
		}
	}
}

// edited és un notebook amb quatre cel·les en un ordre conegut.
func edited(t *testing.T) (*Notebook, []*Cell) {
	t.Helper()
	nb := New()
	a, err := nb.Insert("", "", "import pandas as pd\n")
	if err != nil {
		t.Fatal(err)
	}
	c, _ := nb.Insert("", CellMarkdown, "# Fi")
	b, err := nb.Insert(a.ID, CellCode, "df = pd.DataFrame()")
	if err != nil {
		t.Fatal(err)
	}
	top, _ := nb.Insert("start", CellMarkdown, "# Títol")
	return nb, []*Cell{top, a, b, c}
}

func TestInsertOrder(t *testing.T) {
	nb, want := edited(t)
	for i, c := range want {
		if nb.Cells[i].ID != c.ID {
			t.Fatalf("order %d: %q, want %q", i, nb.Cells[i].ID, c.ID)
		}
	}
	if _, err := nb.Insert("nope", "", ""); err == nil {
		t.Fatal("unknown after accepted")
	}
	if _, err := nb.Insert("", "python", ""); err == nil {
		t.Fatal("bad cell type accepted")
	}
}

func TestReplaceClearsOutputs(t *testing.T) {
	nb, cells := edited(t)
	b := cells[2]
	one := 1
	b.ExecCount = &one
	b.Outputs = []json.RawMessage{json.RawMessage(`{"output_type":"stream","name":"stdout","text":"x"}`)}
	if _, err := nb.Replace(b.ID, "", "df = pd.read_csv('x.csv')"); err != nil {
		t.Fatal(err)
	}
	if b.ExecCount != nil || b.Outputs != nil {
		t.Fatal("replace must clear stale outputs")
	}
}

func TestDelete(t *testing.T) {
	nb, cells := edited(t)
	if err := nb.Delete(cells[3].ID); err != nil {
		t.Fatal(err)
	}
	if nb.Index(cells[3].ID) >= 0 || len(nb.Cells) != 3 {
		t.Fatal("delete")
	}
	if err := nb.Delete("nope"); err == nil {
		t.Fatal("unknown id deleted")
	}
}

func TestEditedNotebookRoundTrips(t *testing.T) {
	nb, _ := edited(t)
	out, err := nb.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	back, err := Parse(out)
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if back.Cells[2].Source != "df = pd.DataFrame()" || back.Cells[0].Source != "# Títol" {
		t.Fatalf("sources: %q", back.Cells[2].Source)
	}
	if strings.Count(string(out), `"outputs"`) != 2 {
		t.Fatalf("only code cells have outputs:\n%s", out)
	}
}

func TestSplitLines(t *testing.T) {
	cases := map[string][]string{
		"":         {},
		"a":        {"a"},
		"a\n":      {"a\n"},
		"a\nb":     {"a\n", "b"},
		"a\n\nb\n": {"a\n", "\n", "b\n"},
	}
	for in, want := range cases {
		got := splitLines(in)
		if strings.Join(got, "|") != strings.Join(want, "|") || len(got) != len(want) {
			t.Fatalf("%q: %q", in, got)
		}
	}
}
