package graph

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	tsFromImport    = regexp.MustCompile(`from\s+['"]([^'"]+)['"]`)
	tsRequireImport = regexp.MustCompile(`require\(\s*['"]([^'"]+)['"]\s*\)`)
	tsImportDecl    = regexp.MustCompile(`import\s+['"]([^'"]+)['"]`)
)

var tsExts = map[string]bool{
	".ts": true, ".tsx": true, ".js": true, ".jsx": true, ".mjs": true,
}

// BuildTSGraph walks repoPath, parses all TS/JS files, and populates the graph.
func BuildTSGraph(repoPath string, g *Graph) error {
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

		if !tsExts[filepath.Ext(path)] {
			return nil
		}

		relPath := filepath.ToSlash(rel)
		fileNodeID := relPath
		g.AddNode(fileNodeID, KindFile, "ts")

		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		defer f.Close()

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := scanner.Text()
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "//") {
				continue
			}

			var importPath string
			if m := tsFromImport.FindStringSubmatch(line); m != nil {
				importPath = m[1]
			} else if m := tsRequireImport.FindStringSubmatch(line); m != nil {
				importPath = m[1]
			} else if m := tsImportDecl.FindStringSubmatch(line); m != nil {
				importPath = m[1]
			}

			if importPath == "" {
				continue
			}

			kind := KindExternal
			impNodeID := importPath

			if strings.HasPrefix(importPath, ".") {
				// Relative import - resolve
				dir := filepath.Dir(path)
				candidate := filepath.Join(dir, importPath)
				// Try with common extensions
				resolved := ""
				for _, ext := range []string{"", ".ts", ".tsx", ".js", ".jsx", "/index.ts", "/index.js"} {
					if _, statErr := os.Stat(candidate + ext); statErr == nil {
						resolved = candidate + ext
						break
					}
				}
				if resolved != "" {
					relResolved, _ := filepath.Rel(repoPath, resolved)
					kind = KindFile
					impNodeID = filepath.ToSlash(relResolved)
				} else {
					kind = KindFile
					impNodeID = importPath
				}
			} else if strings.HasPrefix(importPath, "@/") || strings.HasPrefix(importPath, "~/") {
				// Alias import - treat as local
				kind = KindFile
			}

			g.AddEdge(fileNodeID, impNodeID, KindFile, kind, "ts")
		}
		return nil
	})
}
