package graph

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// BuildGoGraph walks repoPath, parses all .go files, and populates the graph.
func BuildGoGraph(repoPath string, g *Graph) error {
	// Detect module path from go.mod
	modulePath := detectGoModule(repoPath)

	return filepath.Walk(repoPath, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}

		rel, _ := filepath.Rel(repoPath, path)
		if isIgnored(rel) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		if filepath.Ext(path) != ".go" {
			return nil
		}

		relPath := filepath.ToSlash(rel)
		fileNodeID := relPath

		// Add file node
		g.AddNode(fileNodeID, KindFile, "go")

		// Parse imports
		fset := token.NewFileSet()
		f, parseErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if parseErr != nil {
			// Skip files that fail to parse (e.g. cgo files)
			return nil
		}

		for _, imp := range f.Imports {
			importPath := strings.Trim(imp.Path.Value, `"`)

			// Determine if it's a local (file) node or external
			kind := KindExternal
			impNodeID := importPath
			if modulePath != "" && strings.HasPrefix(importPath, modulePath) {
				// Resolve to a relative path within repo
				subPath := strings.TrimPrefix(importPath, modulePath)
				subPath = strings.TrimPrefix(subPath, "/")
				// Find matching .go files in that subdirectory
				resolvedDir := filepath.Join(repoPath, subPath)
				if _, statErr := os.Stat(resolvedDir); statErr == nil {
					kind = KindFile
					impNodeID = subPath
				}
			}

			g.AddEdge(fileNodeID, impNodeID, KindFile, kind, "go")
		}

		return nil
	})
}

// detectGoModule reads go.mod and returns the module path.
func detectGoModule(repoPath string) string {
	modFile := filepath.Join(repoPath, "go.mod")
	data, err := os.ReadFile(modFile)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	return ""
}
