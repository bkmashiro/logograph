# logograph

A live, navigable dependency map for Go, Python, and TypeScript codebases — rendered as an interactive TUI.

```
┌─ Files ────────────┬─── Dependency Graph ──────────────────┬─ References ────┐
│ > cmd/             │                                        │ IMPORTS         │
│   └ main.go        │   ┌──────────┐      ┌──────────────┐  │ • fmt           │
│   internal/        │   │ main.go  │─────▶│ internal/api │  │ • net/http      │
│   └ api/           │   └──────────┘      └──────┬───────┘  │ • internal/db   │
│     └ handler.go ◀ │                            │           │                 │
│   └ db/            │                     ┌──────▼───────┐  │ IMPORTED BY     │
│     └ query.go     │                     │ internal/db  │  │ • cmd/main.go   │
│                    │                     └──────────────┘  │                 │
└────────────────────┴────────────────────────────────────── ┴─────────────────┘
[/] search  [hjkl] navigate  [Enter] focus  [d] dependents  [u] uses  [?] help
```

## Features

- **Three-pane layout**: file tree, dependency graph, references panel
- **Go**: parses imports using `go/ast` — accurate and stdlib-aware
- **Python**: regex-based `import` / `from ... import` parsing
- **TypeScript/JavaScript**: `import ... from`, `require()`, side-effect imports
- **Keyboard-driven navigation**: vim-style `hjkl`, history stack with back navigation
- **Fuzzy search**: `/` opens a live-filtered file search
- **Dependency direction toggle**: `d` shows who imports the current file; `u` shows what it imports
- **2-level subgraph**: the graph pane renders direct dependencies and their immediate deps
- **Auto language detection**: picks Go/Python/TS based on dominant file extension

## Installation

```bash
go install github.com/bkmashiro/logograph@latest
```

Or build from source:

```bash
git clone https://github.com/bkmashiro/logograph
cd logograph
go build -o logograph .
```

Requires Go 1.22+.

## Usage

```bash
# Analyse current directory
logograph .

# Analyse a specific repo
logograph /path/to/repo
logograph ~/projects/myapp
```

## Keyboard Shortcuts

| Key | Action |
|-----|--------|
| `h` / `←` | Move to previous pane |
| `l` / `→` | Move to next pane |
| `j` / `↓` | Move cursor down |
| `k` / `↑` | Move cursor up |
| `Tab` | Cycle through panes |
| `Enter` | Select file / follow dependency |
| `Space` | Expand / collapse directory |
| `Backspace` / `Esc` | Go back in navigation history |
| `/` | Open fuzzy search bar |
| `d` | Show "IMPORTED BY" (dependents) |
| `u` | Show "IMPORTS" (uses) |
| `g` | Jump to top of current pane |
| `G` | Jump to bottom of current pane |
| `?` | Toggle help overlay |
| `q` / `Ctrl+C` | Quit |

## Project Structure

```
logograph/
  main.go                  — entry point
  cmd/
    root.go                — cobra CLI setup, graph build, TUI launch
  internal/
    graph/
      graph.go             — Node, Edge, Graph; AddNode/AddEdge/Neighbors/Dependents
      build_go.go          — Go import parsing via go/ast
      build_python.go      — Python import parsing via regex
      build_ts.go          — TypeScript/JS import parsing via regex
      detect.go            — language detection from file extension counts
    tui/
      model.go             — bubbletea Model, Init/Update/View, history, pane switching
      files_pane.go        — file tree pane with expand/collapse and cursor
      graph_pane.go        — ASCII subgraph renderer (layered boxes + arrows)
      refs_pane.go         — references pane (imports / imported-by)
      search.go            — fuzzy search overlay
      help.go              — help overlay
      styles.go            — lipgloss styles
      keys.go              — key binding constants
    filetree/
      tree.go              — directory tree builder, .gitignore-aware
```

## Language Support

| Language | Detection | Import Parsing |
|----------|-----------|----------------|
| Go | `.go` files | `go/ast` (accurate, handles build tags) |
| Python | `.py` files | regex: `import X`, `from X import Y` |
| TypeScript/JS | `.ts`, `.tsx`, `.js`, `.jsx`, `.mjs` | regex: `from '...'`, `require('...')` |

Mixed-language repos are supported — logograph picks the dominant language by file count.

## Dependencies

- [bubbletea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [lipgloss](https://github.com/charmbracelet/lipgloss) — terminal styling
- [bubbles](https://github.com/charmbracelet/bubbles) — text input widget
- [cobra](https://github.com/spf13/cobra) — CLI argument parsing
