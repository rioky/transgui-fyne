package ui

import (
	"fmt"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"transgui-fyne/internal/i18n"
	"transgui-fyne/internal/model"
)

// buildFileTreeChildren builds the parent -> child-IDs map for a
// file tree from a flat file list. Child IDs are full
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

// fileNode is one entry in the directory tree built from FileInfo
// paths. Directories aggregate size/downloaded from all files under
// them; files carry their FileInfo.
type fileNode struct {
	Path       string // full daemon-relative path
	IsDir      bool
	Depth      int   // 0 = top-level
	Size       int64 // aggregated for dirs, own length for files
	Downloaded int64 // aggregated BytesCompleted for dirs, own for files
	Children   []*fileNode
	Expanded   bool            // directories only; all collapsed by default
	File       *model.FileInfo // nil for directories
}

// buildFileNodes builds the top-level directory tree from a flat
// file list, using buildFileTreeChildren for ordering and dir sizes.
// All directories are collapsed by default.
func buildFileNodes(files []model.FileInfo) []*fileNode {
	children, dirSizes, byPath := buildFileTreeChildren(files)
	var build func(parent string, depth int) []*fileNode
	build = func(parent string, depth int) []*fileNode {
		var out []*fileNode
		for _, child := range children[parent] {
			if fi, ok := byPath[child]; ok {
				// File node.
				f := fi // copy
				out = append(out, &fileNode{
					Path:       child,
					IsDir:      false,
					Depth:      depth,
					Size:       f.Length,
					Downloaded: f.BytesCompleted,
					File:       &f,
				})
			} else {
				// Directory node: aggregate Downloaded from children
				// (post-order, so nested dirs already aggregated).
				node := &fileNode{
					Path:     child,
					IsDir:    true,
					Depth:    depth,
					Size:     dirSizes[child],
					Expanded: false,
				}
				node.Children = build(child, depth+1)
				for _, ch := range node.Children {
					node.Downloaded += ch.Downloaded
				}
				out = append(out, node)
			}
		}
		return out
	}
	return build("", 0)
}

// visibleFileNodes returns the DFS-ordered list of nodes currently
// visible: a node is included, and its children only if it is an
// expanded directory.
func visibleFileNodes(roots []*fileNode) []*fileNode {
	var out []*fileNode
	var walk func(nodes []*fileNode)
	walk = func(nodes []*fileNode) {
		for _, n := range nodes {
			out = append(out, n)
			if n.IsDir && n.Expanded {
				walk(n.Children)
			}
		}
	}
	walk(roots)
	return out
}

// findFileNode returns the node with the given path, searching the
// whole tree (including collapsed children), or nil.
func findFileNode(roots []*fileNode, path string) *fileNode {
	for _, n := range roots {
		if n.Path == path {
			return n
		}
		if found := findFileNode(n.Children, path); found != nil {
			return found
		}
	}
	return nil
}

// fileNodeBase returns the last path segment of a node path.
func fileNodeBase(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// fileNodeNameText renders the Name column for a node: indent by
// depth, "▶"/"▼" prefix for directories, base name, and for
// directories " (total size)".
func fileNodeNameText(n *fileNode) string {
	indent := strings.Repeat("  ", n.Depth)
	if n.IsDir {
		prefix := "▶"
		if n.Expanded {
			prefix = "▼"
		}
		return fmt.Sprintf("%s%s %s (%s)", indent, prefix, fileNodeBase(n.Path), formatBytes(n.Size))
	}
	return indent + fileNodeBase(n.Path)
}

// fileCellText renders one cell of the file table for a visible node.
// Columns: 0 Name, 1 Size, 2 Downloaded, 3 Priority, 4 Wanted.
func fileCellText(n *fileNode, col int) string {
	switch col {
	case 0:
		return fileNodeNameText(n)
	case 1:
		return formatBytes(n.Size)
	case 2:
		if n.IsDir {
			return formatBytes(n.Downloaded)
		}
		if n.File != nil && n.File.Length > 0 {
			pct := float64(n.File.BytesCompleted) * 100 / float64(n.File.Length)
			return fmt.Sprintf("%s (%.1f%%)", formatBytes(n.Downloaded), pct)
		}
		return formatBytes(n.Downloaded)
	case 3:
		if n.IsDir || n.File == nil {
			return "-"
		}
		return priorityName(n.File.Priority)
	case 4:
		if n.IsDir || n.File == nil {
			return "-"
		}
		if n.File.Wanted {
			return "yes"
		}
		return "no"
	default:
		return ""
	}
}

func fileTableHeaders() []string {
	return []string{
		i18n.T(i18n.KeyFileName), i18n.T(i18n.KeyFileSize),
		i18n.T(i18n.KeyFileDownloaded), i18n.T(i18n.KeyFilePriority),
		i18n.T(i18n.KeyFileWanted),
	}
}

// buildFileTable returns an expandable Table for files with columns
// Name, Size, Downloaded, Priority, Wanted. Directories are collapsed
// by default; clicking a directory row toggles expand/collapse and
// rebuilds the visible list. onSelect, if non-nil, is called with the
// clicked node's full path (directory or file). interactive is kept
// for callers distinguishing desktop (wanted toggle) vs mobile
// (read-only); the table itself behaves the same.
func buildFileTable(files []model.FileInfo, interactive bool, onSelect func(path string)) *widget.Table {
	_ = interactive
	roots := buildFileNodes(files)
	visible := visibleFileNodes(roots)
	var table *widget.Table
	table = widget.NewTable(
		func() (int, int) { return len(visible), len(fileTableHeaders()) },
		func() fyne.CanvasObject { return newTruncatedLabel() },
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			if label, ok := obj.(*widget.Label); ok && id.Row >= 0 && id.Row < len(visible) && id.Col >= 0 && id.Col < len(fileTableHeaders()) {
				label.SetText(fileCellText(visible[id.Row], id.Col))
			}
		},
	)
	table.ShowHeaderRow = true
	table.ShowHeaderColumn = false
	table.CreateHeader = func() fyne.CanvasObject { return newTruncatedLabel() }
	table.UpdateHeader = func(id widget.TableCellID, template fyne.CanvasObject) {
		if label, ok := template.(*widget.Label); ok && id.Col >= 0 && id.Col < len(fileTableHeaders()) {
			label.SetText(fileTableHeaders()[id.Col])
		}
	}
	table.SetColumnWidth(0, 320)
	table.SetColumnWidth(1, 110)
	table.SetColumnWidth(2, 140)
	table.SetColumnWidth(3, 100)
	table.SetColumnWidth(4, 80)
	table.SetRowHeight(-1, 28)
	table.OnSelected = func(id widget.TableCellID) {
		if id.Row < 0 || id.Row >= len(visible) {
			return
		}
		node := visible[id.Row]
		if node.IsDir {
			node.Expanded = !node.Expanded
			visible = visibleFileNodes(roots)
			table.Refresh()
			// Clear the Table's selection so a repeat click on
			// the same directory row fires OnSelected again
			// (Table.Select early-returns when the cell is
			// already selected). Files keep their highlight.
			table.UnselectAll()
		}
		if onSelect != nil {
			onSelect(node.Path)
		}
	}
	return table
}

// refreshFileTree rebuilds the desktop file table from the current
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
	table := buildFileTable(files, true, func(path string) {
		c.selectedFilePath = path
	})
	c.fileTable = table
	c.fileTreeHolder.RemoveAll()
	c.fileTreeHolder.Add(table)
	c.fileTreeHolder.Refresh()
}
