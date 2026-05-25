package tui

import "strings"

// HelpOverlay renders the help screen.
type HelpOverlay struct {
	Active bool
}

// NewHelpOverlay creates a new help overlay.
func NewHelpOverlay() *HelpOverlay {
	return &HelpOverlay{}
}

// Toggle toggles the help overlay.
func (h *HelpOverlay) Toggle() {
	h.Active = !h.Active
}

// Render renders the help overlay content.
func (h *HelpOverlay) Render() string {
	var sb strings.Builder

	sb.WriteString(titleStyle.Render("logograph — keyboard shortcuts") + "\n\n")

	rows := [][]string{
		{"Navigation", ""},
		{"h / ←", "switch to previous pane"},
		{"l / →", "switch to next pane"},
		{"j / ↓", "move down"},
		{"k / ↑", "move up"},
		{"g", "jump to top"},
		{"G", "jump to bottom"},
		{"Tab", "cycle through panes"},
		{"", ""},
		{"Actions", ""},
		{"Enter", "select file / follow dependency"},
		{"Space", "expand / collapse directory"},
		{"Backspace / Esc", "go back in history"},
		{"", ""},
		{"References Pane", ""},
		{"d", "show IMPORTED BY (dependents)"},
		{"u", "show IMPORTS (uses)"},
		{"", ""},
		{"Search", ""},
		{"/", "open search bar"},
		{"Esc", "close search bar"},
		{"Enter", "select top result"},
		{"", ""},
		{"Other", ""},
		{"?", "toggle this help"},
		{"q / Ctrl+C", "quit"},
	}

	for _, row := range rows {
		if row[0] == "" {
			sb.WriteString("\n")
			continue
		}
		if row[1] == "" {
			// Section header
			sb.WriteString(sectionHeaderStyle.Render(row[0]) + "\n")
			continue
		}
		key := highlightStyle.Render(row[0])
		desc := statusBarStyle.Render(row[1])
		sb.WriteString("  " + key + "  " + desc + "\n")
	}

	sb.WriteString("\n" + statusBarStyle.Render("Press ? or Esc to close"))

	return helpStyle.Render(sb.String())
}
