package ui

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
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
	Index      int             // position in the original files slice (-1 for dirs)
}

// buildFileNodes builds the top-level directory tree from a flat
// file list, using buildFileTreeChildren for ordering and dir sizes.
// All directories are collapsed by default.
func buildFileNodes(files []model.FileInfo) []*fileNode {
	children, dirSizes, byPath := buildFileTreeChildren(files)
	indexByPath := make(map[string]int, len(files))
	for i, f := range files {
		if _, seen := indexByPath[f.Name]; !seen {
			indexByPath[f.Name] = i
		}
	}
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
					Index:      indexByPath[child],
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
					Index:    -1,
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

// fileNodeNameText returns the display text for the Name column:
// the base name, plus " (total size)" for directories. Indentation
// by depth and the expand/collapse glyph are handled by the cell
// renderer (theme icons), not by the text.
func fileNodeNameText(n *fileNode) string {
	if n.IsDir {
		return fmt.Sprintf("%s (%s)", fileNodeBase(n.Path), formatBytes(n.Size))
	}
	return fileNodeBase(n.Path)
}

// fileDirIcon returns the expand/collapse icon for a directory: both
// are theme chevrons/triangles from the same family (right-pointing
// when collapsed, down-pointing when expanded), unlike the old
// ▶/▼ font glyphs which rendered in different styles.
func fileDirIcon(expanded bool) fyne.Resource {
	if expanded {
		return theme.MenuDropDownIcon()
	}
	return theme.MenuExpandIcon()
}

// fileCellText renders one cell of the file table for a visible node.
// Columns: 0 Name, 1 Size, 2 Progress (a bar when Size > 0, text
// otherwise), 3 Priority, 4 Wanted.
func fileCellText(n *fileNode, col int) string {
	switch col {
	case 0:
		return fileNodeNameText(n)
	case 1:
		return formatBytes(n.Size)
	case 2:
		// Only reached when Size <= 0 (no bar): the downloaded bytes.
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

// fileProgress returns the Downloaded/Size fraction for a node
// (aggregated for directories), and whether a bar can be drawn at
// all (Size > 0).
func fileProgress(n *fileNode) (float64, bool) {
	if n == nil || n.Size <= 0 {
		return 0, false
	}
	return clamp01(float64(n.Downloaded) / float64(n.Size)), true
}

func fileTableHeaders() []string {
	return []string{
		i18n.T(i18n.KeyFileName), i18n.T(i18n.KeyFileSize),
		i18n.T(i18n.KeyFileProgress), i18n.T(i18n.KeyFilePriority),
		i18n.T(i18n.KeyFileWanted),
	}
}

// fileTableCell is a pooled Table cell that morphs by column: a
// label for most columns, a theme-icon + label for directory names,
// a Check in the Wanted column and a Select in the Priority column
// (desktop only, when onWanted/onPriority are non-nil). The
// check/select callbacks read cell.node, which UpdateCell sets
// before each display, so a pooled cell always edits its row.
type fileTableCell struct {
	widget.BaseWidget

	icon          *widget.Icon
	label         *canvas.Text
	label2        *canvas.Text // right part of a split progress percent
	check         *widget.Check
	priority      *widget.Select
	progressTrack *canvas.Rectangle
	progressFill  *canvas.Rectangle

	node         *fileNode
	col          int
	depth        int    // Name column only: indent in 16px steps
	labelText    string // untruncated label text, truncated in Layout
	suppress     bool   // setting check/select from UpdateCell, not a user edit
	showProgress bool
	progress     float64
	progressFull string
	onWanted     func(n *fileNode, wanted bool)
	// priorityHandler is set by the CreateCell factory from the
	// onPriority argument (a func value cannot be stored as a bool
	// without the factory, and set() needs it synchronously).
	priorityHandler bool
}

func newFileTableCell(onWanted func(n *fileNode, wanted bool), onPriority func(n *fileNode, priority int)) *fileTableCell {
	c := &fileTableCell{onWanted: onWanted}
	c.icon = widget.NewIcon(nil)
	c.icon.Hide()
	// canvas.Text (not widget.Label) so the text can be vertically
	// centred in the cell: a Label's RichText block sits at the top
	// of the cell and overflows into the next row at small heights.
	c.label = canvas.NewText("", headerTextColor())
	c.label.TextSize = headerTextSize()
	c.label.Alignment = fyne.TextAlignLeading
	c.label2 = canvas.NewText("", headerTextColor())
	c.label2.TextSize = headerTextSize()
	c.label2.Alignment = fyne.TextAlignLeading
	c.progressTrack = canvas.NewRectangle(color.Transparent)
	c.progressFill = canvas.NewRectangle(color.Transparent)
	c.check = widget.NewCheck("", func(wanted bool) {
		if c.suppress || c.node == nil || c.onWanted == nil {
			return
		}
		c.onWanted(c.node, wanted)
	})
	c.check.Hide()
	c.priority = widget.NewSelect(priorityOptions(), func(name string) {
		if c.suppress || c.node == nil {
			return
		}
		if p, ok := priorityForName(name); ok {
			onPriority(c.node, p)
		}
	})
	c.priority.Hide()
	c.ExtendBaseWidget(c)
	return c
}

// set renders node in column col, showing exactly one control.
func (c *fileTableCell) set(node *fileNode, col int) {
	c.node = node
	c.col = col
	c.depth = 0
	c.icon.Hide()
	c.label.Hide()
	c.label2.Hide()
	c.check.Hide()
	c.priority.Hide()
	c.showProgress = false
	// Layout runs before UpdateCell and only again on resize, so
	// hide the bar immediately when leaving the Progress column.
	if c.Size().Width > 0 {
		c.hideProgressRects()
	}
	if p, ok := fileProgress(node); col == 2 && ok {
		c.showProgress = true
		c.progress = p
		c.progressFull = fmt.Sprintf("%.1f%%", p*100)
		// Layout runs before UpdateCell and only again on resize,
		// so position the bar from the new progress right away.
		if c.Size().Width > 0 {
			c.layoutProgress(c.Size())
		}
		return
	}
	if col == 0 {
		c.depth = node.Depth
		c.labelText = fileNodeNameText(node)
		c.label.Text = c.labelText
		c.label.Show()
		if node.IsDir {
			c.icon.SetResource(fileDirIcon(node.Expanded))
			c.icon.Show()
		}
		return
	}
	if col == 4 && node.File != nil && c.onWanted != nil {
		c.suppress = true
		c.check.SetChecked(node.File.Wanted)
		c.suppress = false
		c.check.Show()
		return
	}
	if col == 3 && node.File != nil && c.priority != nil && c.hasPriorityHandler() {
		c.suppress = true
		c.priority.SetSelected(priorityName(node.File.Priority))
		c.suppress = false
		c.priority.Show()
		return
	}
	c.labelText = fileCellText(node, col)
	c.label.Text = c.labelText
	c.label.Show()
}

// hasPriorityHandler reports whether this cell edits priority: it
// is set at construction from the onPriority argument. The field is
// kept on the cell so set() does not need it again.
func (c *fileTableCell) hasPriorityHandler() bool { return c.priorityHandler }

func (c *fileTableCell) hideProgressRects() {
	if c.progressTrack != nil {
		c.progressTrack.Resize(fyne.NewSize(0, 0))
	}
	if c.progressFill != nil {
		c.progressFill.Resize(fyne.NewSize(0, 0))
	}
	hideProgressText2(c.label2)
}

// layoutProgress draws the Downloaded bar like the main grid and
// peer Progress: track/fill rects with the centred percent split
// at the fill edge.
func (c *fileTableCell) layoutProgress(size fyne.Size) {
	const inset = float32(2)
	barWidth := size.Width - 2*inset
	barHeight := size.Height - 2*inset
	if barWidth < 0 {
		barWidth = 0
	}
	if barHeight < 0 {
		barHeight = 0
	}
	if c.progressTrack != nil {
		c.progressTrack.Resize(fyne.NewSize(barWidth, barHeight))
		c.progressTrack.Move(fyne.NewPos(inset, inset))
	}
	if c.progressFill != nil {
		c.progressFill.Resize(fyne.NewSize(progressFillWidth(barWidth, c.progress), barHeight))
		c.progressFill.Move(fyne.NewPos(inset, inset))
	}
	if c.label == nil {
		return
	}
	c.label.Show()
	textH := headerTextHeight(c.label)
	if textH > size.Height {
		textH = size.Height
	}
	if textH < 0 {
		textH = 0
	}
	y := (size.Height - textH) / 2
	if y < 0 {
		y = 0
	}
	positionProgressText(c.label, c.label2, size.Width, textH, y, c.progress, c.progressFull)
}

func (c *fileTableCell) CreateRenderer() fyne.WidgetRenderer {
	return &fileTableCellRenderer{cell: c}
}

type fileTableCellRenderer struct{ cell *fileTableCell }

func (r *fileTableCellRenderer) Layout(size fyne.Size) {
	c := r.cell
	if c.showProgress {
		c.layoutProgress(size)
		return
	}
	c.hideProgressRects()
	indent := float32(c.depth) * 16
	// Label: shifted right past the expand icon (if any), truncated
	// to the remaining width and vertically centred in the cell.
	if c.label.Visible() {
		x := indent
		if c.icon.Visible() {
			x += 24
		}
		const pad = float32(4)
		width := size.Width - x - pad
		if width < 0 {
			width = 0
		}
		if truncated := truncateToWidth(c.labelText, width); truncated != c.label.Text {
			c.label.Text = truncated
			c.label.Refresh()
		}
		textH := headerTextHeight(c.label)
		if textH > size.Height {
			textH = size.Height
		}
		if textH < 0 {
			textH = 0
		}
		y := (size.Height - textH) / 2
		if y < 0 {
			y = 0
		}
		c.label.Resize(fyne.NewSize(width, textH))
		c.label.Move(fyne.NewPos(x+pad, y))
	}
	if c.icon.Visible() {
		h := float32(24)
		if size.Height < h {
			h = size.Height
		}
		c.icon.Move(fyne.NewPos(indent, (size.Height-h)/2))
		c.icon.Resize(fyne.NewSize(h, h))
	}
	if c.check.Visible() {
		r.layoutControl(c.check, size)
	}
	if c.priority.Visible() {
		r.layoutControl(c.priority, size)
	}
}

// layoutControl sizes a check/select to its minimum height
// (centred vertically) and the full cell width.
func (r *fileTableCellRenderer) layoutControl(w fyne.Widget, size fyne.Size) {
	h := size.Height
	if mh := w.MinSize().Height; mh > 0 && mh < h {
		h = mh
	}
	w.Move(fyne.NewPos(0, (size.Height-h)/2))
	w.Resize(fyne.NewSize(size.Width, h))
}

func (r *fileTableCellRenderer) MinSize() fyne.Size { return fyne.NewSize(0, 20) }
func (r *fileTableCellRenderer) Paint(fyne.Size)    {}
func (r *fileTableCellRenderer) Destroy()           {}
func (r *fileTableCellRenderer) Refresh() {
	if r.cell.label != nil {
		r.cell.label.TextSize = headerTextSize()
		// Progress text colours are set in positionProgressText
		// (the split at the fill edge); other cells use the
		// foreground.
		if !r.cell.showProgress {
			r.cell.label.Color = headerTextColor()
		}
		if r.cell.showProgress {
			r.cell.label.TextStyle = fyne.TextStyle{Bold: true}
		} else {
			r.cell.label.TextStyle = fyne.TextStyle{}
		}
		r.cell.label.Refresh()
	}
	if r.cell.label2 != nil {
		r.cell.label2.TextSize = headerTextSize()
		r.cell.label2.TextStyle = fyne.TextStyle{Bold: true}
		r.cell.label2.Refresh()
	}
	if r.cell.progressFill != nil {
		r.cell.progressFill.FillColor = progressFillColor()
		r.cell.progressFill.Refresh()
	}
	if r.cell.progressTrack != nil {
		r.cell.progressTrack.FillColor = progressTrackColor()
		r.cell.progressTrack.Refresh()
	}
}
func (r *fileTableCellRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.cell.icon, r.cell.progressTrack, r.cell.progressFill, r.cell.label, r.cell.label2, r.cell.check, r.cell.priority}
}

// fileTableRowHeight returns the row height for buildFileTable:
// read-only (mobile) rows stay at 28, while desktop rows with
// in-grid Check/Select controls follow the user's rowHeight
// setting (20px minimum, as in the peer/tracker tables); the
// controls are clamped to the cell height in layoutControl, so
// small rows show them squashed rather than pinned at 40px.
// A non-positive rowHeight defaults to 32.
func fileTableRowHeight(rowHeight int, hasControls bool) float32 {
	if !hasControls {
		return 28
	}
	if rowHeight <= 0 {
		rowHeight = 32
	}
	return float32(headerHeightForRowHeight(rowHeight))
}

// buildFileTable returns an expandable Table for files with columns
// Name, Size, Progress (Downloaded/Size bar), Priority, Wanted.
// Directories are collapsed
// by default; clicking a directory row toggles expand/collapse and
// rebuilds the visible list. onSelect, if non-nil, is called with the
// clicked node's full path (directory or file). onWanted/onPriority,
// when non-nil (desktop), put a Check in the Wanted column and a
// Select in the Priority column for file rows; nil (mobile) keeps
// both columns read-only text. rowHeight, when non-nil, supplies
// the controller's ui.rowHeight setting live (<=0 defaults to 32);
// it only affects the desktop rows (20px minimum, controls
// clamped to the cell height).
func buildFileTable(files []model.FileInfo, onSelect func(path string), onWanted func(n *fileNode, wanted bool), onPriority func(n *fileNode, priority int), rowHeight func() int) *widget.Table {
	roots := buildFileNodes(files)
	visible := visibleFileNodes(roots)
	var table *widget.Table
	table = widget.NewTable(
		func() (int, int) { return len(visible), len(fileTableHeaders()) },
		func() fyne.CanvasObject {
			cell := newFileTableCell(onWanted, onPriority)
			cell.priorityHandler = onPriority != nil
			return cell
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			if cell, ok := obj.(*fileTableCell); ok && id.Row >= 0 && id.Row < len(visible) && id.Col >= 0 && id.Col < len(fileTableHeaders()) {
				cell.set(visible[id.Row], id.Col)
			}
		},
	)
	// The header uses the detail-header renderer so its MinSize
	// follows the row-height setting live: Fyne sizes data rows
	// from max(cell, header) MinSize, so a plain Label header
	// (fixed ~35px MinSize) would pin data rows regardless of
	// SetRowHeight(-1, ...), which only sizes the header row.
	// Wide enough for the Russian headers (Желаемый, Приоритет)
	// and for the in-cell priority Select; the table scrolls
	// horizontally on narrow windows instead of truncating them.
	hasControls := onWanted != nil || onPriority != nil
	headerHeight := func() int {
		rh := 0
		if rowHeight != nil {
			rh = rowHeight()
		}
		return int(fileTableRowHeight(rh, hasControls))
	}
	installDetailHeaders(table, fileTableHeaders, []float32{300, 100, 100, 170, 120}, headerHeight)
	table.SetRowHeight(-1, float32(headerHeight()))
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
	table := buildFileTable(files, func(path string) {
		c.selectedFilePath = path
	}, c.setFileWanted, c.setFilePriority, func() int { return c.rowHeight })
	c.fileTable = table
	c.fileTreeHolder.RemoveAll()
	c.fileTreeHolder.Add(table)
	c.fileTreeHolder.Refresh()
}
