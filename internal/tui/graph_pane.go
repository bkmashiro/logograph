package tui

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bkmashiro/logograph/internal/graph"
)

// GraphPane renders a 2-level subgraph centered on the selected node.
type GraphPane struct {
	g        *graph.Graph
	nodeID   string
	cursor   int    // cursor within visible nodes list
	visNodes []string // ordered list of visible nodes for cursor nav
	height   int
	width    int
	focused  bool
}

// NewGraphPane creates a new graph pane.
func NewGraphPane(g *graph.Graph) *GraphPane {
	return &GraphPane{g: g}
}

// SetNode updates the center node.
func (p *GraphPane) SetNode(nodeID string) {
	p.nodeID = nodeID
	p.cursor = 0
	p.buildVisNodes()
}

func (p *GraphPane) buildVisNodes() {
	if p.nodeID == "" {
		p.visNodes = nil
		return
	}
	seen := map[string]bool{p.nodeID: true}
	var nodes []string
	nodes = append(nodes, p.nodeID)

	// Level 1: direct imports
	for _, n := range sortedStrings(p.g.Neighbors(p.nodeID)) {
		if !seen[n] {
			seen[n] = true
			nodes = append(nodes, n)
		}
	}
	// Level 1: who imports us
	for _, n := range sortedStrings(p.g.Dependents(p.nodeID)) {
		if !seen[n] {
			seen[n] = true
			nodes = append(nodes, n)
		}
	}
	p.visNodes = nodes
}

// SelectedNode returns the currently highlighted node ID.
func (p *GraphPane) SelectedNode() string {
	if p.cursor < 0 || p.cursor >= len(p.visNodes) {
		return ""
	}
	return p.visNodes[p.cursor]
}

// MoveUp moves cursor up.
func (p *GraphPane) MoveUp() {
	if p.cursor > 0 {
		p.cursor--
	}
}

// MoveDown moves cursor down.
func (p *GraphPane) MoveDown() {
	if p.cursor < len(p.visNodes)-1 {
		p.cursor++
	}
}

// Top goes to first.
func (p *GraphPane) Top() { p.cursor = 0 }

// Bottom goes to last.
func (p *GraphPane) Bottom() {
	if len(p.visNodes) > 0 {
		p.cursor = len(p.visNodes) - 1
	}
}

// SetSize updates dimensions.
func (p *GraphPane) SetSize(w, h int) {
	p.width = w
	p.height = h
}

// Render renders the graph pane content.
func (p *GraphPane) Render() string {
	if p.nodeID == "" {
		return statusBarStyle.Render("(select a file to view its graph)")
	}

	var sb strings.Builder

	// Build a layered layout:
	//   Layer -1: nodes that import us (dependents)
	//   Layer  0: current node
	//   Layer  1: direct imports
	//   Layer  2: imports of imports (2nd level)

	dependents := sortedStrings(p.g.Dependents(p.nodeID))
	imports := sortedStrings(p.g.Neighbors(p.nodeID))

	// Collect 2nd level imports
	level2 := map[string][]string{} // import -> its imports
	for _, imp := range imports {
		lvl2 := sortedStrings(p.g.Neighbors(imp))
		if len(lvl2) > 0 {
			level2[imp] = lvl2
		}
	}

	maxWidth := p.width - 2
	if maxWidth < 20 {
		maxWidth = 20
	}

	// ── SECTION: IMPORTED BY ────────────────────────────
	if len(dependents) > 0 {
		sb.WriteString(sectionHeaderStyle.Render("IMPORTED BY") + "\n")
		for _, dep := range dependents {
			short := shortName(dep)
			box := renderBox(short, dep == p.SelectedNode() && p.focused)
			// Draw arrow: dep ──▶ [current]
			sb.WriteString(indentBox(box, 2) + "\n")
			sb.WriteString(edgeStyle.Render("    │") + "\n")
			sb.WriteString(edgeStyle.Render("    ▼") + "\n")
		}
	}

	// ── SECTION: CURRENT NODE ───────────────────────────
	{
		short := shortName(p.nodeID)
		box := renderBox(short, p.nodeID == p.SelectedNode() && p.focused)
		sb.WriteString(indentBox(box, 2) + "\n")
	}

	// ── SECTION: IMPORTS ────────────────────────────────
	if len(imports) > 0 {
		for _, imp := range imports {
			sb.WriteString(edgeStyle.Render("    │") + "\n")
			sb.WriteString(edgeStyle.Render("    ▼") + "\n")

			short := shortName(imp)
			box := renderBox(short, imp == p.SelectedNode() && p.focused)
			sb.WriteString(indentBox(box, 2) + "\n")

			// 2nd level
			if l2, ok := level2[imp]; ok {
				for j, l2imp := range l2 {
					if j >= 3 { // limit to 3 per node
						sb.WriteString(edgeStyle.Render("        ···") + "\n")
						break
					}
					sb.WriteString(edgeStyle.Render("        │") + "\n")
					sb.WriteString(edgeStyle.Render("        ▼") + "\n")
					short2 := shortName(l2imp)
					node2, ok2 := p.g.Nodes[l2imp]
					var box2 string
					if ok2 && node2.Kind == graph.KindExternal {
						box2 = renderExtBox(short2)
					} else {
						box2 = renderBox(short2, l2imp == p.SelectedNode() && p.focused)
					}
					sb.WriteString(indentBox(box2, 8) + "\n")
				}
			}
		}
	} else {
		sb.WriteString("\n" + statusBarStyle.Render("  (no imports)") + "\n")
	}

	// Limit output to pane height
	lines := strings.Split(sb.String(), "\n")
	if len(lines) > p.height {
		lines = lines[:p.height]
	}

	// Truncate lines to width
	result := make([]string, len(lines))
	for i, l := range lines {
		runes := []rune(stripAnsi(l))
		if len(runes) > maxWidth {
			// Truncate the raw string by counting runes
			result[i] = truncateLine(l, maxWidth)
		} else {
			result[i] = l
		}
	}

	return strings.Join(result, "\n")
}

func renderBox(label string, selected bool) string {
	maxLen := 20
	if len([]rune(label)) > maxLen {
		label = string([]rune(label)[:maxLen-1]) + "…"
	}
	top := fmt.Sprintf("┌%s┐", strings.Repeat("─", len([]rune(label))+2))
	mid := fmt.Sprintf("│ %s │", label)
	bot := fmt.Sprintf("└%s┘", strings.Repeat("─", len([]rune(label))+2))

	if selected {
		return selectedNodeStyle.Render(top) + "\n" +
			selectedNodeStyle.Render(mid) + "\n" +
			selectedNodeStyle.Render(bot)
	}
	return nodeStyle.Render(top) + "\n" +
		nodeStyle.Render(mid) + "\n" +
		nodeStyle.Render(bot)
}

func renderExtBox(label string) string {
	maxLen := 20
	if len([]rune(label)) > maxLen {
		label = string([]rune(label)[:maxLen-1]) + "…"
	}
	top := fmt.Sprintf("╌%s╌", strings.Repeat("╌", len([]rune(label))+2))
	mid := fmt.Sprintf("╎ %s ╎", label)
	bot := fmt.Sprintf("╌%s╌", strings.Repeat("╌", len([]rune(label))+2))

	return extNodeStyle.Render(top) + "\n" +
		extNodeStyle.Render(mid) + "\n" +
		extNodeStyle.Render(bot)
}

func indentBox(box string, indent int) string {
	pad := strings.Repeat(" ", indent)
	lines := strings.Split(box, "\n")
	result := make([]string, len(lines))
	for i, l := range lines {
		result[i] = pad + l
	}
	return strings.Join(result, "\n")
}

func shortName(id string) string {
	// For file paths, return the base name
	base := filepath.Base(id)
	if base == "." || base == "" {
		return id
	}
	// For long package paths, shorten
	parts := strings.Split(id, "/")
	if len(parts) > 2 {
		return "…/" + strings.Join(parts[len(parts)-2:], "/")
	}
	return id
}

func sortedStrings(s []string) []string {
	sort.Strings(s)
	return s
}

// stripAnsi removes ANSI escape sequences (approximate).
func stripAnsi(s string) string {
	var result strings.Builder
	inEsc := false
	for _, r := range s {
		if inEsc {
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		if r == '\x1b' {
			inEsc = true
			continue
		}
		result.WriteRune(r)
	}
	return result.String()
}

func truncateLine(s string, maxRunes int) string {
	var result strings.Builder
	count := 0
	inEsc := false
	for _, r := range s {
		if inEsc {
			result.WriteRune(r)
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		if r == '\x1b' {
			inEsc = true
			result.WriteRune(r)
			continue
		}
		if count >= maxRunes {
			break
		}
		result.WriteRune(r)
		count++
	}
	return result.String()
}
