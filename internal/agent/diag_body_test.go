package agent

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestEditedRequestDecoder(t *testing.T) {
	const header = "package example\nimport (j \"encoding/json\"; web \"net/http\")\n"
	const prefix = "func load(w web.ResponseWriter,req *web.Request){\n"
	const direct = "if err:=j.NewDecoder(req.Body).Decode(&value);err!=nil{return}"
	const local = "input:=j.NewDecoder(req.Body)\n"
	const once = "if input.Decode(&value)!=nil{return}"
	cases := []struct {
		name, impl, change string
		hint               bool
	}{
		{"inline", prefix + direct + "}", direct, true},
		{"assigned", prefix + local + once + "}", local, true},
		{"lambda", "func routes(){ f:=func(w web.ResponseWriter, req *web.Request){\n" + direct + "}; _=f}", direct, true},
		{"unchanged", prefix + direct + "}", "return", false},
		{"elsewhere", prefix + direct + "}\nfunc f(){_=j.NewDecoder(stream)}", "_=j.NewDecoder(stream)", false},
		{"second read", prefix + local + once + "\nif input.Decode(new(any))!=io.EOF{return}}", local, false},
		{"token", prefix + local + once + "\n_,err:=input.Token()}", local, false},
		{"stream", prefix + local + "for {" + once + "}}", local, false},
		{"stream headed", prefix + local + "for input.Decode(&x)==nil{consume(x)}}", local, false},
		{"other type", "func load(req *Response){" + direct + "}", direct, false},
		{"other body", prefix + "_=j.NewDecoder(resp.Body).Decode(&v)}", "j.NewDecoder(resp.Body)", false},
		{"opaque", prefix + local + once + "\nvalidate(input)}", local, false},
		{"value", prefix + "if j.Unmarshal(buf,&in)!=nil{return}}", "j.Unmarshal", false},
		{"comment", prefix + "// " + direct + "\n}", direct, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			file := escriu(t, "handler.go", header+c.impl)
			if got := Diagnostica(file); got != "" {
				t.Fatalf("unrelated diagnostic %q", got)
			}
			got := apendixEdicio(t.Context(), file, "other edit", c.change)
			if c.hint && (!strings.Contains(got, "[diagnòstic]") || !strings.Contains(got, "io.EOF") || !strings.Contains(got, "Line 4")) || !c.hint && got != "" {
				t.Fatalf("warning %q", got)
			}
		})
	}
}

func TestRequestDecodeRespectsDiagnostics(t *testing.T) {
	const content = "package test\nimport(\"encoding/json\";\"net/http\")\nfunc load(r *http.Request){_=json.NewDecoder(r.Body).Decode(&msg)}"
	p := escriu(t, "save.go", content)
	if note := apendixEdicio(t.Context(), p, content); !strings.Contains(note, "io.EOF") {
		t.Fatal(note)
	}
	ctx := context.WithValue(t.Context(), crewIsolationCtxKey{}, true)
	if note := apendixEdicio(ctx, p, content); note != "" {
		t.Fatal(note)
	}
	old := getDiagMode()
	t.Cleanup(func() { SetDiagMode(old) })
	SetDiagMode("syntax")
	if note := apendixEdicio(t.Context(), p, content); note != "" {
		t.Fatal(note)
	}
	bad := content + "!"
	if note := apendixEdicio(t.Context(), escriu(t, "bad.go", bad), bad); !strings.Contains(note, "[sintaxi]") || strings.Contains(note, "io.EOF") {
		t.Fatal(note)
	}
}

func TestEditedRequestDecoderFromTools(t *testing.T) {
	const begin = "package demo\nimport(\"encoding/json\";\"net/http\")\nfunc upload(r *http.Request){\n"
	const decode = "var x string\nif err:=json.NewDecoder(r.Body).Decode(&x);err!=nil{return}"
	for _, name := range []string{"write", "edit", "patch"} {
		for _, ending := range []string{"lf", "crlf"} {
			t.Run(name+"/"+ending, func(t *testing.T) {
				dir := t.TempDir()
				invoke := func(tool string, args map[string]any) string {
					args["path"] = "upload.go"
					in, err := json.Marshal(args)
					if err != nil {
						t.Fatal(err)
					}
					result, _, err := ExecIn(t.Name(), dir, tool, string(in))
					if err != nil {
						t.Fatal(err)
					}
					return result
				}
				if name != "write" {
					initial := begin + "// stub\n}"
					if ending == "crlf" {
						initial = strings.ReplaceAll(initial, "\n", "\r\n")
					}
					invoke("write", map[string]any{"content": initial})
				}
				args := map[string]map[string]any{
					"write": {"content": begin + decode + "\n}"},
					"edit":  {"old_string": "// stub", "new_string": decode},
					"patch": {"edits": []map[string]string{{"old": "// stub", "new": decode}}},
				}
				if ending == "crlf" && name == "write" {
					args[name]["content"] = strings.ReplaceAll(begin+decode+"\n}", "\n", "\r\n")
				}
				if note := invoke(name, args[name]); !strings.Contains(note, "io.EOF") {
					t.Error(note)
				}
				if stale := invoke("edit", map[string]any{"old_string": "func upload", "new_string": "func save"}); strings.Contains(stale, "io.EOF") {
					t.Error(stale)
				}
			})
		}
	}
}
