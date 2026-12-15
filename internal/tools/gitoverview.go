package tools

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"time"
)

// GitOverview is for the desktop landing page, not the diff editor. Only
// include the first few paths; neither file contents nor patches belong in
// a background status request.
type GitOverview struct {
	Available bool              `json:"available"`
	Branch    string            `json:"branch"`
	Count     int               `json:"count"`
	Conflicts int               `json:"conflicts"`
	Partial   bool              `json:"partial"`
	Files     []GitOverviewFile `json:"files"`
}

type GitOverviewFile struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

func WorkspaceOverview(ctx context.Context, dir string) GitOverview {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", dir, "--no-optional-locks", "status",
		"--porcelain=v2", "--branch", "--no-ahead-behind", "-z", "--untracked-files=all", "--", ".")
	out := &limitedWriter{max: 2 << 20}
	cmd.Stdout = out
	cmd.WaitDelay = time.Second
	if cmd.Run() != nil {
		return GitOverview{}
	}
	summary := parseOverview(out.buf.Bytes())
	summary.Partial = summary.Partial || out.capped
	return summary
}

func parseOverview(raw []byte) GitOverview {
	result := GitOverview{Available: true, Files: make([]GitOverviewFile, 0, 4)}
	// -z keeps spaces, tabs, leading punctuation and line breaks literal.
	// Rename/copy records have an extra NUL-terminated source path.
	for len(raw) > 0 {
		i := bytes.IndexByte(raw, 0)
		if i < 0 {
			result.Partial = true
			break
		}
		row := raw[:i]
		raw = raw[i+1:]
		if len(row) < 2 {
			continue
		}
		var path []byte
		status := "modified"
		switch row[0] {
		case '#':
			if tail, ok := bytes.CutPrefix(row, []byte("# branch.head ")); ok {
				result.Branch = string(tail)
			}
			continue
		case '?':
			status = "untracked"
			path = row[2:]
		case '1', '2', 'u':
			spaces := 8
			switch row[0] {
			case '2':
				spaces = 9
				end := bytes.IndexByte(raw, 0)
				if end < 0 {
					result.Partial = true
					return result
				}
				raw = raw[end+1:]
				status = "renamed"
			case 'u':
				spaces = 10
				status = "conflict"
				result.Conflicts++
			default:
				if len(row) >= 4 {
					xy := string(row[2:4])
					if strings.Contains(xy, "D") {
						status = "deleted"
					} else if strings.Contains(xy, "A") {
						status = "added"
					}
				}
			}
			path = row
			for i := 0; i < spaces; i++ {
				_, path, _ = bytes.Cut(path, []byte{' '})
			}
		default:
			continue
		}
		if len(path) == 0 {
			result.Partial = true
			continue
		}
		result.Count++
		if len(result.Files) < 4 {
			result.Files = append(result.Files, GitOverviewFile{Path: string(path), Status: status})
		}
	}
	return result
}
