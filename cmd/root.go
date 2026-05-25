package cmd

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/bkmashiro/logograph/internal/graph"
	"github.com/bkmashiro/logograph/internal/tui"
)

var rootCmd = &cobra.Command{
	Use:   "logograph [path]",
	Short: "A live, navigable dependency map for Go, Python, and TypeScript codebases",
	Long: `logograph opens an interactive terminal UI showing the dependency graph
of the codebase. Navigate with keyboard shortcuts, search files/modules,
follow dependencies, and see who imports what.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		repoPath := "."
		if len(args) > 0 {
			repoPath = args[0]
		}

		// Resolve absolute path
		absPath, err := os.Getwd()
		if err != nil {
			absPath = "."
		}
		if repoPath != "." {
			absPath = repoPath
		}

		// Check path exists
		if _, err := os.Stat(absPath); err != nil {
			return fmt.Errorf("path does not exist: %s", absPath)
		}

		// Build the dependency graph
		g, lang, err := graph.BuildGraph(absPath)
		if err != nil {
			return fmt.Errorf("failed to build dependency graph: %w", err)
		}

		// Launch the TUI
		m := tui.NewModel(absPath, g, lang)
		p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion())
		if _, err := p.Run(); err != nil {
			return fmt.Errorf("TUI error: %w", err)
		}

		return nil
	},
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
