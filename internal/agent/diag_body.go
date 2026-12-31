package agent

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"strings"
)

// Look only at new decoder expressions in request handlers. This is a
// contract question for the author, never a build error or a test result.
// Prefer silence to guessing when a helper or a loop may consume the rest.
func jsonBodyHint(fs *token.FileSet, file *ast.File, raw []byte, changes []string) string {
	if len(changes) == 0 || len(raw) > 1<<20 || !bytes.Contains(raw, []byte("NewDecoder")) {
		return ""
	}
	h, j := handlerImports(file)
	if h == "" || j == "" {
		return ""
	}
	edits := changedFragments(raw, changes, "NewDecoder")
	if len(edits) == 0 {
		return ""
	}
	for item := range ast.Preorder(file) {
		d := handlerDecoder(item, h, j)
		if d == nil {
			continue
		}
		pos := fs.PositionFor(d.Pos(), false)
		for _, edit := range edits {
			if edit[0] <= pos.Offset && fs.PositionFor(d.End(), false).Offset <= edit[1] {
				return fmt.Sprintf("Line %d: Decode reads one JSON value and may accept trailing data. If this endpoint expects one document, require io.EOF on a second Decode with the same decoder before any side effects. Allow trailing whitespace. Keep intentional streams working.", pos.Line)
			}
		}
	}
	return ""
}

func handlerImports(file *ast.File) (string, string) {
	pkg := map[string]string{}
	for _, imp := range file.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || path != "net/http" && path != "encoding/json" {
			continue
		}
		name := path[strings.LastIndexByte(path, '/')+1:]
		if imp.Name != nil {
			name = imp.Name.Name
		}
		if name != "_" && name != "." {
			pkg[path] = name
		}
	}
	return pkg["net/http"], pkg["encoding/json"]
}

func changedFragments(raw []byte, changes []string, marker string) [][2]int {
	if len(changes) > 128 {
		return nil
	}
	crlf := bytes.Contains(raw, []byte("\r\n"))
	var edits [][2]int
	for _, s := range changes {
		if !strings.Contains(s, marker) {
			continue
		}
		// A repeated fragment could be an unrelated, older handler.
		part := []byte(s)
		i := bytes.Index(raw, part)
		if i < 0 {
			// Edit and Patch preserve the file's line endings. Offsets in
			// the AST still count the original bytes, including CR.
			s = strings.ReplaceAll(s, "\r\n", "\n")
			if crlf {
				s = strings.ReplaceAll(s, "\n", "\r\n")
			}
			part = []byte(s)
			i = bytes.Index(raw, part)
		}
		if i >= 0 && bytes.LastIndex(raw, part) == i {
			edits = append(edits, [2]int{i, i + len(part)})
		}
	}
	return edits
}

func handlerDecoder(item ast.Node, h, j string) *ast.CallExpr {
	var sig *ast.FuncType
	var body *ast.BlockStmt
	switch f := item.(type) {
	case *ast.FuncDecl:
		sig, body = f.Type, f.Body
	case *ast.FuncLit:
		sig, body = f.Type, f.Body
	default:
		return nil
	}
	if body == nil || len(sig.Params.List) > 12 {
		return nil
	}
	for _, param := range sig.Params.List {
		ptr, ok := param.Type.(*ast.StarExpr)
		if !ok || !bodySelector(ptr.X, h, "Request") || len(param.Names) != 1 {
			continue
		}
		d := singleRequestDecoder(body, j, param.Names[0].Name)
		if d != nil {
			return d
		}
	}
	return nil
}

func bodySelector(expr ast.Expr, name, key string) bool {
	s, ok := expr.(*ast.SelectorExpr)
	if !ok || s.Sel.Name != key {
		return false
	}
	id, ok := s.X.(*ast.Ident)
	return ok && id.Name == name
}

func singleRequestDecoder(body *ast.BlockStmt, j, request string) *ast.CallExpr {
	var found *ast.CallExpr
	var local string
	ambiguous := false
	ast.PreorderStack(body, nil, func(n ast.Node, stack []ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		d, ok := n.(*ast.CallExpr)
		if !ok || !bodySelector(d.Fun, j, "NewDecoder") || len(d.Args) != 1 || !bodySelector(d.Args[0], request, "Body") {
			return true
		}
		if found != nil {
			ambiguous = true
			return false
		}
		for _, parent := range stack {
			switch parent.(type) {
			case *ast.ForStmt, *ast.RangeStmt:
				ambiguous = true
				return false
			}
		}
		found, local = decoderBinding(d, stack)
		return false
	})
	if ambiguous || found == nil {
		return nil
	}
	if local != "" && !singleDecode(body, local) {
		return nil
	}
	return found
}

// Skip aliases, closures, other uses, shadowing and loops. No type
// checking, resolution of imports or calls into the workspace here.
func singleDecode(body *ast.BlockStmt, name string) bool {
	uses, reads := 0, 0
	ast.PreorderStack(body, nil, func(n ast.Node, stack []ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || id.Name != name {
			return true
		}
		uses++
		s, ok := stack[len(stack)-1].(*ast.SelectorExpr)
		if !ok || s.X != id || s.Sel.Name != "Decode" {
			return true
		}
		for _, p := range stack {
			switch p.(type) {
			case *ast.ForStmt, *ast.RangeStmt, *ast.FuncLit:
				return true
			}
		}
		if call, ok := stack[len(stack)-2].(*ast.CallExpr); ok && call.Fun == s {
			reads++
		}
		return true
	})
	return uses == 2 && reads == 1
}

func decoderBinding(d *ast.CallExpr, stack []ast.Node) (*ast.CallExpr, string) {
	switch p := stack[len(stack)-1].(type) {
	case *ast.SelectorExpr:
		if p.Sel.Name == "Decode" {
			if call, ok := stack[len(stack)-2].(*ast.CallExpr); ok && call.Fun == p {
				return d, ""
			}
		}
	case *ast.AssignStmt:
		if p.Tok == token.DEFINE && len(p.Lhs) == 1 && len(p.Rhs) == 1 {
			if id, ok := p.Lhs[0].(*ast.Ident); ok {
				return d, id.Name
			}
		}
	}
	return nil, ""
}
