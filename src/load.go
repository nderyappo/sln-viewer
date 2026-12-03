package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LoadTree parses a .sln or .slnx file.
func LoadTree(path string) (*Tree, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".sln":
		return parseSln(path)
	case ".slnx":
		return parseSlnx(path)
	}
	return nil, fmt.Errorf("unsupported solution file: %s", path)
}

func isSolutionPath(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".sln", ".slnx":
		return true
	}
	return false
}

// findSolution walks up from dir and returns the nearest .sln/.slnx.
func findSolution(dir string) (string, bool) {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	for {
		entries, err := os.ReadDir(dir)
		if err == nil {
			best := ""
			for _, e := range entries {
				if e.IsDir() {
					continue
				}
				name := e.Name()
				lower := strings.ToLower(name)
				switch {
				case strings.HasSuffix(lower, ".sln"):
					if best == "" || !strings.HasSuffix(strings.ToLower(best), ".sln") || lower < strings.ToLower(best) {
						best = name
					}
				case strings.HasSuffix(lower, ".slnx"):
					if best == "" {
						best = name
					}
				}
			}
			if best != "" {
				return filepath.Join(dir, best), true
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

// printTree writes the solution tree to stdout, without a window.
func printTree(t *Tree) {
	fmt.Println(t.Root.Name)
	printChildren(t.Root, "")
}

func printChildren(n *Node, prefix string) {
	for i, c := range n.Children {
		last := i == len(n.Children)-1
		connector := "├── "
		if last {
			connector = "└── "
		}
		suffix := ""
		if c.Kind == KindFolder {
			suffix = "/"
		}
		switch {
		case c.Kind == KindProject:
			fmt.Printf("%s%s%s%s  (%s)  %s\n", prefix, connector, c.Name, suffix, c.TypeLabel, c.Path)
		case c.Path != "":
			fmt.Printf("%s%s%s%s  %s\n", prefix, connector, c.Name, suffix, c.Path)
		default:
			fmt.Printf("%s%s%s%s\n", prefix, connector, c.Name, suffix)
		}
		next := prefix + "│   "
		if last {
			next = prefix + "    "
		}
		printChildren(c, next)
	}
}
