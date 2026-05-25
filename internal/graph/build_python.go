package graph

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	pyFromImport   = regexp.MustCompile(`^from\s+(\S+)\s+import`)
	pyDirectImport = regexp.MustCompile(`^import\s+(\S+)`)
)

// BuildPythonGraph walks repoPath, parses all .py files, and populates the graph.
func BuildPythonGraph(repoPath string, g *Graph) error {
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

		if filepath.Ext(path) != ".py" {
			return nil
		}

		relPath := filepath.ToSlash(rel)
		fileNodeID := relPath
		g.AddNode(fileNodeID, KindFile, "python")

		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if strings.HasPrefix(line, "#") {
				continue
			}

			var importPath string
			if m := pyFromImport.FindStringSubmatch(line); m != nil {
				importPath = m[1]
			} else if m := pyDirectImport.FindStringSubmatch(line); m != nil {
				importPath = strings.SplitN(m[1], ",", 2)[0]
				importPath = strings.TrimSpace(importPath)
			}

			if importPath == "" {
				continue
			}

			// Try to resolve as local module (relative import starts with .)
			kind := KindExternal
			impNodeID := importPath

			if strings.HasPrefix(importPath, ".") {
				// Relative import - try to find locally
				kind = KindFile
			} else {
				// Check if it matches a local .py file
				localPath := strings.ReplaceAll(importPath, ".", "/") + ".py"
				if _, statErr := os.Stat(filepath.Join(repoPath, localPath)); statErr == nil {
					kind = KindFile
					impNodeID = localPath
				} else {
					// Try as package directory
					localDir := strings.ReplaceAll(importPath, ".", "/")
					if _, statErr := os.Stat(filepath.Join(repoPath, localDir)); statErr == nil {
						kind = KindFile
						impNodeID = localDir
					}
				}
			}

			g.AddEdge(fileNodeID, impNodeID, KindFile, kind, "python")
		}
		return nil
	})
}
