package ui

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"transgui-fyne/internal/model"
)

// locationTreeNode is one directory in the sidebar locations tree.
// path is the normalized full path ("/data/Torrents", "C:/Users/...");
// label is the single component shown. count is the subtree total
// (torrents in this directory or any descendant); ownCount is only
// the torrents whose downloadDir is exactly this path.
type locationTreeNode struct {
	path     string
	label    string
	ownCount int
	count    int
	children []*locationTreeNode
}

// splitLocationPath splits a downloadDir into path components,
// dropping the filesystem root marker (leading "/" or a "C:" drive
// letter). It returns the components and the root prefix used to
// rebuild full paths ("/", "C:", or "" for a relative path).
func splitLocationPath(dir string) (components []string, rootPrefix string) {
	norm := model.NormalizeDirPath(dir)
	if norm == "" {
		return nil, ""
	}
	if strings.HasPrefix(norm, "/") {
		rootPrefix = "/"
	}
	parts := strings.Split(norm, "/")
	for _, p := range parts {
		if p == "" {
			continue
		}
		if len(p) == 2 && p[1] == ':' && len(components) == 0 {
			rootPrefix = p
			continue
		}
		components = append(components, p)
	}
	if len(components) == 0 {
		return nil, rootPrefix
	}
	return components, rootPrefix
}

// buildLocationTree builds a forest from LocationCounts. The top
// level holds one root per first path component below the
// filesystem root, so downloads outside the default folder (and
// inside it) show as separate roots rather than one chain. The
// empty (unknown) directory is skipped: the caller shows it as a
// flat row above the tree. Children are sorted by label and every
// node's count is its subtree total.
func buildLocationTree(counts []model.LocationCount) []*locationTreeNode {
	var roots []*locationTreeNode
	findOrCreate := func(children *[]*locationTreeNode, path, label string) *locationTreeNode {
		for _, n := range *children {
			if n.path == path {
				return n
			}
		}
		n := &locationTreeNode{path: path, label: label}
		*children = append(*children, n)
		return n
	}
	for _, lc := range counts {
		if lc.Dir == "" {
			continue
		}
		components, rootPrefix := splitLocationPath(lc.Dir)
		if len(components) == 0 {
			continue
		}
		level := &roots
		path := ""
		for i, comp := range components {
			if i == 0 {
				switch rootPrefix {
				case "":
					path = comp
				case "/":
					path = "/" + comp
				default: // drive letter, e.g. "C:"
					path = rootPrefix + "/" + comp
				}
			} else {
				path += "/" + comp
			}
			node := findOrCreate(level, path, comp)
			if i == len(components)-1 {
				node.ownCount += lc.Count
			}
			level = &node.children
		}
	}
	var finalize func(n *locationTreeNode)
	finalize = func(n *locationTreeNode) {
		n.count = n.ownCount
		for _, child := range n.children {
			finalize(child)
			n.count += child.count
		}
		sort.Slice(n.children, func(i, j int) bool { return n.children[i].label < n.children[j].label })
	}
	for _, root := range roots {
		finalize(root)
	}
	sort.Slice(roots, func(i, j int) bool { return roots[i].label < roots[j].label })
	return roots
}

// toggleLocationTreeCollapsed flips a tree node's collapsed state,
// persists the whole set (normalized paths -> collapsed) and
// rebuilds the location list so the node expands/collapses.
func (c *controller) toggleLocationTreeCollapsed(path string) {
	if c.app == nil {
		return
	}
	path = model.NormalizeDirPath(path)
	if c.locationTreeCollapsed == nil {
		c.locationTreeCollapsed = make(map[string]bool)
	}
	if c.locationTreeCollapsed[path] {
		delete(c.locationTreeCollapsed, path)
	} else {
		c.locationTreeCollapsed[path] = true
	}
	if b, err := json.Marshal(c.locationTreeCollapsed); err == nil {
		c.app.Preferences().SetString(prefLocationTreeCollapsed, string(b))
	}
	c.sidebarLocationsSig = ""
	c.rebuildSidebarLocations()
}

// addLocationTreeRows appends sidebar rows for a forest, in
// depth-first order, skipping the children of collapsed nodes.
// A row tap on the arrow zone toggles expansion; a tap elsewhere
// filters by the node's path prefix (the whole subtree).
func (c *controller) addLocationTreeRows(roots []*locationTreeNode, depth int) {
	current := ""
	if c.store != nil {
		current = model.NormalizeDirPath(c.store.Location())
	}
	var walk func(nodes []*locationTreeNode)
	walk = func(nodes []*locationTreeNode) {
		for _, n := range nodes {
			collapsed := c.locationTreeCollapsed[n.path]
			row := newSidebarLocationRow(c, locationTreeRowText(n), n.path, current == n.path)
			row.depth = depth
			row.prefix = true
			row.hasChildren = len(n.children) > 0
			row.collapsed = collapsed
			if row.hasChildren {
				node := n
				row.onToggle = func() { c.toggleLocationTreeCollapsed(node.path) }
			}
			c.sidebarLocationButtons = append(c.sidebarLocationButtons, row)
			c.sidebarLocationBox.Add(row)
			if len(n.children) > 0 && !collapsed {
				walk(n.children)
			}
		}
	}
	walk(roots)
}

// locationTreeRowText is the display text for a tree node:
// "<component> (<subtree count>)".
func locationTreeRowText(n *locationTreeNode) string {
	return fmt.Sprintf("%s (%d)", n.label, n.count)
}
