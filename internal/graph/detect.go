package graph

import (
	"os"
	"path/filepath"
)

// DetectLanguage inspects the repo directory and returns the dominant language.
// Returns "go", "python", "ts", or "unknown".
func DetectLanguage(repoPath string) string {
	counts := map[string]int{
		"go":     0,
		"python": 0,
		"ts":     0,
	}

	_ = filepath.Walk(repoPath, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil || info.IsDir() {
			return nil
		}
		// Skip hidden dirs and common vendor dirs
		rel, _ := filepath.Rel(repoPath, path)
		if isIgnored(rel) {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		switch filepath.Ext(path) {
		case ".go":
			counts["go"]++
		case ".py":
			counts["python"]++
		case ".ts", ".tsx":
			counts["ts"]++
		case ".js", ".jsx":
			counts["ts"]++ // treat JS like TS for our purposes
		}
		return nil
	})

	best := "unknown"
	max := 0
	for lang, cnt := range counts {
		if cnt > max {
			max = cnt
			best = lang
		}
	}
	return best
}

// isIgnored returns true for paths that should be skipped.
func isIgnored(rel string) bool {
	skip := []string{
		"vendor", "node_modules", ".git", ".idea", "__pycache__",
		"dist", "build", ".next", "venv", ".venv",
	}
	for _, s := range skip {
		if rel == s || len(rel) > len(s) && rel[:len(s)+1] == s+"/" {
			return true
		}
	}
	return false
}
