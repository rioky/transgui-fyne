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
// The forest holds one root per first path component below the
// filesystem root, so downloads outside the default folder (and
// inside it) show as separate roots rather than one chain. The
// empty (unknown) directory is skipped: the caller shows it as a
// flat row above the tree. Children are sorted by label and every
// node's count is its subtree total.
//
// The part of the path shared by every location (e.g.
// /home/reki/Downloads when all downloads live under it) is
// hidden: only the components that distinguish locations are
// shown. When torrents sit directly in the shared directory it
// is kept as a single root node (labelled by its last component,
// e.g. "Downloads") holding the rest as children; otherwise it
// is dropped entirely and its children become the roots. Node
// paths always keep the full directory for filtering.
func buildLocationTree(counts []model.LocationCount) []*locationTreeNode {
	type entry struct {
		components []string
		rootPrefix string
		count      int
	}
	var entries []entry
	for _, lc := range counts {
		if lc.Dir == "" {
			continue
		}
		components, rootPrefix := splitLocationPath(lc.Dir)
		if len(components) == 0 {
			continue
		}
		entries = append(entries, entry{components: components, rootPrefix: rootPrefix, count: lc.Count})
	}
	if len(entries) == 0 {
		return nil
	}
	// Common component prefix, only when every path shares the
	// same filesystem root marker.
	common := entries[0].components
	for _, e := range entries[1:] {
		if e.rootPrefix != entries[0].rootPrefix {
			common = nil
			break
		}
		n := len(common)
		if len(e.components) < n {
			n = len(e.components)
		}
		i := 0
		for i < n && common[i] == e.components[i] {
			i++
		}
		common = common[:i]
		if len(common) == 0 {
			break
		}
	}
	commonPath := ""
	if len(common) > 0 {
		commonPath = joinLocationPath(entries[0].rootPrefix, common)
	}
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
	var commonNode *locationTreeNode
	for _, e := range entries {
		rest := e.components[len(common):]
		if len(rest) == 0 {
			// Torrent(s) directly in the shared directory:
			// keep it as one root node instead of a chain.
			if commonNode == nil {
				commonNode = &locationTreeNode{path: commonPath, label: common[len(common)-1]}
				roots = append(roots, commonNode)
			}
			commonNode.ownCount += e.count
			continue
		}
		level := &roots
		if commonNode != nil {
			level = &commonNode.children
		}
		path := ""
		for i, comp := range e.components {
			if i == 0 {
				path = joinLocationPath(e.rootPrefix, e.components[:1])
			} else {
				path += "/" + comp
			}
			if i < len(common) {
				continue // hidden common part: no node for it
			}
			node := findOrCreate(level, path, comp)
			if i == len(e.components)-1 {
				node.ownCount += e.count
			}
			level = &node.children
		}
	}
	// A common node created after its children were inserted
	// (entries in any order) still needs its children attached;
	// the loop above only descended into it when it already
	// existed. Re-attach: roots that are not the common node
	// become its children when a common node exists.
	if commonNode != nil {
		var rest []*locationTreeNode
		for _, r := range roots {
			if r == commonNode {
				continue
			}
			rest = append(rest, r)
		}
		commonNode.children = append(commonNode.children, rest...)
		roots = []*locationTreeNode{commonNode}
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

// joinLocationPath rebuilds a full normalized path from a root
// prefix ("/", "C:", or "") and components.
func joinLocationPath(rootPrefix string, components []string) string {
	switch rootPrefix {
	case "":
		return strings.Join(components, "/")
	case "/":
		return "/" + strings.Join(components, "/")
	default: // drive letter, e.g. "C:"
		return rootPrefix + "/" + strings.Join(components, "/")
	}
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
	var walk func(nodes []*locationTreeNode, depth int)
	walk = func(nodes []*locationTreeNode, depth int) {
		for _, n := range nodes {
			collapsed := c.locationTreeCollapsed[n.path]
			row := newSidebarLocationRow(c, locationTreeRowText(n), n.path, current == n.path)
			row.depth = depth
			row.tree = true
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
				walk(n.children, depth+1)
			}
		}
	}
	walk(roots, depth)
}

// locationTreeRowText is the display text for a tree node:
// "<component> (<subtree count>)".
func locationTreeRowText(n *locationTreeNode) string {
	return fmt.Sprintf("%s (%d)", n.label, n.count)
}
