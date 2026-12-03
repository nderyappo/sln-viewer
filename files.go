package main

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// The right pane of the tree screen: the files and folders of the selected
// project. The file tree is lazy: a folder is read when it is first expanded.
//
// An F# project keeps the same folder tree, but its files come in the order of
// the <Compile> items in the .fsproj, and a folder sits where its first file
// appears. Files that are not part of the project follow the ordered ones.

type FileNode struct {
	ID       int
	Name     string
	Path     string
	Dir      bool
	Size     int64
	Children []*FileNode
	Expanded bool
	Loaded   bool
}

type FileRow struct {
	Node  *FileNode
	Depth int
}

func (m *model) fileRowKey(i int) int {
	if i < 0 || i >= len(m.fileRows) {
		return 0
	}
	return m.fileRows[i].Node.ID
}

func (m *model) fileRowLabel(i int) string {
	if i < 0 || i >= len(m.fileRows) {
		return ""
	}
	return m.fileRows[i].Node.Name
}

func (m *model) fileNodeAt(i int) ui.TreeNode {
	if i < 0 || i >= len(m.fileRows) {
		return ui.TreeNode{}
	}
	node := m.fileRows[i].Node
	return ui.TreeNode{
		Depth:    m.fileRows[i].Depth,
		Branch:   node.Dir,
		Expanded: node.Expanded,
		Selected: node.Path == m.fileSelected,
	}
}

// selectSystemNode points the file pane at a project, or clears it for a
// solution folder or a file.
func (m *model) selectSystemNode(node *Node) {
	if node != nil && node.Kind == KindProject {
		m.loadProjectFiles(node)
		return
	}
	m.clearProjectFiles()
}

func (m *model) clearProjectFiles() {
	m.stopFileWatcher()
	m.fileProject = ""
	m.fileDir = ""
	m.fileProjectPath = ""
	m.fileOrder = nil
	m.fileFolderOrder = nil
	m.fileErr = ""
	m.fileRoots = nil
	m.fileRows = nil
	m.fileSelected = ""
	m.fileNextID = 0
	m.lastFileKey = ""
}

func (m *model) loadProjectFiles(project *Node) {
	m.clearProjectFiles()
	if m.root == nil || project.Path == "" {
		return
	}
	m.fileProject = project.Name
	m.fileProjectPath = filepath.Join(m.root.Dir, filepath.FromSlash(project.Path))
	m.fileDir = filepath.Dir(m.fileProjectPath)
	m.reloadFileOrder()

	entries, err := os.ReadDir(m.fileDir)
	if err != nil {
		m.fileErr = err.Error()
		return
	}
	m.fileRoots = m.buildFileNodes(m.fileDir, entries)
	m.rebuildFileRows()
	m.startFileWatcher()
}

// reloadFileOrder reads the F# compile order for the selected project. For
// other projects, both maps stay empty and the file tree stays alphabetical.
func (m *model) reloadFileOrder() {
	m.fileOrder = nil
	m.fileFolderOrder = nil
	if m.fileProjectPath == "" || !strings.EqualFold(filepath.Ext(m.fileProjectPath), ".fsproj") {
		return
	}
	order := fsharpCompileOrder(m.fileProjectPath)
	if len(order) == 0 {
		return
	}

	m.fileOrder = make(map[string]int, len(order))
	m.fileFolderOrder = make(map[string]int)
	rank := 0
	for _, path := range order {
		if _, exists := m.fileOrder[path]; exists {
			continue
		}
		rank++
		m.fileOrder[path] = rank
		for dir := filepath.Dir(path); dir != m.fileDir; dir = filepath.Dir(dir) {
			rel, err := filepath.Rel(m.fileDir, dir)
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
				break
			}
			if _, exists := m.fileFolderOrder[dir]; !exists {
				m.fileFolderOrder[dir] = rank
			}
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
		}
	}
}

// fsharpCompileOrder returns the <Compile Include> paths of an F# project in
// document order. Paths are made absolute against the project file. Items that
// use MSBuild properties or wildcards are left to the normal file listing.
func fsharpCompileOrder(projectPath string) []string {
	file, err := os.Open(projectPath)
	if err != nil {
		return nil
	}
	defer file.Close()

	dec := xml.NewDecoder(file)
	var order []string
	for {
		token, err := dec.Token()
		if err != nil {
			break
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "Compile" {
			continue
		}
		for _, attr := range start.Attr {
			if attr.Name.Local != "Include" {
				continue
			}
			include := strings.TrimSpace(attr.Value)
			if include == "" || strings.ContainsAny(include, "*?$") {
				break
			}
			include = strings.ReplaceAll(include, `\`, "/")
			if !filepath.IsAbs(include) {
				include = filepath.Join(filepath.Dir(projectPath), filepath.FromSlash(include))
			}
			order = append(order, filepath.Clean(include))
			break
		}
		_ = dec.Skip()
	}
	return order
}

func (m *model) buildFileNodes(dir string, entries []os.DirEntry) []*FileNode {
	return m.mergeFileNodes(dir, entries, nil)
}

// mergeFileNodes refreshes a directory listing without losing the nodes it
// already had: a directory keeps its ID, expansion and loaded children.
func (m *model) mergeFileNodes(dir string, entries []os.DirEntry, old []*FileNode) []*FileNode {
	previous := make(map[string]*FileNode, len(old))
	for _, node := range old {
		previous[node.Path] = node
	}

	nodes := make([]*FileNode, 0, len(entries))
	for _, entry := range entries {
		if skipFileEntry(entry.Name(), entry.IsDir()) {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		node, ok := previous[path]
		if !ok {
			node = &FileNode{ID: m.fileNextID, Path: path}
			m.fileNextID++
		}
		node.Name = entry.Name()
		node.Dir = entry.IsDir()
		if !node.Dir {
			if info, err := entry.Info(); err == nil {
				node.Size = info.Size()
			}
		} else {
			node.Size = 0
		}
		nodes = append(nodes, node)
	}
	m.sortFileNodes(nodes)
	return nodes
}

func (m *model) sortFileNodes(nodes []*FileNode) {
	sort.SliceStable(nodes, func(i, j int) bool {
		left, right := m.fileRank(nodes[i]), m.fileRank(nodes[j])
		if (left > 0) != (right > 0) {
			return left > 0
		}
		if left > 0 && left != right {
			return left < right
		}
		if nodes[i].Dir != nodes[j].Dir {
			return nodes[i].Dir
		}
		return strings.ToLower(nodes[i].Name) < strings.ToLower(nodes[j].Name)
	})
}

func (m *model) fileRank(node *FileNode) int {
	if node.Dir {
		return m.fileFolderOrder[node.Path]
	}
	return m.fileOrder[node.Path]
}

// sortLoadedFileNodes applies a changed F# order to folders that are already
// expanded as well as to the root listing.
func (m *model) sortLoadedFileNodes(nodes []*FileNode) {
	m.sortFileNodes(nodes)
	for _, node := range nodes {
		if node.Dir && node.Loaded {
			m.sortLoadedFileNodes(node.Children)
		}
	}
}

func skipFileEntry(name string, dir bool) bool {
	if name == ".DS_Store" {
		return true
	}
	if dir && (strings.EqualFold(name, "bin") || strings.EqualFold(name, "obj")) {
		return true
	}
	return false
}

func findFileNode(nodes []*FileNode, path string) *FileNode {
	for _, node := range nodes {
		if node.Path == path {
			return node
		}
		if node.Dir {
			if found := findFileNode(node.Children, path); found != nil {
				return found
			}
		}
	}
	return nil
}

func (m *model) rebuildFileRows() {
	m.fileRows = m.fileRows[:0]
	var walk func(nodes []*FileNode, depth int)
	walk = func(nodes []*FileNode, depth int) {
		for _, node := range nodes {
			m.fileRows = append(m.fileRows, FileRow{Node: node, Depth: depth})
			if node.Dir && node.Expanded {
				walk(node.Children, depth+1)
			}
		}
	}
	walk(m.fileRoots, 0)
}

func (m *model) toggleFileNode(i int) {
	if i < 0 || i >= len(m.fileRows) {
		return
	}
	node := m.fileRows[i].Node
	if !node.Dir {
		return
	}
	node.Expanded = !node.Expanded
	if node.Expanded && !node.Loaded {
		node.Loaded = true
		entries, err := os.ReadDir(node.Path)
		if err != nil {
			m.fileErr = err.Error()
			node.Expanded = false
		} else {
			node.Children = m.buildFileNodes(node.Path, entries)
		}
	}
	m.rebuildFileRows()
	m.publishFileWatchDirs()
}

func (m *model) chooseFileRow(c ui.C, i int) {
	if i < 0 || i >= len(m.fileRows) {
		return
	}
	node := m.fileRows[i].Node
	m.fileSelected = node.Path

	now := time.Now()
	double := node.Path == m.lastFileKey && now.Sub(m.lastFileAt) < 450*time.Millisecond
	m.lastFileKey, m.lastFileAt = node.Path, now
	if !double {
		return
	}
	m.lastFileKey = ""

	if node.Dir {
		m.toggleFileNode(i)
		return
	}
	// Open after the paint that delivered the double click: opening an alert or
	// launching an editor from inside it would race the click being finished.
	path := node.Path
	c.After(func() { m.openInEditor(path) })
}

func (m *model) filesPane(c ui.C, theme gfx.Theme) {
	ui.Column(c).Fill().Children(func() {
		ui.Row(c).Height(46).PadX(14).Gap(8).Items(ui.Center).Children(func() {
			ui.Icon(c, FolderOpen).Size(m.fs(15), m.fs(15)).Color(theme.Primary)
			ui.Column(c).Grow(1).Gap(1).Children(func() {
				title := "Files"
				if m.fileProject != "" {
					title = m.fileProject
				}
				ui.Text(c, title).FontSize(m.fs(13.5)).Weight(gfx.WeightMedium).Ellipsis()
				if m.fileDir != "" {
					subtitle := m.fileDir
					if m.root != nil {
						if rel, err := filepath.Rel(m.root.Dir, m.fileDir); err == nil {
							subtitle = filepath.ToSlash(rel)
						}
					}
					ui.Text(c, subtitle).FontSize(m.fs(10.5)).Muted().Ellipsis()
				}
			})
			if m.fileDir != "" {
				if ui.Button(c, "Reveal in Finder").Icon(FolderOpen).IconOnly().Ghost().Small().
					Tooltip("Reveal in Finder").Clicked() {
					revealInFinder(m.fileDir)
				}
			}
		})
		ui.Divider(c)

		if m.fileProject == "" {
			m.paneEmpty(c, theme, File, "No project selected", "Select a project in the solution tree.")
			return
		}
		if m.fileErr != "" {
			ui.Column(c).Fill().Center().Gap(8).Pad(24).Children(func() {
				ui.Icon(c, File).Size(30, 30).Color(theme.Danger)
				ui.Text(c, "Cannot read the project folder").FontSize(m.fs(14)).Weight(gfx.WeightMedium)
				ui.Text(c, m.fileErr).FontSize(m.fs(11)).Color(theme.Danger).TextCenter()
				ui.Text(c, m.fileDir).FontSize(m.fs(10.5)).Muted().TextCenter().Ellipsis()
			})
			return
		}
		if len(m.fileRows) == 0 {
			m.paneEmpty(c, theme, File, "Empty folder", "This project folder has no files.")
			return
		}

		m.fileTree.RowHeight = m.fs(28)
		m.fileTree.Indent = m.settings.TreeIndent
		ui.Tree(c, &m.fileTree, len(m.fileRows), m.fileRowLabel, func(i int) {
			m.declareFileRow(c, i)
		}).Grow(1)
		if i, ok := m.fileTree.Toggled(); ok {
			m.toggleFileNode(i)
		}
		if i, ok := m.fileTree.Chosen(); ok {
			m.chooseFileRow(c, i)
		}
	})
}

func (m *model) declareFileRow(c ui.C, i int) {
	if i < 0 || i >= len(m.fileRows) {
		return
	}
	node := m.fileRows[i].Node
	theme := *c.Theme()

	row := ui.Row(c).FillWidth()
	if !node.Dir {
		// The same chevron room the solution tree reserves on branch rows.
		row = row.PadLeft(24)
	}
	row.Gap(8).Items(ui.Center).Children(func() {
		icon := File
		color := theme.MutedForeground
		if node.Dir {
			icon = Folder
			color = ayuBlue
		} else if isCodeFile(node.Name) {
			icon = FileCode
			color = ayuGreen
		}
		ui.Icon(c, icon).Size(m.fs(14), m.fs(14)).Color(color)
		ui.Text(c, node.Name).FontSize(m.fs(13)).Grow(1).Ellipsis()
		if !node.Dir {
			ui.Text(c, humanSize(node.Size)).FontSize(m.fs(10.5)).Muted().Width(m.fs(64)).TextEnd()
		}
	})
}

func isCodeFile(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".cs", ".fs", ".fsx", ".vb", ".go", ".rs", ".py", ".js", ".jsx", ".ts", ".tsx",
		".c", ".h", ".cc", ".cpp", ".hpp", ".csproj", ".fsproj", ".vbproj", ".sln", ".slnx",
		".json", ".xml", ".yml", ".yaml", ".toml", ".props", ".targets":
		return true
	}
	return false
}

func humanSize(n int64) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	value := float64(n)
	units := []string{"KB", "MB", "GB", "TB"}
	for _, unit := range units {
		value /= 1024
		if value < 1024 {
			return fmt.Sprintf("%.1f %s", value, unit)
		}
	}
	return fmt.Sprintf("%.1f PB", value/1024)
}
