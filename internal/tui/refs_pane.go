package tui

import (
	"sort"
	"strings"

	"github.com/bkmashiro/logograph/internal/graph"
)

// RefsMode controls what the refs pane shows.
type RefsMode int

const (
	RefsModeImports    RefsMode = iota // what the file imports (uses)
	RefsModeImportedBy                 // who imports this file (dependents)
)

// RefsPane manages the references pane.
type RefsPane struct {
	g       *graph.Graph
	nodeID  string
	mode    RefsMode
	items   []string
	cursor  int
	offset  int
	height  int
	width   int
	focused bool
}

// NewRefsPane creates a new refs pane.
func NewRefsPane(g *graph.Graph) *RefsPane {
	return &RefsPane{g: g}
}

// SetNode updates the current node and refreshes.
func (p *RefsPane) SetNode(nodeID string) {
	p.nodeID = nodeID
	p.cursor = 0
	p.offset = 0
	p.refresh()
}

// SetMode sets the display mode.
func (p *RefsPane) SetMode(m RefsMode) {
	p.mode = m
	p.cursor = 0
	p.offset = 0
	p.refresh()
}

func (p *RefsPane) refresh() {
	if p.nodeID == "" {
		p.items = nil
		return
	}
	var items []string
	switch p.mode {
	case RefsModeImports:
		items = p.g.Neighbors(p.nodeID)
	case RefsModeImportedBy:
		items = p.g.Dependents(p.nodeID)
	}
	sort.Strings(items)
	p.items = items
}

// SelectedItem returns the currently highlighted item.
func (p *RefsPane) SelectedItem() string {
	if p.cursor < 0 || p.cursor >= len(p.items) {
		return ""
	}
	return p.items[p.cursor]
}

// MoveUp moves cursor up.
func (p *RefsPane) MoveUp() {
	if p.cursor > 0 {
		p.cursor--
		p.clampScroll()
	}
}

// MoveDown moves cursor down.
func (p *RefsPane) MoveDown() {
	if p.cursor < len(p.items)-1 {
		p.cursor++
		p.clampScroll()
	}
}

// Top jumps to first item.
func (p *RefsPane) Top() {
	p.cursor = 0
	p.offset = 0
}

// Bottom jumps to last item.
func (p *RefsPane) Bottom() {
	if len(p.items) > 0 {
		p.cursor = len(p.items) - 1
		p.clampScroll()
	}
}

func (p *RefsPane) clampScroll() {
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

// SetSize updates dimensions.
func (p *RefsPane) SetSize(w, h int) {
	p.width = w
	p.height = h
}

// Render renders the refs pane content.
func (p *RefsPane) Render() string {
	var sb strings.Builder

	// Header
	var header string
	switch p.mode {
	case RefsModeImports:
		header = sectionHeaderStyle.Render("IMPORTS")
	case RefsModeImportedBy:
		header = sectionHeaderStyle.Render("IMPORTED BY")
	}
	sb.WriteString(header)
	sb.WriteString("\n")

	if p.nodeID == "" {
		sb.WriteString(statusBarStyle.Render("(select a file)"))
		return sb.String()
	}

	if len(p.items) == 0 {
		sb.WriteString(statusBarStyle.Render("(none)"))
		return sb.String()
	}

	start := p.offset
	end := start + p.height - 2 // account for header
	if end > len(p.items) {
		end = len(p.items)
	}
	if start < 0 {
		start = 0
	}

	for i := start; i < end; i++ {
		item := p.items[i]
		node, ok := p.g.Nodes[item]

		var line string
		bullet := bulletStyle.Render("• ")

		if ok && node.Kind == graph.KindExternal {
			line = bullet + externalStyle.Render(item)
		} else if p.mode == RefsModeImports {
			line = bullet + importStyle.Render(item)
		} else {
			line = bullet + importedByStyle.Render(item)
		}

		if i == p.cursor && p.focused {
			line = selectedItem.Render("• " + item)
		} else if i == p.cursor {
			line = highlightStyle.Render("▶ " + item)
		}

		// Truncate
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
