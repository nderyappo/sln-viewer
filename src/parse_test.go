package main

import (
	"os"
	"path/filepath"
	"testing"
)

func findNode(n *Node, name string) *Node {
	if n.Name == name {
		return n
	}
	for _, c := range n.Children {
		if found := findNode(c, name); found != nil {
			return found
		}
	}
	return nil
}

func TestParseSln(t *testing.T) {
	tree, err := LoadTree("testdata/sample.sln")
	if err != nil {
		t.Fatal(err)
	}
	if tree.Projects != 6 || tree.Folders != 3 {
		t.Fatalf("projects/folders = %d/%d, want 6/3", tree.Projects, tree.Folders)
	}

	src := findNode(tree.Root, "src")
	if src == nil || src.Kind != KindFolder {
		t.Fatal("no src folder")
	}
	core := findNode(src, "Core")
	if core == nil || len(core.Children) != 2 {
		t.Fatal("Core folder should hold two projects")
	}
	if core.Children[0].Name != "Core.Domain" || core.Children[1].Name != "Core.Infrastructure" {
		t.Fatalf("unexpected Core children: %v, %v", core.Children[0].Name, core.Children[1].Name)
	}
	if got := core.Children[0].Path; got != "src/Core/Core.Domain.csproj" {
		t.Fatalf("path = %q", got)
	}
	if got := core.Children[0].TypeLabel; got != "C# SDK" {
		t.Fatalf("type = %q", got)
	}
}

func TestParseSlnx(t *testing.T) {
	tree, err := LoadTree("testdata/sample.slnx")
	if err != nil {
		t.Fatal(err)
	}
	if tree.Projects != 7 || tree.Folders != 5 || tree.Files != 1 {
		t.Fatalf("projects/folders/files = %d/%d/%d, want 7/5/1", tree.Projects, tree.Folders, tree.Files)
	}

	folder := findNode(tree.Root, "Инструменты")
	if folder == nil || folder.Kind != KindFolder {
		t.Fatal("Cyrillic folder not found")
	}
	if len(folder.Children) != 2 {
		t.Fatalf("Инструменты has %d children, want 2", len(folder.Children))
	}
	if gen := findNode(folder, "Gen"); gen == nil || gen.TypeLabel != "F#" {
		t.Fatal("Gen project missing or of the wrong type")
	}
}

func TestProjectLine(t *testing.T) {
	name, rel, typeGUID, guid, ok := parseSlnProjectLine(
		`Project("{FAE04EC0-301F-11D3-BF4B-00C04F79EFBC}") = "My App", "src\My App\My App.csproj", "{ABCDEF00-0000-0000-0000-000000000000}"`,
	)
	if !ok {
		t.Fatal("line not parsed")
	}
	if name != "My App" || rel != `src\My App\My App.csproj` || guid != "{ABCDEF00-0000-0000-0000-000000000000}" {
		t.Fatalf("unexpected fields: %q %q %q", name, rel, guid)
	}
	if !isSolutionFolderType("{2150E333-8FDC-42A3-9474-1A3956D46DE8}") {
		t.Fatal("solution folder GUID not recognized")
	}
	if isSolutionFolderType(typeGUID) {
		t.Fatal("C# GUID taken for a solution folder")
	}
	if got := typeLabelForGUID("{8BC9CEB8-8B4A-11D0-8D11-00A0C91BC942}", "a.vcxproj"); got != "C++" {
		t.Fatalf("type = %q, want C++", got)
	}
}

func TestCycleGuard(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cycle.sln")
	content := `Microsoft Visual Studio Solution File, Format Version 12.00
Project("{2150E333-8FDC-42A3-9474-1A3956D46DE8}") = "a", "a", "{11111111-1111-1111-1111-111111111111}"
EndProject
Project("{2150E333-8FDC-42A3-9474-1A3956D46DE8}") = "b", "b", "{22222222-2222-2222-2222-222222222222}"
EndProject
Project("{9A19103F-16F7-4668-BE54-9A1E7A4F7556}") = "P", "P.csproj", "{33333333-3333-3333-3333-333333333333}"
EndProject
Global
	GlobalSection(NestedProjects) = preSolution
		{11111111-1111-1111-1111-111111111111} = {22222222-2222-2222-2222-222222222222}
		{22222222-2222-2222-2222-222222222222} = {11111111-1111-1111-1111-111111111111}
	EndGlobalSection
EndGlobal
`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	tree, err := LoadTree(path)
	if err != nil {
		t.Fatal(err)
	}
	if tree.Projects != 1 {
		t.Fatalf("projects = %d, want 1", tree.Projects)
	}
}

func TestBrokenSolution(t *testing.T) {
	path := filepath.Join(t.TempDir(), "broken.sln")
	if err := os.WriteFile(path, []byte("Microsoft Visual Studio Solution File\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadTree(path); err == nil {
		t.Fatal("a solution without projects should fail")
	}
}
