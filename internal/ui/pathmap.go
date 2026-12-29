package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"fyne.io/fyne/v2/dialog"

	"transgui-fyne/internal/i18n"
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

// isLocalServer reports whether the active profile points at this
// machine itself (see isLocalHost), so daemon paths are local paths.
func (c *controller) isLocalServer() bool {
	if c == nil {
		return false
	}
	prof, ok := findProfile(c.profiles, c.activeProfile)
	return ok && prof.IsLocal()
}

// resolveLocalPath turns a daemon (remote) path into a path that can
// be opened on this machine: an explicit path mapping wins (longest
// prefix, see MapRemoteToLocal); for a local server the remote path
// is already local, so it is used as-is without any mapping; a remote
// server without a matching mapping has no local path (ok == false).
func (c *controller) resolveLocalPath(remote string) (string, bool) {
	if strings.TrimSpace(remote) == "" {
		return "", false
	}
	if local := MapRemoteToLocal(remote, c.pathMappings); local != "" {
		return local, true
	}
	if c.isLocalServer() {
		return remote, true
	}
	return "", false
}

// openLocalChecked stats the mapped path before opening it: the OS
// handlers fall back to the home/Documents folder for a missing
// path, which hides the real problem, so a not-yet-downloaded
// folder (or a wrong binding) reports an error instead. A stat
// error other than "not exist" is shown as-is.
func (c *controller) openLocalChecked(local string, isFile bool) {
	if _, err := os.Stat(local); err != nil {
		if os.IsNotExist(err) {
			dialog.ShowError(fmt.Errorf(i18n.T(i18n.KeyLabelPathNotFound), local), c.window)
		} else {
			dialog.ShowError(err, c.window)
		}
		return
	}
	if err := openLocalPath(local, isFile); err != nil {
		dialog.ShowError(err, c.window)
	}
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
