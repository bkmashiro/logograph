package graph

import (
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// ─── helpers ────────────────────────────────────────────────────────────────

func sortedStrings(ss []string) []string {
	sort.Strings(ss)
	return ss
}

func containsString(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}

// ─── Graph struct tests ──────────────────────────────────────────────────────

func TestAddNode_Basic(t *testing.T) {
	g := NewGraph()
	n := g.AddNode("a.go", KindFile, "go")
	if n == nil {
		t.Fatal("AddNode returned nil")
	}
	if n.ID != "a.go" {
		t.Errorf("expected ID=a.go, got %s", n.ID)
	}
	if n.Kind != KindFile {
		t.Errorf("expected KindFile, got %v", n.Kind)
	}
	if n.Language != "go" {
		t.Errorf("expected Language=go, got %s", n.Language)
	}
}

func TestAddNode_Idempotent(t *testing.T) {
	g := NewGraph()
	n1 := g.AddNode("a.go", KindFile, "go")
	n2 := g.AddNode("a.go", KindExternal, "python") // different kind/lang — should be ignored
	if n1 != n2 {
		t.Error("AddNode should return same node on duplicate ID")
	}
	if len(g.Nodes) != 1 {
		t.Errorf("expected 1 node, got %d", len(g.Nodes))
	}
	// Original attributes preserved
	if g.Nodes["a.go"].Kind != KindFile {
		t.Error("first-added kind should be preserved")
	}
}

func TestAddEdge_CreatesNodes(t *testing.T) {
	g := NewGraph()
	g.AddEdge("a.go", "b.go", KindFile, KindFile, "go")

	if _, ok := g.Nodes["a.go"]; !ok {
		t.Error("AddEdge should create fromNode")
	}
	if _, ok := g.Nodes["b.go"]; !ok {
		t.Error("AddEdge should create toNode")
	}
}

func TestAddEdge_Idempotent(t *testing.T) {
	g := NewGraph()
	g.AddEdge("a.go", "b.go", KindFile, KindFile, "go")
	g.AddEdge("a.go", "b.go", KindFile, KindFile, "go")

	neighbors := g.Neighbors("a.go")
	if len(neighbors) != 1 {
		t.Errorf("expected 1 neighbor, got %d", len(neighbors))
	}
}

func TestNeighbors(t *testing.T) {
	g := NewGraph()
	g.AddEdge("a.go", "b.go", KindFile, KindFile, "go")
	g.AddEdge("a.go", "c.go", KindFile, KindFile, "go")
	g.AddEdge("d.go", "a.go", KindFile, KindFile, "go")

	neighbors := sortedStrings(g.Neighbors("a.go"))
	if len(neighbors) != 2 {
		t.Fatalf("expected 2 neighbors, got %d: %v", len(neighbors), neighbors)
	}
	if neighbors[0] != "b.go" || neighbors[1] != "c.go" {
		t.Errorf("unexpected neighbors: %v", neighbors)
	}
}

func TestNeighbors_NoOutgoing(t *testing.T) {
	g := NewGraph()
	g.AddNode("a.go", KindFile, "go")
	neighbors := g.Neighbors("a.go")
	if len(neighbors) != 0 {
		t.Errorf("expected 0 neighbors, got %d", len(neighbors))
	}
}

func TestNeighbors_UnknownNode(t *testing.T) {
	g := NewGraph()
	neighbors := g.Neighbors("nonexistent")
	if neighbors == nil {
		t.Error("Neighbors should return empty slice, not nil")
	}
	if len(neighbors) != 0 {
		t.Errorf("expected 0 neighbors for unknown node, got %d", len(neighbors))
	}
}

func TestDependents(t *testing.T) {
	g := NewGraph()
	g.AddEdge("a.go", "c.go", KindFile, KindFile, "go")
	g.AddEdge("b.go", "c.go", KindFile, KindFile, "go")

	dependents := sortedStrings(g.Dependents("c.go"))
	if len(dependents) != 2 {
		t.Fatalf("expected 2 dependents, got %d: %v", len(dependents), dependents)
	}
	if dependents[0] != "a.go" || dependents[1] != "b.go" {
		t.Errorf("unexpected dependents: %v", dependents)
	}
}

func TestDependents_NoIncoming(t *testing.T) {
	g := NewGraph()
	g.AddNode("a.go", KindFile, "go")
	deps := g.Dependents("a.go")
	if len(deps) != 0 {
		t.Errorf("expected 0 dependents, got %d", len(deps))
	}
}

func TestDependents_UnknownNode(t *testing.T) {
	g := NewGraph()
	deps := g.Dependents("nonexistent")
	if len(deps) != 0 {
		t.Errorf("expected 0 dependents for unknown node, got %d", len(deps))
	}
}

func TestAllFileNodes_FiltersByKind(t *testing.T) {
	g := NewGraph()
	g.AddNode("a.go", KindFile, "go")
	g.AddNode("b.go", KindFile, "go")
	g.AddNode("fmt", KindExternal, "go")

	fileNodes := g.AllFileNodes()
	if len(fileNodes) != 2 {
		t.Errorf("expected 2 file nodes, got %d", len(fileNodes))
	}
	for _, n := range fileNodes {
		if n.Kind != KindFile {
			t.Errorf("AllFileNodes returned a non-file node: %s", n.ID)
		}
	}
}

func TestAllFileNodes_Empty(t *testing.T) {
	g := NewGraph()
	nodes := g.AllFileNodes()
	if len(nodes) != 0 {
		t.Errorf("expected 0 file nodes on empty graph, got %d", len(nodes))
	}
}

func TestEdgeDirectionality(t *testing.T) {
	// a imports b, b does NOT import a
	g := NewGraph()
	g.AddEdge("a.go", "b.go", KindFile, KindFile, "go")

	if !containsString(g.Neighbors("a.go"), "b.go") {
		t.Error("a.go should have b.go as neighbor")
	}
	if containsString(g.Neighbors("b.go"), "a.go") {
		t.Error("b.go should NOT have a.go as neighbor")
	}
	if !containsString(g.Dependents("b.go"), "a.go") {
		t.Error("b.go should list a.go as dependent")
	}
	if containsString(g.Dependents("a.go"), "b.go") {
		t.Error("a.go should NOT have b.go as dependent")
	}
}

// ─── isIgnored tests ─────────────────────────────────────────────────────────

func TestIsIgnored(t *testing.T) {
	cases := []struct {
		rel     string
		ignored bool
	}{
		{"vendor", true},
		{"vendor/foo/bar.go", true},
		{"node_modules", true},
		{"node_modules/lodash/index.js", true},
		{".git", true},
		{".git/config", true},
		{"__pycache__", true},
		{"__pycache__/module.pyc", true},
		{"dist", true},
		{"build", true},
		{".next", true},
		{"venv", true},
		{".venv", true},
		{"main.go", false},
		{"internal/graph/graph.go", false},
		{"src/index.ts", false},
		{"vendor_tools/main.go", false}, // not exactly "vendor"
	}

	for _, tc := range cases {
		got := isIgnored(tc.rel)
		if got != tc.ignored {
			t.Errorf("isIgnored(%q) = %v, want %v", tc.rel, got, tc.ignored)
		}
	}
}

// ─── DetectLanguage tests ────────────────────────────────────────────────────

func TestDetectLanguage_Empty(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	lang := DetectLanguage(dir)
	if lang != "unknown" {
		t.Errorf("empty dir: expected unknown, got %s", lang)
	}
}

func TestDetectLanguage_Go(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "main.go", "package main")
	writeFile(t, dir, "util.go", "package main")
	writeFile(t, dir, "README.md", "# readme")

	lang := DetectLanguage(dir)
	if lang != "go" {
		t.Errorf("expected go, got %s", lang)
	}
}

func TestDetectLanguage_Python(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "main.py", "")
	writeFile(t, dir, "util.py", "")
	writeFile(t, dir, "other.py", "")

	lang := DetectLanguage(dir)
	if lang != "python" {
		t.Errorf("expected python, got %s", lang)
	}
}

func TestDetectLanguage_TypeScript(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "index.ts", "")
	writeFile(t, dir, "app.tsx", "")
	writeFile(t, dir, "util.ts", "")

	lang := DetectLanguage(dir)
	if lang != "ts" {
		t.Errorf("expected ts, got %s", lang)
	}
}

func TestDetectLanguage_SkipsVendor(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	// Put many .py files under vendor — should be ignored
	if err := os.MkdirAll(filepath.Join(dir, "vendor"), 0755); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		writeFile(t, filepath.Join(dir, "vendor"), "lib.py", "")
	}
	// One real Go file
	writeFile(t, dir, "main.go", "package main")

	lang := DetectLanguage(dir)
	if lang != "go" {
		t.Errorf("expected go (vendor skipped), got %s", lang)
	}
}

func TestDetectLanguage_SkipsNodeModules(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	if err := os.MkdirAll(filepath.Join(dir, "node_modules", "lodash"), 0755); err != nil {
		t.Fatal(err)
	}
	// Lots of .js in node_modules
	writeFile(t, filepath.Join(dir, "node_modules", "lodash"), "index.js", "")
	writeFile(t, filepath.Join(dir, "node_modules", "lodash"), "util.js", "")
	writeFile(t, filepath.Join(dir, "node_modules", "lodash"), "core.js", "")

	// Two real .go files
	writeFile(t, dir, "main.go", "package main")
	writeFile(t, dir, "server.go", "package main")

	lang := DetectLanguage(dir)
	if lang != "go" {
		t.Errorf("expected go (node_modules skipped), got %s", lang)
	}
}

// ─── BuildGoGraph tests ──────────────────────────────────────────────────────

func TestBuildGoGraph_BasicEdges(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-gotest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	// go.mod
	writeFile(t, dir, "go.mod", "module example.com/myapp\n\ngo 1.22\n")

	// pkg/util/util.go — no local imports, only stdlib
	if err := os.MkdirAll(filepath.Join(dir, "pkg", "util"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "pkg", "util"), "util.go",
		`package util

import "fmt"

func Hello() { fmt.Println("hello") }
`)

	// main.go — imports local pkg/util and stdlib
	writeFile(t, dir, "main.go",
		`package main

import (
	"fmt"
	"example.com/myapp/pkg/util"
)

func main() {
	fmt.Println("x")
	util.Hello()
}
`)

	g := NewGraph()
	if err := BuildGoGraph(dir, g); err != nil {
		t.Fatalf("BuildGoGraph error: %v", err)
	}

	// main.go should exist as a file node
	mainNode, ok := g.Nodes["main.go"]
	if !ok {
		t.Fatal("expected main.go node")
	}
	if mainNode.Kind != KindFile {
		t.Errorf("main.go should be KindFile")
	}

	// util.go should exist
	if _, ok := g.Nodes["pkg/util/util.go"]; !ok {
		t.Error("expected pkg/util/util.go node")
	}

	// main.go → fmt (external)
	mainNeighbors := g.Neighbors("main.go")
	if !containsString(mainNeighbors, "fmt") {
		t.Error("main.go should import fmt (external)")
	}
	fmtNode := g.Nodes["fmt"]
	if fmtNode == nil || fmtNode.Kind != KindExternal {
		t.Error("fmt should be KindExternal")
	}

	// main.go → pkg/util (local directory node)
	if !containsString(mainNeighbors, "pkg/util") {
		t.Errorf("main.go should import pkg/util (local); neighbors: %v", mainNeighbors)
	}
	utilNode := g.Nodes["pkg/util"]
	if utilNode == nil || utilNode.Kind != KindFile {
		t.Error("pkg/util should be KindFile (local import)")
	}
}

func TestBuildGoGraph_StdlibIsExternal(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-gotest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "go.mod", "module example.com/app\n\ngo 1.22\n")
	writeFile(t, dir, "main.go", `package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {}
`)

	g := NewGraph()
	if err := BuildGoGraph(dir, g); err != nil {
		t.Fatalf("BuildGoGraph error: %v", err)
	}

	for _, pkg := range []string{"fmt", "os", "strings"} {
		n, ok := g.Nodes[pkg]
		if !ok {
			t.Errorf("expected stdlib node %s", pkg)
			continue
		}
		if n.Kind != KindExternal {
			t.Errorf("stdlib %s should be KindExternal, got %v", pkg, n.Kind)
		}
	}
}

func TestBuildGoGraph_NoGoMod(t *testing.T) {
	// Without go.mod, all imports are treated as external
	dir, err := os.MkdirTemp("", "logograph-gotest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "main.go", `package main
import "fmt"
func main() {}
`)

	g := NewGraph()
	if err := BuildGoGraph(dir, g); err != nil {
		t.Fatalf("BuildGoGraph error: %v", err)
	}

	fmtNode, ok := g.Nodes["fmt"]
	if !ok {
		t.Fatal("expected fmt node")
	}
	if fmtNode.Kind != KindExternal {
		t.Errorf("without go.mod, fmt should be KindExternal")
	}
}

func TestBuildGoGraph_SkipsVendor(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-gotest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "go.mod", "module example.com/app\n\ngo 1.22\n")
	writeFile(t, dir, "main.go", "package main\nfunc main() {}\n")

	if err := os.MkdirAll(filepath.Join(dir, "vendor", "somepkg"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "vendor", "somepkg"), "lib.go", "package somepkg\n")

	g := NewGraph()
	if err := BuildGoGraph(dir, g); err != nil {
		t.Fatalf("BuildGoGraph error: %v", err)
	}

	if _, ok := g.Nodes["vendor/somepkg/lib.go"]; ok {
		t.Error("vendor files should be skipped")
	}
}

func TestBuildGoGraph_MultipleFiles(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-gotest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "go.mod", "module example.com/multi\n\ngo 1.22\n")

	// Three files in a chain: a imports b, b imports c
	if err := os.MkdirAll(filepath.Join(dir, "a"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "b"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "c"), 0755); err != nil {
		t.Fatal(err)
	}

	writeFile(t, filepath.Join(dir, "c"), "c.go", "package c\n")
	writeFile(t, filepath.Join(dir, "b"), "b.go",
		"package b\nimport _ \"example.com/multi/c\"\n")
	writeFile(t, filepath.Join(dir, "a"), "a.go",
		"package a\nimport _ \"example.com/multi/b\"\n")

	g := NewGraph()
	if err := BuildGoGraph(dir, g); err != nil {
		t.Fatalf("BuildGoGraph error: %v", err)
	}

	// a/a.go should import b (local)
	aNeighbors := g.Neighbors("a/a.go")
	if !containsString(aNeighbors, "b") {
		t.Errorf("a/a.go should import b; neighbors: %v", aNeighbors)
	}

	// b/b.go should import c (local)
	bNeighbors := g.Neighbors("b/b.go")
	if !containsString(bNeighbors, "c") {
		t.Errorf("b/b.go should import c; neighbors: %v", bNeighbors)
	}

	// b/b.go should be a dependent of a/a.go's import target
	dependents := g.Dependents("b")
	if !containsString(dependents, "a/a.go") {
		t.Errorf("b should be depended on by a/a.go; dependents: %v", dependents)
	}
}

// ─── BuildPythonGraph tests ──────────────────────────────────────────────────

func TestBuildPythonGraph_LocalImport(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-pytest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "util.py", "def hello(): pass\n")
	writeFile(t, dir, "main.py", "import util\nprint(util.hello())\n")

	g := NewGraph()
	if err := BuildPythonGraph(dir, g); err != nil {
		t.Fatalf("BuildPythonGraph error: %v", err)
	}

	mainNeighbors := g.Neighbors("main.py")
	if !containsString(mainNeighbors, "util.py") {
		t.Errorf("main.py should import util.py (local); neighbors: %v", mainNeighbors)
	}

	utilNode := g.Nodes["util.py"]
	if utilNode == nil || utilNode.Kind != KindFile {
		t.Error("util.py should be KindFile")
	}
}

func TestBuildPythonGraph_StdlibIsExternal(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-pytest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "main.py", "import os\nimport sys\n")

	g := NewGraph()
	if err := BuildPythonGraph(dir, g); err != nil {
		t.Fatalf("BuildPythonGraph error: %v", err)
	}

	for _, pkg := range []string{"os", "sys"} {
		n, ok := g.Nodes[pkg]
		if !ok {
			t.Errorf("expected node for %s", pkg)
			continue
		}
		if n.Kind != KindExternal {
			t.Errorf("stdlib %s should be KindExternal", pkg)
		}
	}
}

func TestBuildPythonGraph_FromImport(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-pytest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "helpers.py", "def add(a, b): return a + b\n")
	writeFile(t, dir, "main.py", "from helpers import add\n")

	g := NewGraph()
	if err := BuildPythonGraph(dir, g); err != nil {
		t.Fatalf("BuildPythonGraph error: %v", err)
	}

	mainNeighbors := g.Neighbors("main.py")
	if !containsString(mainNeighbors, "helpers.py") {
		t.Errorf("main.py should import helpers.py via from-import; neighbors: %v", mainNeighbors)
	}
}

func TestBuildPythonGraph_RelativeImport(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-pytest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "main.py", "from . import sibling\n")

	g := NewGraph()
	if err := BuildPythonGraph(dir, g); err != nil {
		t.Fatalf("BuildPythonGraph error: %v", err)
	}

	// Relative import "." results in KindFile node
	mainNeighbors := g.Neighbors("main.py")
	if len(mainNeighbors) == 0 {
		t.Error("relative import should produce at least one neighbor")
	}
	// The import ID should be "." which is treated as local
	for _, nb := range mainNeighbors {
		n := g.Nodes[nb]
		if n != nil && n.Kind != KindFile {
			t.Errorf("relative import %s should be KindFile, got %v", nb, n.Kind)
		}
	}
}

func TestBuildPythonGraph_SkipsComments(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-pytest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "main.py", "# import os\n# from sys import argv\n")

	g := NewGraph()
	if err := BuildPythonGraph(dir, g); err != nil {
		t.Fatalf("BuildPythonGraph error: %v", err)
	}

	neighbors := g.Neighbors("main.py")
	if len(neighbors) != 0 {
		t.Errorf("commented imports should be ignored; got neighbors: %v", neighbors)
	}
}

func TestBuildPythonGraph_SkipsPycache(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-pytest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "main.py", "import os\n")
	if err := os.MkdirAll(filepath.Join(dir, "__pycache__"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "__pycache__"), "cached.py", "import secret\n")

	g := NewGraph()
	if err := BuildPythonGraph(dir, g); err != nil {
		t.Fatalf("BuildPythonGraph error: %v", err)
	}

	if _, ok := g.Nodes["__pycache__/cached.py"]; ok {
		t.Error("__pycache__ files should be skipped")
	}
}

// ─── BuildTSGraph tests ──────────────────────────────────────────────────────

func TestBuildTSGraph_ExternalImport(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-tstest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "index.ts", `import React from 'react';
import { something } from 'some-package';
`)

	g := NewGraph()
	if err := BuildTSGraph(dir, g); err != nil {
		t.Fatalf("BuildTSGraph error: %v", err)
	}

	neighbors := g.Neighbors("index.ts")
	if !containsString(neighbors, "react") {
		t.Errorf("index.ts should import react (external); neighbors: %v", neighbors)
	}
	reactNode := g.Nodes["react"]
	if reactNode == nil || reactNode.Kind != KindExternal {
		t.Error("react should be KindExternal")
	}
}

func TestBuildTSGraph_RelativeImport(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-tstest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "util.ts", "export function hello() {}\n")
	writeFile(t, dir, "index.ts", `import { hello } from './util';
`)

	g := NewGraph()
	if err := BuildTSGraph(dir, g); err != nil {
		t.Fatalf("BuildTSGraph error: %v", err)
	}

	neighbors := g.Neighbors("index.ts")
	if !containsString(neighbors, "util.ts") {
		t.Errorf("index.ts should import util.ts (local); neighbors: %v", neighbors)
	}
	utilNode := g.Nodes["util.ts"]
	if utilNode == nil || utilNode.Kind != KindFile {
		t.Error("util.ts should be KindFile")
	}
}

func TestBuildTSGraph_RequireImport(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-tstest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "app.js", `const fs = require('fs');
const path = require('path');
`)

	g := NewGraph()
	if err := BuildTSGraph(dir, g); err != nil {
		t.Fatalf("BuildTSGraph error: %v", err)
	}

	neighbors := g.Neighbors("app.js")
	if !containsString(neighbors, "fs") {
		t.Errorf("app.js should import fs; neighbors: %v", neighbors)
	}
	if !containsString(neighbors, "path") {
		t.Errorf("app.js should import path; neighbors: %v", neighbors)
	}
}

func TestBuildTSGraph_SkipsComments(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-tstest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "index.ts", `// import React from 'react';
// import { foo } from './bar';
`)

	g := NewGraph()
	if err := BuildTSGraph(dir, g); err != nil {
		t.Fatalf("BuildTSGraph error: %v", err)
	}

	neighbors := g.Neighbors("index.ts")
	if len(neighbors) != 0 {
		t.Errorf("commented imports should be ignored; got: %v", neighbors)
	}
}

func TestBuildTSGraph_SkipsNodeModules(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-tstest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "index.ts", `import { foo } from 'some-lib';`)

	if err := os.MkdirAll(filepath.Join(dir, "node_modules", "some-lib"), 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(dir, "node_modules", "some-lib"), "index.ts",
		`export function foo() {}`)

	g := NewGraph()
	if err := BuildTSGraph(dir, g); err != nil {
		t.Fatalf("BuildTSGraph error: %v", err)
	}

	if _, ok := g.Nodes["node_modules/some-lib/index.ts"]; ok {
		t.Error("node_modules files should be skipped")
	}
}

func TestBuildTSGraph_AliasImport(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-tstest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "index.ts", `import { foo } from '@/utils';
import { bar } from '~/lib';
`)

	g := NewGraph()
	if err := BuildTSGraph(dir, g); err != nil {
		t.Fatalf("BuildTSGraph error: %v", err)
	}

	neighbors := g.Neighbors("index.ts")
	// @/ and ~/ imports should be treated as KindFile
	for _, nb := range neighbors {
		n := g.Nodes[nb]
		if n != nil && n.Kind != KindFile {
			t.Errorf("alias import %s should be KindFile, got %v", nb, n.Kind)
		}
	}
}

// ─── BuildGraph (top-level) tests ────────────────────────────────────────────

func TestBuildGraph_DetectsGo(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-buildtest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "go.mod", "module example.com/x\n\ngo 1.22\n")
	writeFile(t, dir, "main.go", "package main\nfunc main() {}\n")

	g, lang, err := BuildGraph(dir)
	if err != nil {
		t.Fatalf("BuildGraph error: %v", err)
	}
	if lang != "go" {
		t.Errorf("expected lang=go, got %s", lang)
	}
	if _, ok := g.Nodes["main.go"]; !ok {
		t.Error("expected main.go node in graph")
	}
}

func TestBuildGraph_DetectsPython(t *testing.T) {
	dir, err := os.MkdirTemp("", "logograph-buildtest-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)

	writeFile(t, dir, "main.py", "import os\n")
	writeFile(t, dir, "util.py", "")
	writeFile(t, dir, "lib.py", "")

	g, lang, err := BuildGraph(dir)
	if err != nil {
		t.Fatalf("BuildGraph error: %v", err)
	}
	if lang != "python" {
		t.Errorf("expected lang=python, got %s", lang)
	}
	if _, ok := g.Nodes["main.py"]; !ok {
		t.Error("expected main.py node in graph")
	}
}

// ─── helpers ─────────────────────────────────────────────────────────────────

func writeFile(t *testing.T, dir, name, content string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("writeFile %s: %v", path, err)
	}
}
