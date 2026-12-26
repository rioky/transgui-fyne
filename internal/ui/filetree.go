package ui

import (
	"fmt"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/model"
)

// buildFileTreeChildren builds the parent -> child-IDs map for a
// widget.Tree from a flat file list. Child IDs are full
// daemon-relative paths (the same strings as model.FileInfo.Name);
// the root ID is "". Directories are implicit: every path prefix of
// a file that is not itself a file is a directory node. Children
// are sorted directories-first, then files, alphabetically within
// each group. dirSizes maps each directory path to the total size
// of all files under it (including nested subdirectories).
// byPath maps each file path to its FileInfo.
func buildFileTreeChildren(files []model.FileInfo) (children map[string][]string, dirSizes map[string]int64, byPath map[string]model.FileInfo) {
	childrenSet := make(map[string]map[string]bool)
	dirSet := make(map[string]bool)
	byPath = make(map[string]model.FileInfo, len(files))
	dirSizes = make(map[string]int64)

	addChild := func(parent, child string) {
		m, ok := childrenSet[parent]
		if !ok {
			m = make(map[string]bool)
			childrenSet[parent] = m
		}
		m[child] = true
	}

	for _, f := range files {
		if f.Name == "" {
			continue
		}
		if _, seen := byPath[f.Name]; !seen {
			byPath[f.Name] = f
		}
		parts := strings.Split(f.Name, "/")
		// Drop empty segments (e.g. leading/trailing slashes).
		parts = slices.DeleteFunc(parts, func(s string) bool { return s == "" })
		if len(parts) == 0 {
			continue
		}
		// Every proper prefix is a directory.
		for i := 1; i < len(parts); i++ {
			dir := strings.Join(parts[:i], "/")
			dirSet[dir] = true
			parent := ""
			if i > 1 {
				parent = strings.Join(parts[:i-1], "/")
			}
			addChild(parent, dir)
			dirSizes[dir] += f.Length
		}
		// The file itself is a child of its parent directory
		// ("" for a top-level file).
		parent := ""
		if len(parts) > 1 {
			parent = strings.Join(parts[:len(parts)-1], "/")
		}
		addChild(parent, f.Name)
	}

	children = make(map[string][]string, len(childrenSet))
	for parent, set := range childrenSet {
		list := make([]string, 0, len(set))
		for child := range set {
			list = append(list, child)
		}
		slices.SortFunc(list, func(a, b string) int {
			aDir, bDir := dirSet[a], dirSet[b]
			if aDir != bDir {
				if aDir {
					return -1
				}
				return 1
			}
			return strings.Compare(a, b)
		})
		children[parent] = list
	}
	return children, dirSizes, byPath
}

// fileTreeBase returns the last path segment of a tree node ID.
func fileTreeBase(uid string) string {
	if i := strings.LastIndex(uid, "/"); i >= 0 {
		return uid[i+1:]
	}
	return uid
}

// fileTreeLabel renders the label for one tree node. Directories
// show their aggregated subtree size; files show size and download
// percentage, plus wanted/priority info when applicable.
func fileTreeLabel(uid string, branch bool, byPath map[string]model.FileInfo, dirSizes map[string]int64) string {
	base := fileTreeBase(uid)
	if branch {
		return fmt.Sprintf("%s (%s)", base, formatBytes(dirSizes[uid]))
	}
	f, ok := byPath[uid]
	if !ok {
		return base
	}
	pct := 0.0
	if f.Length > 0 {
		pct = float64(f.BytesCompleted) * 100 / float64(f.Length)
	}
	label := fmt.Sprintf("%s (%s, %.1f%% downloaded", base, formatBytes(f.Length), pct)
	if f.Wanted {
		label += ", wanted"
	} else {
		label += ", not wanted"
	}
	if f.Priority != 0 {
		label += ", " + priorityName(f.Priority)
	}
	return label + ")"
}

// buildFileTree returns a widget.Tree for files, collapsed by
// default (no branches opened). Child IDs are full paths; the root
// is "". onSelected, if non-nil, is called with the selected node's
// full path (a directory or a file). Labels use ellipsis truncation.
func buildFileTree(files []model.FileInfo, onSelected func(uid string)) *widget.Tree {
	children, dirSizes, byPath := buildFileTreeChildren(files)
	tree := widget.NewTree(
		func(uid widget.TreeNodeID) []widget.TreeNodeID {
			return children[uid]
		},
		func(uid widget.TreeNodeID) bool {
			return len(children[uid]) > 0
		},
		func(branch bool) fyne.CanvasObject {
			return newTruncatedLabel()
		},
		func(uid widget.TreeNodeID, branch bool, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok {
				label.Truncation = fyne.TextTruncateEllipsis
				label.SetText(fileTreeLabel(uid, branch, byPath, dirSizes))
			}
		},
	)
	if onSelected != nil {
		tree.OnSelected = onSelected
	}
	tree.CloseAllBranches()
	return tree
}

// refreshFileTree rebuilds the desktop file tree from the current
// c.detailFiles and swaps it into c.fileTreeHolder. It is a no-op
// before the details pane has been built.
func (c *controller) refreshFileTree() {
	if c.fileTreeHolder == nil {
		return
	}
	var files []model.FileInfo
	if c.detailFiles != nil {
		files = c.detailFiles.Files
	}
	c.selectedFilePath = ""
	tree := buildFileTree(files, func(uid string) {
		c.selectedFilePath = uid
	})
	c.fileTree = tree
	c.fileTreeHolder.RemoveAll()
	c.fileTreeHolder.Add(tree)
	c.fileTreeHolder.Refresh()
}
