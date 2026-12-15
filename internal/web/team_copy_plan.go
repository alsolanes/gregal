package web

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"mvdan.cc/sh/v3/syntax"
)

// These are ordinary file operations inside a disposable seat, not commands
// passed to a shell. Only literal arguments, a single echo redirect and &&
// are understood. Parse the entire plan before performing its first step.
type copyOp struct {
	name  string
	path  string
	text  string
	flag  string
	pause time.Duration
}

func copyPlan(raw string) ([]copyOp, bool) {
	if len(raw) > 16<<10 || strings.ContainsRune(raw, 0) {
		return nil, false
	}
	file, err := syntax.NewParser().Parse(strings.NewReader(raw), "")
	if err != nil || len(file.Stmts) != 1 {
		return nil, false
	}
	var plan []copyOp
	var visit func(*syntax.Stmt, int) bool
	visit = func(s *syntax.Stmt, depth int) bool {
		if depth > 32 || len(plan) >= 32 || s == nil || s.Background || s.Negated || s.Coprocess {
			return false
		}
		if pair, ok := s.Cmd.(*syntax.BinaryCmd); ok {
			return pair.Op == syntax.AndStmt && len(s.Redirs) == 0 && visit(pair.X, depth+1) && visit(pair.Y, depth+1)
		}
		c, ok := s.Cmd.(*syntax.CallExpr)
		if !ok || len(c.Assigns) != 0 || len(c.Args) == 0 {
			return false
		}
		args := make([]string, 0, len(c.Args))
		for _, w := range c.Args {
			txt, ok := copyWord(w)
			if !ok {
				return false
			}
			args = append(args, txt)
		}
		op := copyOp{name: args[0]}
		args = args[1:]
		if op.name != "echo" && len(s.Redirs) > 0 {
			return false
		}
		switch op.name {
		case "echo":
			if (len(args) > 0 && strings.HasPrefix(args[0], "-")) || len(s.Redirs) > 1 {
				return false
			}
			op.text = strings.Join(args, " ") + "\n"
			if len(s.Redirs) == 1 {
				r := s.Redirs[0]
				if r.N != nil || r.Op != syntax.RdrOut && r.Op != syntax.AppOut {
					return false
				}
				dst, ok := copyWord(r.Word)
				if !ok || !copyLocalPath(dst) {
					return false
				}
				op.path = dst
				if r.Op == syntax.AppOut {
					op.flag = "append"
				}
			}
		case "sleep":
			if len(args) != 1 {
				return false
			}
			n, err := strconv.Atoi(args[0])
			if err != nil || n < 0 || n > 600 {
				return false
			}
			op.pause = time.Duration(n) * time.Second
		case "cat", "touch", "mkdir", "rm", "test":
			if len(args) == 2 {
				op.flag, args = args[0], args[1:]
				switch op.name + " " + op.flag {
				case "mkdir -p", "rm -r", "rm -rf", "rm -f", "test -e", "test -s", "test -d", "test -f":
				default:
					return false
				}
			}
			if len(args) != 1 || !copyLocalPath(args[0]) || op.name == "test" && op.flag == "" {
				return false
			}
			op.path = args[0]
		default:
			return false
		}
		plan = append(plan, op)
		return true
	}
	if !visit(file.Stmts[0], 0) {
		return nil, false
	}
	return plan, true
}

func copyWord(w *syntax.Word) (string, bool) {
	if w == nil || len(w.Parts) != 1 {
		return "", false
	}
	switch a := w.Parts[0].(type) {
	case *syntax.Lit:
		return a.Value, !strings.ContainsAny(a.Value, "\\$*?[]{}~")
	case *syntax.SglQuoted:
		return a.Value, !a.Dollar
	case *syntax.DblQuoted:
		if !a.Dollar && len(a.Parts) == 1 {
			if l, ok := a.Parts[0].(*syntax.Lit); ok {
				return l.Value, !strings.Contains(l.Value, "\\")
			}
		}
	}
	return "", false
}

func copyLocalPath(p string) bool {
	if p == "." || strings.HasPrefix(p, "-") || strings.ContainsAny(p, "\\:\r\n") || !filepath.IsLocal(p) || filepath.ToSlash(filepath.Clean(p)) != p {
		return false
	}
	for _, piece := range strings.Split(p, "/") {
		if strings.EqualFold(piece, ".git") || strings.EqualFold(piece, ".gregal") {
			return false
		}
	}
	return true
}

func runCopyPlan(ctx context.Context, dir string, plan []copyOp) (string, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	var out limitedBuffer
	for _, op := range plan {
		if err := ctx.Err(); err != nil {
			return out.String(), err
		}
		if op.path != "" {
			if err := rejectSymlinkPath(dir, op.path); err != nil {
				return out.String(), err
			}
		}
		if err := op.apply(ctx, root, &out); err != nil {
			return out.String(), fmt.Errorf("%s: %w", op.name, err)
		}
	}
	return out.String(), nil
}

func (op copyOp) apply(ctx context.Context, root *os.Root, out io.Writer) error {
	switch op.name {
	case "echo", "touch":
		if op.path == "" {
			_, err := io.WriteString(out, op.text)
			return err
		}
		flags := os.O_CREATE | os.O_WRONLY
		switch {
		case op.name == "touch":
			if _, err := root.Stat(op.path); err == nil {
				now := time.Now()
				return root.Chtimes(op.path, now, now)
			}
		case op.flag == "append":
			flags |= os.O_APPEND
		default:
			flags |= os.O_TRUNC
		}
		f, err := root.OpenFile(op.path, flags, 0o600)
		if err != nil {
			return err
		}
		_, err = io.WriteString(f, op.text)
		return errors.Join(err, f.Close())
	case "cat":
		f, err := root.Open(op.path)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		info, err := f.Stat()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() || info.Size() > 1<<20 {
			return errors.New("use read on a regular file up to 1 MiB")
		}
		_, err = io.Copy(out, io.LimitReader(f, 1<<20))
		return err
	case "mkdir":
		if op.flag == "-p" {
			return root.MkdirAll(op.path, 0o700)
		}
		return root.Mkdir(op.path, 0o700)
	case "rm":
		if op.flag == "-rf" || op.flag == "-r" {
			return root.RemoveAll(op.path)
		}
		if st, err := root.Stat(op.path); err == nil && st.IsDir() {
			return errors.New("is a directory")
		}
		err := root.Remove(op.path)
		if op.flag == "-f" && errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	case "test":
		info, err := root.Stat(op.path)
		if err != nil {
			return err
		}
		if op.flag == "-d" && !info.IsDir() || op.flag == "-f" && !info.Mode().IsRegular() || op.flag == "-s" && info.Size() == 0 {
			return errors.New("test failed")
		}
		return nil
	case "sleep":
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(op.pause):
			return nil
		}
	}
	return errors.New("unsupported operation")
}
