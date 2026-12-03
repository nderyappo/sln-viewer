package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestProjectFilesLoadAndExpand(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "App", "Models"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"App/Program.cs", "App/Models/Order.cs", "App/README.md"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Hidden entries must not show up.
	for _, name := range []string{".DS_Store", "bin/Debug/App.dll", "obj/App.o"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, "App", name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "App", name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	m := newTestModel(t)
	m.root = &Tree{Dir: root}
	m.loadProjectFiles(&Node{Kind: KindProject, Name: "App", Path: "App/App.csproj"})

	if m.fileProject != "App" {
		t.Fatalf("project = %q", m.fileProject)
	}
	if len(m.fileRows) != 3 {
		t.Fatalf("rows = %d, want Models, README.md, Program.cs", len(m.fileRows))
	}
	for _, row := range m.fileRows {
		switch row.Node.Name {
		case ".DS_Store", "bin", "obj":
			t.Fatalf("hidden entry %q is in the file tree", row.Node.Name)
		}
	}
	if !m.fileRows[0].Node.Dir || m.fileRows[0].Node.Name != "Models" {
		t.Fatalf("first row = %+v, want the Models folder", m.fileRows[0].Node)
	}

	m.toggleFileNode(0)
	if len(m.fileRows) != 4 {
		t.Fatalf("after expanding Models rows = %d, want 4", len(m.fileRows))
	}
	if m.fileRows[1].Node.Name != "Order.cs" || m.fileRows[1].Depth != 1 {
		t.Fatalf("expanded child = %+v", m.fileRows[1])
	}
}

func TestSelectingProjectShowsItsFiles(t *testing.T) {
	dir := t.TempDir()
	projectDir := filepath.Join(dir, "App")
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projectDir, "Program.cs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(projectDir, "Models"), 0o755); err != nil {
		t.Fatal(err)
	}

	sln := `Microsoft Visual Studio Solution File, Format Version 12.00
Project("{9A19103F-16F7-4668-BE54-9A1E7A4F7556}") = "App", "App\App.csproj", "{11111111-2222-3333-4444-555555555555}"
EndProject
Global
EndGlobal
`
	slnPath := filepath.Join(dir, "Demo.sln")
	if err := os.WriteFile(slnPath, []byte(sln), 0o644); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(t)
	m.openPath(slnPath)
	driver := open(t, m)

	var row struct {
		x, y, w, h float32
	}
	found := false
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == "App" && !hit.IsLabel && hit.Bounds.Width > 100 {
			row.x, row.y = hit.Bounds.X, hit.Bounds.Y
			row.w, row.h = hit.Bounds.Width, hit.Bounds.Height
			found = true
			break
		}
	}
	if !found {
		t.Fatal("no App project row")
	}
	if err := driver.Click(row.x+120, row.y+row.h/2); err != nil {
		t.Fatal(err)
	}

	if m.fileProject != "App" {
		t.Fatalf("file pane project = %q", m.fileProject)
	}
	for _, want := range []string{"Program.cs", "Models"} {
		if !shows(driver, want) {
			t.Fatalf("the file pane does not show %q", want)
		}
	}
}

func TestRefreshFileDirKeepsExpansion(t *testing.T) {
	root := t.TempDir()
	projectDir := filepath.Join(root, "App")
	if err := os.MkdirAll(filepath.Join(projectDir, "Models"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projectDir, "Program.cs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(t)
	m.root = &Tree{Dir: root}
	m.loadProjectFiles(&Node{Kind: KindProject, Name: "App", Path: "App/App.csproj"})
	m.toggleFileNode(0) // Models
	m.fileSelected = filepath.Join(projectDir, "Program.cs")

	if err := os.WriteFile(filepath.Join(projectDir, "Models", "Order.cs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	m.refreshFileDir(filepath.Join(projectDir, "Models"))

	models := m.fileRows[0].Node
	if !models.Expanded || len(models.Children) != 1 || models.Children[0].Name != "Order.cs" {
		t.Fatalf("Models was not refreshed in place: %+v", models)
	}
	if len(m.fileRows) != 3 || m.fileRows[2].Node.Name != "Program.cs" {
		t.Fatalf("rows = %+v", m.fileRows)
	}

	if err := os.Remove(filepath.Join(projectDir, "Program.cs")); err != nil {
		t.Fatal(err)
	}
	m.refreshFileDir(projectDir)
	if len(m.fileRows) != 2 {
		t.Fatalf("after removing Program.cs rows = %d", len(m.fileRows))
	}
	if m.fileSelected != "" {
		t.Fatal("a removed file stayed selected")
	}
}

func demoSolution(t *testing.T) (slnPath, projectDir string) {
	t.Helper()
	dir := t.TempDir()
	projectDir = filepath.Join(dir, "App")
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projectDir, "Program.cs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	sln := `Microsoft Visual Studio Solution File, Format Version 12.00
Project("{9A19103F-16F7-4668-BE54-9A1E7A4F7556}") = "App", "App\App.csproj", "{11111111-2222-3333-4444-555555555555}"
EndProject
Global
EndGlobal
`
	slnPath = filepath.Join(dir, "Demo.sln")
	if err := os.WriteFile(slnPath, []byte(sln), 0o644); err != nil {
		t.Fatal(err)
	}
	return slnPath, projectDir
}

func TestFileWatcherPicksUpNewFiles(t *testing.T) {
	slnPath, projectDir := demoSolution(t)
	m := newTestModel(t)
	m.openPath(slnPath)
	driver := open(t, m)

	var clicked bool
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == "App" && !hit.IsLabel && hit.Bounds.Width > 100 {
			if err := driver.Click(hit.Bounds.X+120, hit.Bounds.Y+hit.Bounds.Height/2); err != nil {
				t.Fatal(err)
			}
			clicked = true
			break
		}
	}
	if !clicked {
		t.Fatal("no App project row")
	}
	if !shows(driver, "Program.cs") {
		t.Fatal("the file pane did not open")
	}

	start := time.Now()
	if err := os.WriteFile(filepath.Join(projectDir, "Added.cs"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for time.Since(start) < 3*time.Second {
		time.Sleep(100 * time.Millisecond)
		if err := driver.Pump(); err != nil {
			t.Fatal(err)
		}
		if shows(driver, "Added.cs") {
			return
		}
	}
	t.Fatal("the file watcher did not report Added.cs")
}

func TestDoubleClickFileWithoutEditorShowsAlert(t *testing.T) {
	slnPath, _ := demoSolution(t)
	m := newTestModel(t)
	m.settings.EditorPath = ""
	m.openPath(slnPath)
	driver := open(t, m)

	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == "App" && !hit.IsLabel && hit.Bounds.Width > 100 {
			if err := driver.Click(hit.Bounds.X+120, hit.Bounds.Y+hit.Bounds.Height/2); err != nil {
				t.Fatal(err)
			}
			break
		}
	}

	var fileHit bool
	var x, y, h float32
	for _, hit := range driver.Snapshot().Hits {
		if hit.Label == "Program.cs" && !hit.IsLabel && hit.Bounds.Width > 100 {
			x, y, h = hit.Bounds.X+40, hit.Bounds.Y, hit.Bounds.Height
			fileHit = true
			break
		}
	}
	if !fileHit {
		t.Fatal("no Program.cs row")
	}
	if err := driver.DoubleClick(x, y+h/2); err != nil {
		t.Fatal(err)
	}
	driver.Pump()

	if !m.alertOpen {
		t.Fatal("double-clicking without an editor did not open the alert")
	}
	if !shows(driver, "Code editor is not set in Settings") {
		t.Fatal("the alert is not on screen")
	}
}

func TestFSharpProjectUsesCompileOrder(t *testing.T) {
	root := t.TempDir()
	projectDir := filepath.Join(root, "Fs")
	for _, dir := range []string{"Domain", "Application", "Unordered"} {
		if err := os.MkdirAll(filepath.Join(projectDir, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{
		"Domain/B.fs", "Domain/A.fs", "Application/A.fs", "Unordered/X.fs",
		"Zeta.fs", "README.md",
	} {
		if err := os.WriteFile(filepath.Join(projectDir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	project := `<Project Sdk="Microsoft.NET.Sdk">
  <ItemGroup>
    <Compile Include="Domain/B.fs" />
    <Compile Include="Application/A.fs" />
  </ItemGroup>
  <ItemGroup>
    <Compile Include="Zeta.fs" />
    <Compile Include="Domain/A.fs" />
  </ItemGroup>
</Project>
`
	if err := os.WriteFile(filepath.Join(projectDir, "Fs.fsproj"), []byte(project), 0o644); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(t)
	m.root = &Tree{Dir: root}
	m.loadProjectFiles(&Node{Kind: KindProject, Name: "Fs", Path: "Fs/Fs.fsproj"})

	wantRoot := []string{"Domain", "Application", "Zeta.fs", "Unordered", "Fs.fsproj", "README.md"}
	if len(m.fileRows) != len(wantRoot) {
		t.Fatalf("root rows = %d, want %d: %+v", len(m.fileRows), len(wantRoot), m.fileRows)
	}
	for i, name := range wantRoot {
		if m.fileRows[i].Node.Name != name {
			t.Fatalf("root row %d = %q, want %q", i, m.fileRows[i].Node.Name, name)
		}
	}
	if !m.fileRows[0].Node.Dir || !m.fileRows[1].Node.Dir || m.fileRows[2].Node.Dir {
		t.Fatalf("root kinds are wrong: %+v", m.fileRows)
	}

	m.toggleFileNode(0) // Domain
	if len(m.fileRows) != len(wantRoot)+2 {
		t.Fatalf("rows after expanding Domain = %d", len(m.fileRows))
	}
	if m.fileRows[1].Node.Name != "B.fs" || m.fileRows[1].Depth != 1 {
		t.Fatalf("first Domain file = %+v, want B.fs", m.fileRows[1])
	}
	if m.fileRows[2].Node.Name != "A.fs" || m.fileRows[2].Depth != 1 {
		t.Fatalf("second Domain file = %+v, want A.fs", m.fileRows[2])
	}
}

func TestFSharpProjectWithoutCompileItemsKeepsAlphabeticalOrder(t *testing.T) {
	root := t.TempDir()
	projectDir := filepath.Join(root, "Fs")
	if err := os.MkdirAll(filepath.Join(projectDir, "Models"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"B.fs", "A.fs", "Models/Order.fs", "Fs.fsproj"} {
		if err := os.WriteFile(filepath.Join(projectDir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	m := newTestModel(t)
	m.root = &Tree{Dir: root}
	m.loadProjectFiles(&Node{Kind: KindProject, Name: "Fs", Path: "Fs/Fs.fsproj"})

	if m.fileOrder != nil || m.fileFolderOrder != nil {
		t.Fatal("a project without <Compile> items should not have an order map")
	}
	want := []string{"Models", "A.fs", "B.fs", "Fs.fsproj"}
	if len(m.fileRows) != len(want) {
		t.Fatalf("rows = %d, want %d: %+v", len(m.fileRows), len(want), m.fileRows)
	}
	for i, name := range want {
		if m.fileRows[i].Node.Name != name {
			t.Fatalf("row %d = %q, want %q", i, m.fileRows[i].Node.Name, name)
		}
	}
}

func TestFSharpOrderRefreshReordersLoadedFolders(t *testing.T) {
	root := t.TempDir()
	projectDir := filepath.Join(root, "Fs")
	if err := os.MkdirAll(filepath.Join(projectDir, "Domain"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Domain/B.fs", "Domain/A.fs", "Fs.fsproj"} {
		if err := os.WriteFile(filepath.Join(projectDir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeProject := func(order string) {
		t.Helper()
		project := "<Project Sdk=\"Microsoft.NET.Sdk\">\n  <ItemGroup>\n" + order + "  </ItemGroup>\n</Project>\n"
		if err := os.WriteFile(filepath.Join(projectDir, "Fs.fsproj"), []byte(project), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeProject("    <Compile Include=\"Domain/B.fs\" />\n    <Compile Include=\"Domain/A.fs\" />\n")

	m := newTestModel(t)
	m.root = &Tree{Dir: root}
	m.loadProjectFiles(&Node{Kind: KindProject, Name: "Fs", Path: "Fs/Fs.fsproj"})
	m.toggleFileNode(0) // Domain
	if m.fileRows[1].Node.Name != "B.fs" || m.fileRows[2].Node.Name != "A.fs" {
		t.Fatalf("initial Domain order = %q, %q", m.fileRows[1].Node.Name, m.fileRows[2].Node.Name)
	}
	bID := m.fileRows[1].Node.ID

	writeProject("    <Compile Include=\"Domain/A.fs\" />\n    <Compile Include=\"Domain/B.fs\" />\n")
	m.refreshFileDir(projectDir)

	if !m.fileRows[0].Node.Expanded {
		t.Fatal("refreshing the project collapsed the Domain folder")
	}
	if m.fileRows[1].Node.Name != "A.fs" || m.fileRows[2].Node.Name != "B.fs" {
		t.Fatalf("refreshed Domain order = %q, %q", m.fileRows[1].Node.Name, m.fileRows[2].Node.Name)
	}
	if m.fileRows[2].Node.ID != bID {
		t.Fatal("B.fs lost its identity while its position changed")
	}
}

func TestFSharpOrderFallsBackWhenCompileItemsAreRemoved(t *testing.T) {
	root := t.TempDir()
	projectDir := filepath.Join(root, "Fs")
	if err := os.MkdirAll(projectDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Zeta.fs", "Alpha.fs", "Fs.fsproj"} {
		if err := os.WriteFile(filepath.Join(projectDir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	project := `<Project Sdk="Microsoft.NET.Sdk">
  <ItemGroup>
    <Compile Include="Zeta.fs" />
    <Compile Include="Alpha.fs" />
  </ItemGroup>
</Project>
`
	if err := os.WriteFile(filepath.Join(projectDir, "Fs.fsproj"), []byte(project), 0o644); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(t)
	m.root = &Tree{Dir: root}
	m.loadProjectFiles(&Node{Kind: KindProject, Name: "Fs", Path: "Fs/Fs.fsproj"})
	if m.fileRows[0].Node.Name != "Zeta.fs" || m.fileRows[1].Node.Name != "Alpha.fs" {
		t.Fatalf("initial order = %q, %q", m.fileRows[0].Node.Name, m.fileRows[1].Node.Name)
	}

	if err := os.WriteFile(filepath.Join(projectDir, "Fs.fsproj"), []byte("<Project Sdk=\"Microsoft.NET.Sdk\" />\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	m.refreshFileDir(projectDir)

	want := []string{"Alpha.fs", "Fs.fsproj", "Zeta.fs"}
	for i, name := range want {
		if m.fileRows[i].Node.Name != name {
			t.Fatalf("alphabetical row %d = %q, want %q", i, m.fileRows[i].Node.Name, name)
		}
	}
	if m.fileOrder != nil || m.fileFolderOrder != nil {
		t.Fatal("the order maps should be cleared with the <Compile> items")
	}
}
