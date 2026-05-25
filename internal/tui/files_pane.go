package tui

import (
	"fmt"
	"strings"

	"github.com/bkmashiro/logograph/internal/filetree"
)

// FilesPane manages the file tree pane.
type FilesPane struct {
	tree     *filetree.Tree
	flatList []*filetree.Node
	cursor   int
	offset   int // scroll offset
	height   int
	width    int
	focused  bool
}

// NewFilesPane creates a new file pane.
func NewFilesPane(tree *filetree.Tree) *FilesPane {
	p := &FilesPane{tree: tree}
	p.refresh()
	return p
}

// refresh rebuilds the flat list from the tree.
func (p *FilesPane) refresh() {
	p.flatList = p.tree.FlatList()
}

// SelectedPath returns the path of the currently selected node (if it's a file).
func (p *FilesPane) SelectedPath() string {
	if p.cursor < 0 || p.cursor >= len(p.flatList) {
		return ""
	}
	n := p.flatList[p.cursor]
	if n.IsDir {
		return ""
	}
	return n.Path
}

// SelectedNode returns the current node.
func (p *FilesPane) SelectedNode() *filetree.Node {
	if p.cursor < 0 || p.cursor >= len(p.flatList) {
		return nil
	}
	return p.flatList[p.cursor]
}

// MoveUp moves cursor up.
func (p *FilesPane) MoveUp() {
	if p.cursor > 0 {
		p.cursor--
		p.clampScroll()
	}
}

// MoveDown moves cursor down.
func (p *FilesPane) MoveDown() {
	if p.cursor < len(p.flatList)-1 {
		p.cursor++
		p.clampScroll()
	}
}

// Top jumps to the first item.
func (p *FilesPane) Top() {
	p.cursor = 0
	p.offset = 0
}

// Bottom jumps to the last item.
func (p *FilesPane) Bottom() {
	if len(p.flatList) > 0 {
		p.cursor = len(p.flatList) - 1
		p.clampScroll()
	}
}

// ToggleExpand expands or collapses the current directory node.
func (p *FilesPane) ToggleExpand() {
	if p.cursor < 0 || p.cursor >= len(p.flatList) {
		return
	}
	n := p.flatList[p.cursor]
	if n.IsDir {
		n.Expanded = !n.Expanded
		p.refresh()
		p.clampScroll()
	}
}

// SelectCurrent returns the path of the current file (for Enter key).
func (p *FilesPane) SelectCurrent() string {
	n := p.SelectedNode()
	if n == nil {
		return ""
	}
	if n.IsDir {
		p.ToggleExpand()
		return ""
	}
	return n.Path
}

// SetCursorToPath sets the cursor to the node matching path.
func (p *FilesPane) SetCursorToPath(path string) {
	for i, n := range p.flatList {
		if n.Path == path {
			p.cursor = i
			p.clampScroll()
			return
		}
	}
}

func (p *FilesPane) clampScroll() {
	if p.height <= 0 {
		return
	}
	if p.cursor < p.offset {
		p.offset = p.cursor
	}
	if p.cursor >= p.offset+p.height {
		p.offset = p.cursor - p.height + 1
	}
}

// SetSize updates the pane dimensions.
func (p *FilesPane) SetSize(w, h int) {
	p.width = w
	p.height = h
}

// Render renders the files pane content (without border).
func (p *FilesPane) Render() string {
	if len(p.flatList) == 0 {
		return "(no files)"
	}

	var sb strings.Builder
	visible := p.flatList
	start := p.offset
	end := start + p.height
	if end > len(visible) {
		end = len(visible)
	}

	for i := start; i < end; i++ {
		n := visible[i]
		line := p.renderNode(n, i == p.cursor)
		// Truncate to width
		if p.width > 2 {
			runes := []rune(line)
			if len(runes) > p.width-2 {
				line = string(runes[:p.width-2])
			}
		}
		sb.WriteString(line)
		sb.WriteString("\n")
	}

	return strings.TrimRight(sb.String(), "\n")
}

func (p *FilesPane) renderNode(n *filetree.Node, selected bool) string {
	indent := strings.Repeat("  ", n.Depth)
	var prefix string
	var name string

	if n.IsDir {
		if n.Expanded {
			prefix = "▼ "
		} else {
			prefix = "▶ "
		}
		name = dirStyle.Render(n.Name + "/")
	} else {
		prefix = "  "
		name = fileStyle.Render(n.Name)
	}

	line := fmt.Sprintf("%s%s%s", indent, prefix, name)

	if selected {
		if p.focused {
			line = selectedItem.Render(fmt.Sprintf("%s%s%s", indent, prefix, n.Name))
		} else {
			line = "▶ " + line
		}
	}

	return line
}

// Filter returns indices of nodes matching the query.
func (p *FilesPane) Filter(query string) []int {
	if query == "" {
		return nil
	}
	query = strings.ToLower(query)
	var matches []int
	for i, n := range p.flatList {
		if strings.Contains(strings.ToLower(n.Name), query) ||
			strings.Contains(strings.ToLower(n.Path), query) {
			matches = append(matches, i)
		}
	}
	return matches
}
