package ui

import (
	"encoding/json"
	"os/exec"
	"runtime"
	"strings"
)

// PathMapping maps a daemon (remote) path prefix to a local prefix.
type PathMapping struct {
	Remote string `json:"remote"`
	Local  string `json:"local"`
}

func parsePathMappings(s string) []PathMapping {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	var mappings []PathMapping
	if err := json.Unmarshal([]byte(s), &mappings); err != nil {
		return nil
	}
	out := mappings[:0]
	for _, m := range mappings {
		if strings.TrimSpace(m.Remote) != "" && strings.TrimSpace(m.Local) != "" {
			out = append(out, m)
		}
	}
	return out
}

func encodePathMappings(mappings []PathMapping) string {
	if len(mappings) == 0 {
		return "[]"
	}
	b, err := json.Marshal(mappings)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// MapRemoteToLocal maps a remote path to a local path using the longest
// matching remote prefix. Returns "" if no mapping matches.
func MapRemoteToLocal(remote string, mappings []PathMapping) string {
	var best *PathMapping
	for i := range mappings {
		m := mappings[i]
		if m.Remote == "" {
			continue
		}
		if remote == m.Remote {
			return m.Local
		}
		// Prefix match only at a path boundary, so "/home/user/Downloads2"
		// does not match "/home/user/Downloads".
		if strings.HasPrefix(remote, m.Remote) {
			rest := remote[len(m.Remote):]
			if rest == "" || rest[0] == '/' || rest[0] == '\\' || strings.HasSuffix(m.Remote, "/") || strings.HasSuffix(m.Remote, "\\") {
				if best == nil || len(m.Remote) > len(best.Remote) {
					best = &mappings[i]
				}
			}
		}
	}
	if best == nil {
		return ""
	}
	rest := remote[len(best.Remote):]
	if rest == "" {
		return best.Local
	}
	sep := "/"
	if strings.Contains(best.Local, "\\") {
		sep = "\\"
		rest = strings.ReplaceAll(rest, "/", "\\")
	}
	return strings.TrimRight(best.Local, "/\\") + sep + strings.TrimLeft(rest, "/\\")
}

// openLocalPath opens a local path with the OS default handler.
// isFile selects file semantics on Windows (rundll32 vs explorer).
func openLocalPath(localPath string, isFile bool) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		if isFile {
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", localPath)
		} else {
			cmd = exec.Command("explorer", localPath)
		}
	case "darwin":
		cmd = exec.Command("open", localPath)
	default: // linux and others
		cmd = exec.Command("xdg-open", localPath)
	}
	return cmd.Start()
}
