package main

import (
	"path/filepath"
	"sort"
	"strings"
)

// Kind is what a node of the solution tree is.
type Kind uint8

const (
	KindSolution Kind = iota
	KindFolder
	KindProject
	KindFile
)

// Node is one entry of the solution tree.
type Node struct {
	ID        int
	Key       string
	Kind      Kind
	Name      string
	Path      string // relative to the solution directory, '/' separated
	TypeLabel string // "C#", "C++", "F#", ...
	Children  []*Node
	Parent    *Node
	Expanded  bool
}

// Branch reports whether the node has children.
func (n *Node) Branch() bool { return len(n.Children) > 0 }

// Tree is a parsed solution.
type Tree struct {
	Root       *Node
	SourcePath string
	Dir        string
	Format     string // "sln" or "slnx"
	Projects   int
	Folders    int
	Files      int

	byKey  map[string]*Node
	nextID int
}

func newTree(sourcePath string) *Tree {
	t := &Tree{
		SourcePath: sourcePath,
		Dir:        filepath.Dir(sourcePath),
		Format:     strings.TrimPrefix(strings.ToLower(filepath.Ext(sourcePath)), "."),
		byKey:      make(map[string]*Node),
	}
	t.Root = t.add(KindSolution, filepath.Base(sourcePath), "", "", "solution", nil)
	return t
}

func (t *Tree) newID() int {
	id := t.nextID
	t.nextID++
	return id
}

func (t *Tree) add(kind Kind, name, path, typeLabel, key string, parent *Node) *Node {
	n := &Node{
		ID:        t.newID(),
		Key:       key,
		Kind:      kind,
		Name:      name,
		Path:      path,
		TypeLabel: typeLabel,
		Parent:    parent,
		Expanded:  true,
	}
	if parent != nil {
		parent.Children = append(parent.Children, n)
	}
	return n
}

func (t *Tree) sort() {
	sortNode(t.Root)
}

func sortNode(n *Node) {
	sort.SliceStable(n.Children, func(i, j int) bool {
		a, b := n.Children[i], n.Children[j]
		af, bf := a.Kind == KindFolder, b.Kind == KindFolder
		if af != bf {
			return af
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	})
	for _, c := range n.Children {
		sortNode(c)
	}
}

func applyCollapsed(n *Node, collapsed map[string]bool) {
	if n.Kind == KindFolder || n.Kind == KindSolution {
		n.Expanded = !collapsed[n.Key]
	}
	for _, c := range n.Children {
		applyCollapsed(c, collapsed)
	}
}

func isAncestorOf(node, candidate *Node) bool {
	for p := candidate; p != nil; p = p.Parent {
		if p == node {
			return true
		}
	}
	return false
}

func normalizePath(p string) string {
	return strings.ReplaceAll(strings.TrimSpace(p), "\\", "/")
}

func projectNameFromPath(p string) string {
	name := filepath.Base(p)
	return strings.TrimSuffix(name, filepath.Ext(name))
}

func typeLabelForPath(p string) string {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".csproj":
		return "C#"
	case ".vcxproj":
		return "C++"
	case ".fsproj":
		return "F#"
	case ".vbproj":
		return "VB"
	case ".sqlproj":
		return "SQL"
	case ".pyproj":
		return "Python"
	case ".esproj", ".njsproj":
		return "JS"
	case ".dcproj":
		return "Docker"
	case ".wapproj":
		return "WinApp"
	case ".shproj", ".projitems":
		return "Shared"
	}
	if ext := filepath.Ext(p); ext != "" {
		return strings.TrimPrefix(ext, ".")
	}
	return "Project"
}
