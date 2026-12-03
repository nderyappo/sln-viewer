package main

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The case solutions under testdata/cases are generated locally and ignored by
// git; they are real folders and files used to look at the viewer by hand. When
// they are present, this test keeps them honest: every project path exists,
// every project has between 20 and 50 files, and every solution mixes C#, F#
// and C++.
func TestCaseSolutions(t *testing.T) {
	if _, err := os.Stat(filepath.Join("testdata", "cases")); os.IsNotExist(err) {
		t.Skip("testdata/cases is ignored by git and not generated here")
	}

	cases := []struct {
		file     string
		format   string
		projects int
	}{
		{"AcmeCommerce/AcmeCommerce.sln", "sln", 16},
		{"NorthwindPlatform/Northwind.Platform.sln", "sln", 14},
		{"ContosoMicroservices/Contoso.Microservices.slnx", "slnx", 20},
		{"FabrikamDesktop/Fabrikam.Desktop.slnx", "slnx", 12},
		{"TailspinAnalytics/Tailspin.Analytics.slnx", "slnx", 17},
	}

	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			path := filepath.Join("testdata", "cases", filepath.FromSlash(tc.file))
			if got := strings.TrimPrefix(filepath.Ext(path), "."); got != tc.format {
				t.Fatalf("format = %q, want %q", got, tc.format)
			}
			tree, err := LoadTree(path)
			if err != nil {
				t.Fatal(err)
			}
			if tree.Projects != tc.projects {
				t.Fatalf("projects = %d, want %d", tree.Projects, tc.projects)
			}
			if tree.Projects < 10 || tree.Projects > 20 {
				t.Fatalf("projects = %d, outside 10..20", tree.Projects)
			}

			languages := map[string]int{}
			var walk func(n *Node)
			walk = func(n *Node) {
				if n.Kind == KindProject {
					languages[n.TypeLabel]++
					dir := filepath.Join(tree.Dir, filepath.FromSlash(filepath.Dir(n.Path)))
					count := countCaseFiles(t, dir)
					if count < 20 || count > 50 {
						t.Errorf("%s: %d files, want 20..50", n.Path, count)
					}
				}
				for _, child := range n.Children {
					walk(child)
				}
			}
			walk(tree.Root)

			hasCSharp, hasFSharp, hasCPP := false, false, false
			for label := range languages {
				switch {
				case strings.HasPrefix(label, "C#"):
					hasCSharp = true
				case label == "F#":
					hasFSharp = true
				case label == "C++":
					hasCPP = true
				}
			}
			if !hasCSharp || !hasFSharp || !hasCPP {
				t.Fatalf("languages = %v, want C#, F# and C++", languages)
			}
		})
	}
}

func countCaseFiles(t *testing.T, dir string) int {
	t.Helper()
	count := 0
	err := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && entry.Name() != ".DS_Store" {
			count++
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return count
}
