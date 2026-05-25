package graph

import "sync"

// NodeKind distinguishes file nodes from external package nodes.
type NodeKind int

const (
	KindFile     NodeKind = iota // a file in the repo
	KindExternal                 // external import / stdlib
)

// Node represents a file or module in the dependency graph.
type Node struct {
	ID   string   // unique identifier (usually relative path or import path)
	Kind NodeKind
	// Metadata
	Language string // "go", "python", "ts"
}

// Edge represents a directed dependency: From imports To.
type Edge struct {
	From string
	To   string
}

// Graph is a directed dependency graph.
type Graph struct {
	mu    sync.RWMutex
	Nodes map[string]*Node
	// adjacency: from -> set of to
	edges map[string]map[string]struct{}
	// reverse adjacency: to -> set of from
	redges map[string]map[string]struct{}
}

// NewGraph creates an empty Graph.
func NewGraph() *Graph {
	return &Graph{
		Nodes:  make(map[string]*Node),
		edges:  make(map[string]map[string]struct{}),
		redges: make(map[string]map[string]struct{}),
	}
}

// AddNode adds a node if it doesn't exist yet.
func (g *Graph) AddNode(id string, kind NodeKind, lang string) *Node {
	g.mu.Lock()
	defer g.mu.Unlock()
	if n, ok := g.Nodes[id]; ok {
		return n
	}
	n := &Node{ID: id, Kind: kind, Language: lang}
	g.Nodes[id] = n
	return n
}

// AddEdge adds a directed edge from -> to (creating nodes as needed).
func (g *Graph) AddEdge(fromID, toID string, fromKind, toKind NodeKind, lang string) {
	g.mu.Lock()
	defer g.mu.Unlock()

	if _, ok := g.Nodes[fromID]; !ok {
		g.Nodes[fromID] = &Node{ID: fromID, Kind: fromKind, Language: lang}
	}
	if _, ok := g.Nodes[toID]; !ok {
		g.Nodes[toID] = &Node{ID: toID, Kind: toKind, Language: lang}
	}

	if g.edges[fromID] == nil {
		g.edges[fromID] = make(map[string]struct{})
	}
	g.edges[fromID][toID] = struct{}{}

	if g.redges[toID] == nil {
		g.redges[toID] = make(map[string]struct{})
	}
	g.redges[toID][fromID] = struct{}{}
}

// Neighbors returns nodes that id imports (outgoing edges).
func (g *Graph) Neighbors(id string) []string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	out := make([]string, 0, len(g.edges[id]))
	for k := range g.edges[id] {
		out = append(out, k)
	}
	return out
}

// Dependents returns nodes that import id (incoming edges).
func (g *Graph) Dependents(id string) []string {
	g.mu.RLock()
	defer g.mu.RUnlock()
	out := make([]string, 0, len(g.redges[id]))
	for k := range g.redges[id] {
		out = append(out, k)
	}
	return out
}

// AllFileNodes returns all nodes with KindFile, sorted.
func (g *Graph) AllFileNodes() []*Node {
	g.mu.RLock()
	defer g.mu.RUnlock()
	out := make([]*Node, 0)
	for _, n := range g.Nodes {
		if n.Kind == KindFile {
			out = append(out, n)
		}
	}
	return out
}

// BuildGraph detects the language, parses imports, and returns the graph.
func BuildGraph(repoPath string) (*Graph, string, error) {
	lang := DetectLanguage(repoPath)
	g := NewGraph()

	var err error
	switch lang {
	case "go":
		err = BuildGoGraph(repoPath, g)
	case "python":
		err = BuildPythonGraph(repoPath, g)
	case "ts":
		err = BuildTSGraph(repoPath, g)
	default:
		// Try Go as fallback
		err = BuildGoGraph(repoPath, g)
	}

	if err != nil {
		return g, lang, err
	}
	return g, lang, nil
}
