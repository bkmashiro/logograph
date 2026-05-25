package filetree

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Node represents a file or directory in the file tree.
type Node struct {
	Name     string
	Path     string // relative path from root
	IsDir    bool
	Children []*Node
	Expanded bool
	Depth    int
}

// Tree holds the root nodes and provides flat list for rendering.
type Tree struct {
	Root     []*Node
	RootPath string
}

// Build constructs the tree from repoPath, respecting .gitignore patterns (basic).
func Build(repoPath string) (*Tree, error) {
	t := &Tree{RootPath: repoPath}
	entries, err := os.ReadDir(repoPath)
	if err != nil {
		return nil, err
	}

	// Load .gitignore patterns
	ignorePatterns := loadGitignore(repoPath)

	t.Root = buildNodes(repoPath, repoPath, entries, 0, ignorePatterns)
	return t, nil
}

func buildNodes(repoPath, dirPath string, entries []os.DirEntry, depth int, ignorePatterns []string) []*Node {
	// Sort: dirs first, then files, alphabetically
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return entries[i].Name() < entries[j].Name()
	})

	var nodes []*Node
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") {
			continue // skip hidden
		}

		fullPath := filepath.Join(dirPath, name)
		relPath, _ := filepath.Rel(repoPath, fullPath)
		relPath = filepath.ToSlash(relPath)

		if isIgnoredPath(relPath, ignorePatterns) {
			continue
		}

		n := &Node{
			Name:  name,
			Path:  relPath,
			IsDir: entry.IsDir(),
			Depth: depth,
		}

		if entry.IsDir() {
			subEntries, err := os.ReadDir(fullPath)
			if err == nil {
				n.Children = buildNodes(repoPath, fullPath, subEntries, depth+1, ignorePatterns)
			}
			n.Expanded = depth == 0 // top-level dirs start expanded
		}

		nodes = append(nodes, n)
	}
	return nodes
}

// FlatList returns a flat, ordered list of visible nodes (respecting expansion).
func (t *Tree) FlatList() []*Node {
	var list []*Node
	flattenNodes(t.Root, &list)
	return list
}

func flattenNodes(nodes []*Node, list *[]*Node) {
	for _, n := range nodes {
		*list = append(*list, n)
		if n.IsDir && n.Expanded {
			flattenNodes(n.Children, list)
		}
	}
}

// FindNode finds a node by relative path.
func (t *Tree) FindNode(relPath string) *Node {
	return findInNodes(t.Root, relPath)
}

func findInNodes(nodes []*Node, relPath string) *Node {
	for _, n := range nodes {
		if n.Path == relPath {
			return n
		}
		if n.IsDir {
			if found := findInNodes(n.Children, relPath); found != nil {
				return found
			}
		}
	}
	return nil
}

// AllFiles returns all file (non-directory) paths.
func (t *Tree) AllFiles() []string {
	var files []string
	collectFiles(t.Root, &files)
	return files
}

func collectFiles(nodes []*Node, files *[]string) {
	for _, n := range nodes {
		if !n.IsDir {
			*files = append(*files, n.Path)
		} else {
			collectFiles(n.Children, files)
		}
	}
}

func loadGitignore(repoPath string) []string {
	data, err := os.ReadFile(filepath.Join(repoPath, ".gitignore"))
	if err != nil {
		return nil
	}
	var patterns []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, line)
	}
	return patterns
}

func isIgnoredPath(relPath string, patterns []string) bool {
	// Always skip these
	alwaysSkip := []string{"vendor", "node_modules", "__pycache__", "dist", "build", ".next", "venv", ".venv"}
	for _, s := range alwaysSkip {
		if relPath == s || strings.HasPrefix(relPath, s+"/") {
			return true
		}
	}

	for _, pattern := range patterns {
		// Simple matching: if pattern matches start or end of path
		pattern = strings.TrimPrefix(pattern, "/")
		if strings.HasSuffix(pattern, "/") {
			pattern = strings.TrimSuffix(pattern, "/")
			if relPath == pattern || strings.HasPrefix(relPath, pattern+"/") {
				return true
			}
		} else {
			// Match against path segments
			parts := strings.Split(relPath, "/")
			for _, part := range parts {
				if matchGlob(pattern, part) {
					return true
				}
			}
			if matchGlob(pattern, relPath) {
				return true
			}
		}
	}
	return false
}

func matchGlob(pattern, name string) bool {
	if pattern == name {
		return true
	}
	if strings.Contains(pattern, "*") {
		// Simple wildcard: *.ext
		if strings.HasPrefix(pattern, "*.") {
			ext := pattern[1:]
			return strings.HasSuffix(name, ext)
		}
	}
	return false
}
