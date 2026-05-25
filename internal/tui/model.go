package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/bkmashiro/logograph/internal/filetree"
	"github.com/bkmashiro/logograph/internal/graph"
)

// Pane identifies the active pane.
type Pane int

const (
	PaneFiles Pane = iota
	PaneGraph
	PaneRefs
	paneCount
)

const maxHistory = 20

// Model is the top-level bubbletea model.
type Model struct {
	// Data
	repoPath string
	g        *graph.Graph
	lang     string
	tree     *filetree.Tree

	// Panes
	filesPane *FilesPane
	graphPane *GraphPane
	refsPane  *RefsPane

	// Overlays
	search *SearchOverlay
	help   *HelpOverlay

	// State
	activePane   Pane
	selectedFile string
	history      []string

	// Key map
	keys KeyMap

	// Terminal size
	width  int
	height int

	// Error message to display
	errMsg string
}

// NewModel constructs the TUI model.
func NewModel(repoPath string, g *graph.Graph, lang string) *Model {
	tree, err := filetree.Build(repoPath)
	if err != nil {
		tree = &filetree.Tree{RootPath: repoPath}
	}

	m := &Model{
		repoPath:   repoPath,
		g:          g,
		lang:       lang,
		tree:       tree,
		filesPane:  NewFilesPane(tree),
		graphPane:  NewGraphPane(g),
		refsPane:   NewRefsPane(g),
		search:     NewSearchOverlay(),
		help:       NewHelpOverlay(),
		activePane: PaneFiles,
		keys:       DefaultKeyMap(),
	}
	return m
}

// Init is called once when the program starts.
func (m *Model) Init() tea.Cmd {
	return nil
}

// Update handles messages.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updatePaneSizes()
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	// Pass through to search input if active
	if m.search.Active {
		var cmd tea.Cmd
		m.search.input, cmd = m.search.input.Update(msg)
		m.updateSearchResults()
		return m, cmd
	}

	return m, nil
}

func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Help overlay intercepts all keys
	if m.help.Active {
		switch {
		case key.Matches(msg, m.keys.Help), key.Matches(msg, m.keys.Back):
			m.help.Toggle()
		}
		return m, nil
	}

	// Search overlay
	if m.search.Active {
		switch {
		case key.Matches(msg, m.keys.Back):
			m.search.Close()
			return m, nil
		case key.Matches(msg, m.keys.Enter):
			sel := m.search.Selected()
			if sel != "" {
				m.search.Close()
				m.selectFile(sel)
			}
			return m, nil
		case key.Matches(msg, m.keys.Up):
			m.search.MoveUp()
			return m, nil
		case key.Matches(msg, m.keys.Down):
			m.search.MoveDown()
			return m, nil
		default:
			var cmd tea.Cmd
			m.search.input, cmd = m.search.input.Update(msg)
			m.updateSearchResults()
			return m, cmd
		}
	}

	// Global keys
	switch {
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit
	case key.Matches(msg, m.keys.Help):
		m.help.Toggle()
		return m, nil
	case key.Matches(msg, m.keys.Search):
		m.search.Open()
		m.updateSearchResults()
		return m, nil
	case key.Matches(msg, m.keys.Tab):
		m.activePane = (m.activePane + 1) % paneCount
		m.updateFocus()
		return m, nil
	case key.Matches(msg, m.keys.Left):
		if m.activePane > 0 {
			m.activePane--
		}
		m.updateFocus()
		return m, nil
	case key.Matches(msg, m.keys.Right):
		if m.activePane < paneCount-1 {
			m.activePane++
		}
		m.updateFocus()
		return m, nil
	case key.Matches(msg, m.keys.Back):
		m.goBack()
		return m, nil
	case key.Matches(msg, m.keys.Deps):
		m.refsPane.SetMode(RefsModeImportedBy)
		return m, nil
	case key.Matches(msg, m.keys.Uses):
		m.refsPane.SetMode(RefsModeImports)
		return m, nil
	}

	// Pane-specific keys
	switch m.activePane {
	case PaneFiles:
		return m.handleFilesKey(msg)
	case PaneGraph:
		return m.handleGraphKey(msg)
	case PaneRefs:
		return m.handleRefsKey(msg)
	}

	return m, nil
}

func (m *Model) handleFilesKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Up):
		m.filesPane.MoveUp()
	case key.Matches(msg, m.keys.Down):
		m.filesPane.MoveDown()
	case key.Matches(msg, m.keys.Top):
		m.filesPane.Top()
	case key.Matches(msg, m.keys.Bottom):
		m.filesPane.Bottom()
	case key.Matches(msg, m.keys.Space):
		m.filesPane.ToggleExpand()
	case key.Matches(msg, m.keys.Enter):
		path := m.filesPane.SelectCurrent()
		if path != "" {
			m.selectFile(path)
		}
	}
	return m, nil
}

func (m *Model) handleGraphKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Up):
		m.graphPane.MoveUp()
	case key.Matches(msg, m.keys.Down):
		m.graphPane.MoveDown()
	case key.Matches(msg, m.keys.Top):
		m.graphPane.Top()
	case key.Matches(msg, m.keys.Bottom):
		m.graphPane.Bottom()
	case key.Matches(msg, m.keys.Enter):
		sel := m.graphPane.SelectedNode()
		if sel != "" && sel != m.selectedFile {
			node, ok := m.g.Nodes[sel]
			if ok && node.Kind == graph.KindFile {
				m.selectFile(sel)
			}
		}
	}
	return m, nil
}

func (m *Model) handleRefsKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Up):
		m.refsPane.MoveUp()
	case key.Matches(msg, m.keys.Down):
		m.refsPane.MoveDown()
	case key.Matches(msg, m.keys.Top):
		m.refsPane.Top()
	case key.Matches(msg, m.keys.Bottom):
		m.refsPane.Bottom()
	case key.Matches(msg, m.keys.Enter):
		sel := m.refsPane.SelectedItem()
		if sel != "" {
			node, ok := m.g.Nodes[sel]
			if ok && node.Kind == graph.KindFile {
				m.selectFile(sel)
			}
		}
	}
	return m, nil
}

// selectFile changes the selected file, updates all panes, and pushes to history.
func (m *Model) selectFile(path string) {
	if m.selectedFile != "" && m.selectedFile != path {
		m.history = append(m.history, m.selectedFile)
		if len(m.history) > maxHistory {
			m.history = m.history[len(m.history)-maxHistory:]
		}
	}
	m.selectedFile = path
	m.graphPane.SetNode(path)
	m.refsPane.SetNode(path)
	m.filesPane.SetCursorToPath(path)
}

// goBack pops the history stack.
func (m *Model) goBack() {
	if len(m.history) == 0 {
		return
	}
	prev := m.history[len(m.history)-1]
	m.history = m.history[:len(m.history)-1]
	m.selectedFile = prev
	m.graphPane.SetNode(prev)
	m.refsPane.SetNode(prev)
	m.filesPane.SetCursorToPath(prev)
}

// updateSearchResults refreshes search results based on current query.
func (m *Model) updateSearchResults() {
	query := m.search.Query()
	if query == "" {
		m.search.UpdateResults(nil)
		return
	}
	query = strings.ToLower(query)
	allFiles := m.tree.AllFiles()
	var results []string
	for _, f := range allFiles {
		if strings.Contains(strings.ToLower(f), query) {
			results = append(results, f)
			if len(results) >= 20 {
				break
			}
		}
	}
	m.search.UpdateResults(results)
}

// updateFocus sets the focused state on panes.
func (m *Model) updateFocus() {
	m.filesPane.focused = m.activePane == PaneFiles
	m.graphPane.focused = m.activePane == PaneGraph
	m.refsPane.focused = m.activePane == PaneRefs
}

// updatePaneSizes distributes terminal space among panes.
func (m *Model) updatePaneSizes() {
	if m.width == 0 || m.height == 0 {
		return
	}

	// Reserve 2 rows: 1 for status bar, 1 for key hints
	contentH := m.height - 2
	if contentH < 5 {
		contentH = 5
	}

	// Pane widths: Files=22%, Graph=55%, Refs=23%
	// Border overhead: 2 per pane (left+right) = 6 total
	totalW := m.width - 6 // subtract borders
	if totalW < 30 {
		totalW = 30
	}
	filesW := totalW * 22 / 100
	refsW := totalW * 23 / 100
	graphW := totalW - filesW - refsW
	if filesW < 15 {
		filesW = 15
	}
	if refsW < 15 {
		refsW = 15
	}
	if graphW < 20 {
		graphW = 20
	}

	// Border height overhead: 2 per pane
	innerH := contentH - 2

	m.filesPane.SetSize(filesW, innerH)
	m.graphPane.SetSize(graphW, innerH)
	m.refsPane.SetSize(refsW, innerH)
}

// View renders the entire TUI.
func (m *Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	// Help overlay
	if m.help.Active {
		return m.overlayCenter(m.help.Render())
	}

	// Build three panes
	m.updateFocus()
	contentH := m.height - 2
	if contentH < 5 {
		contentH = 5
	}

	filesContent := m.filesPane.Render()
	graphContent := m.graphPane.Render()
	refsContent := m.refsPane.Render()

	filesTitle := titleStyle.Render(" Files ")
	graphTitle := titleStyle.Render(" Dependency Graph ")
	refsTitle := titleStyle.Render(" References ")

	filesPane := m.renderPane(filesTitle, filesContent, m.filesPane.width, contentH, m.activePane == PaneFiles)
	graphPane := m.renderPane(graphTitle, graphContent, m.graphPane.width, contentH, m.activePane == PaneGraph)
	refsPane := m.renderPane(refsTitle, refsContent, m.refsPane.width, contentH, m.activePane == PaneRefs)

	mainRow := lipgloss.JoinHorizontal(lipgloss.Top, filesPane, graphPane, refsPane)

	// Status bar
	var status string
	if m.selectedFile != "" {
		status = statusBarStyle.Render(fmt.Sprintf(" %s  [lang: %s]  [history: %d]", m.selectedFile, m.lang, len(m.history)))
	} else {
		status = statusBarStyle.Render(fmt.Sprintf(" %s  [lang: %s]", m.repoPath, m.lang))
	}

	// Key hints bar
	hints := statusBarStyle.Render("[/] search  [hjkl] navigate  [Enter] select  [d] dependents  [u] uses  [Space] expand  [?] help  [q] quit")

	// Search overlay (rendered at bottom)
	var searchOverlay string
	if m.search.Active {
		searchOverlay = "\n" + m.search.Render(m.width)
	}

	return lipgloss.JoinVertical(lipgloss.Left,
		mainRow,
		status,
		hints,
		searchOverlay,
	)
}

func (m *Model) renderPane(title, content string, width, height int, focused bool) string {
	style := unfocusedBorder
	if focused {
		style = focusedBorder
	}

	// Pad content to fill the pane height
	lines := strings.Split(content, "\n")
	innerH := height - 2 // subtract border rows
	if innerH < 1 {
		innerH = 1
	}
	for len(lines) < innerH {
		lines = append(lines, "")
	}
	if len(lines) > innerH {
		lines = lines[:innerH]
	}

	// Pad/truncate lines to width
	innerW := width
	paddedLines := make([]string, len(lines))
	for i, l := range lines {
		plain := stripAnsi(l)
		runes := []rune(plain)
		if len(runes) < innerW {
			// We need to preserve ANSI, just add spaces
			paddedLines[i] = l + strings.Repeat(" ", innerW-len(runes))
		} else {
			paddedLines[i] = truncateLine(l, innerW)
		}
	}
	paddedContent := strings.Join(paddedLines, "\n")

	return style.
		Width(width).
		Height(height - 2).
		Render(title + "\n" + paddedContent)
}

func (m *Model) overlayCenter(content string) string {
	return lipgloss.Place(
		m.width, m.height,
		lipgloss.Center, lipgloss.Center,
		content,
	)
}
