package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
)

// SearchOverlay manages the fuzzy search overlay.
type SearchOverlay struct {
	input   textinput.Model
	Active  bool
	Results []string
	cursor  int
}

// NewSearchOverlay creates a new search overlay.
func NewSearchOverlay() *SearchOverlay {
	ti := textinput.New()
	ti.Placeholder = "Search files..."
	ti.CharLimit = 100
	ti.Width = 40
	return &SearchOverlay{input: ti}
}

// Open activates the search overlay.
func (s *SearchOverlay) Open() {
	s.Active = true
	s.input.Focus()
	s.input.SetValue("")
	s.Results = nil
	s.cursor = 0
}

// Close deactivates the search overlay.
func (s *SearchOverlay) Close() {
	s.Active = false
	s.input.Blur()
}

// Query returns the current search query.
func (s *SearchOverlay) Query() string {
	return s.input.Value()
}

// UpdateResults sets the search results.
func (s *SearchOverlay) UpdateResults(results []string) {
	s.Results = results
	if s.cursor >= len(results) {
		s.cursor = 0
	}
}

// MoveUp moves cursor up in results.
func (s *SearchOverlay) MoveUp() {
	if s.cursor > 0 {
		s.cursor--
	}
}

// MoveDown moves cursor down in results.
func (s *SearchOverlay) MoveDown() {
	if s.cursor < len(s.Results)-1 {
		s.cursor++
	}
}

// Selected returns the currently highlighted result.
func (s *SearchOverlay) Selected() string {
	if s.cursor < 0 || s.cursor >= len(s.Results) {
		return ""
	}
	return s.Results[s.cursor]
}

// Render renders the search overlay.
func (s *SearchOverlay) Render(width int) string {
	var sb strings.Builder

	sb.WriteString(titleStyle.Render("Search") + "\n")
	sb.WriteString(s.input.View() + "\n")

	maxResults := 8
	for i, r := range s.Results {
		if i >= maxResults {
			sb.WriteString(statusBarStyle.Render(fmt.Sprintf("  ... %d more", len(s.Results)-maxResults)) + "\n")
			break
		}
		line := "  " + r
		if i == s.cursor {
			line = selectedItem.Render("▶ " + r)
		}
		sb.WriteString(line + "\n")
	}

	if len(s.Results) == 0 && s.Query() != "" {
		sb.WriteString(statusBarStyle.Render("  (no results)") + "\n")
	}

	return searchStyle.Render(sb.String())
}
