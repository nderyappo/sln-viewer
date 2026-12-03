package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
)

// Ayu Mirage palette.
var (
	ayuBG        = gfx.RGB24(0x1F2430)
	ayuCard      = gfx.RGB24(0x232834)
	ayuBorder    = gfx.RGB24(0x2B3240)
	ayuFG        = gfx.RGB24(0xCBCCC6)
	ayuMuted     = gfx.RGB24(0x707A8C)
	ayuHover     = gfx.RGB24(0x27314A)
	ayuSelection = gfx.RGB24(0x33415E)
	ayuAccent    = gfx.RGB24(0xFFCC66)
	ayuBlue      = gfx.RGB24(0x73D0FF)
	ayuGreen     = gfx.RGB24(0xBAE67E)
	ayuCyan      = gfx.RGB24(0x95E6CB)
	ayuPurple    = gfx.RGB24(0xD4BFFF)
	ayuOrange    = gfx.RGB24(0xFFA759)
	ayuRed       = gfx.RGB24(0xF28779)
	ayuYellow    = gfx.RGB24(0xFFEE99)
)

func ayuMirage() gfx.Theme {
	t := gfx.DarkTheme()
	t.Background = ayuBG
	t.Foreground = ayuFG
	t.Card = ayuCard
	t.CardForeground = ayuFG
	t.CardElevated = ayuCard
	t.Popover = ayuCard
	t.PopoverForeground = ayuFG
	t.Muted = gfx.RGB24(0x2A3040)
	t.MutedForeground = ayuMuted
	t.Border = ayuBorder
	t.Hover = ayuHover
	t.Input = ayuBorder
	t.Primary = ayuAccent
	t.PrimaryForeground = ayuBG
	t.Selection = ayuSelection
	t.SelectionForeground = ayuFG
	t.Secondary = gfx.RGB24(0x2B3240)
	t.SecondaryForeground = ayuFG
	t.Accent = ayuHover
	t.AccentForeground = ayuFG
	t.Ring = ayuBlue
	t.Success = ayuGreen
	t.Danger = ayuRed
	t.DangerForeground = ayuBG
	t.Warning = ayuOrange
	return t
}

func typeColor(label string, theme gfx.Theme) gfx.Color {
	switch {
	case strings.HasPrefix(label, "C#"):
		return ayuGreen
	case label == "C++":
		return ayuBlue
	case label == "F#":
		return ayuCyan
	case label == "VB":
		return ayuPurple
	case label == "SQL", label == "WinApp":
		return ayuOrange
	case label == "Python", label == "JS":
		return ayuYellow
	case label == "Docker":
		return ayuBlue
	case label == "Shared":
		return theme.MutedForeground
	}
	return theme.MutedForeground
}

type row struct {
	Node  *Node
	Depth int
}

type model struct {
	theme gfx.Theme

	tree        ui.TreeState
	rows        []row
	root        *Tree
	path        string
	collapsed   map[string]bool
	selectedKey string

	errText   string
	missing   bool
	watchOn   bool
	watchGen  int
	watchStop chan struct{}

	countsText  string
	updatedText string

	lastChosenKey string
	lastChosenAt  time.Time

	pickerOpen  bool
	pickerAt    time.Time
	pickerOpens int

	inv  app.Invalidator
	drop ui.FileDropState

	// Home screen, settings and the solution index.
	dataDir      string
	settings     Prefs
	session      Session
	tabs         []*Tab
	active       int
	nextTabID    int
	showTree     bool
	allowIndex   bool
	indexStarted bool

	settingsOpen bool
	aboutOpen    bool
	fontSlider   ui.SliderState
	indentSlider ui.SliderState

	recentList   ui.ListState
	indexList    ui.ListState
	indexFilter  string
	indexed      []IndexEntry
	filtered     []int
	indexing     bool
	indexFound   int
	indexCurrent string
	indexStop    chan struct{}
	indexGen     int

	split ui.SplitterState

	// Right pane of the tree screen: the selected project's files.
	treeSplit       ui.SplitterState
	fileTree        ui.TreeState
	fileRoots       []*FileNode
	fileRows        []FileRow
	fileProject     string
	fileDir         string
	fileProjectPath string
	fileOrder       map[string]int
	fileFolderOrder map[string]int
	fileErr         string
	fileSelected    string
	fileNextID      int
	lastFileKey     string
	lastFileAt      time.Time

	fileWatchMu   sync.Mutex
	fileWatchDirs []string
	fileWatchStop chan struct{}
	fileWatchGen  int

	alertOpen  bool
	alertTitle string
	alertBody  string
}

func newModel() *model {
	return newModelAt("")
}

func newModelAt(dir string) *model {
	dir = dataDirFor(dir)
	m := &model{
		theme:     ayuMirage(),
		collapsed: make(map[string]bool),
		dataDir:   dir,
	}
	m.settings = loadSettings(dir)
	m.session = loadSession(dir)
	m.fontSlider.Value = m.settings.FontSize
	m.indentSlider.Value = m.settings.TreeIndent
	m.indexed = loadIndex(dir)
	m.rebuildIndexedView()
	m.split = ui.SplitterState{Pos: 380, Ratio: 0.36}
	m.treeSplit = ui.SplitterState{Pos: 560, Ratio: 0.52}

	m.tabs = append(m.tabs, m.newTab(TabHome, "", nil))
	activeIndex := 0
	wanted := m.session.ActiveTab
	for i, path := range m.session.OpenTabs {
		abs := path
		if resolved, err := filepath.Abs(path); err == nil {
			abs = resolved
		}
		tree, err := LoadTree(abs)
		if err != nil {
			if wanted == i+1 {
				wanted = -1
			}
			continue
		}
		m.tabs = append(m.tabs, m.newTab(TabSolution, abs, tree))
		if wanted == i+1 {
			activeIndex = len(m.tabs) - 1
		}
	}
	m.active = activeIndex
	if m.active > 0 {
		m.applyTab(m.tabs[m.active])
		m.startWatcher()
		if m.fileDir != "" {
			m.publishFileWatchDirs()
			m.startFileWatcher()
		}
	}

	m.recentList.Label = func(i int) string {
		if i >= 0 && i < len(m.session.Recent) {
			return filepath.Base(m.session.Recent[i].Path)
		}
		return ""
	}
	m.indexList.Label = func(i int) string {
		if i >= 0 && i < len(m.filtered) && m.filtered[i] < len(m.indexed) {
			return filepath.Base(m.indexed[m.filtered[i]].Path)
		}
		return ""
	}
	m.indexList.Key = func(i int) int {
		if i >= 0 && i < len(m.filtered) {
			return m.filtered[i]
		}
		return 0
	}
	return m
}

// fs scales a design size (14 was the default name size) by the font setting.
func (m *model) fs(size float32) float32 {
	base := m.settings.FontSize
	if base < 11 || base > 20 {
		base = 14
	}
	return size * base / 14
}

func config(m *model) app.Config {
	return app.Config{
		Title:       appName,
		Width:       1120,
		Height:      720,
		MinWidth:    760,
		MinHeight:   440,
		Maximized:   platformMaximized() && os.Getenv("VIVA_HEADLESS") == "",
		Invalidator: &m.inv,
		OnClosed: func() {
			m.saveActiveTab()
			m.saveSession()
			m.stopWatcher()
			m.stopIndexing()
			m.stopFileWatcher()
		},
	}
}

// ----- rows ---------------------------------------------------------------

func (m *model) rowKey(i int) int {
	if i < 0 || i >= len(m.rows) {
		return 0
	}
	return m.rows[i].Node.ID
}

func (m *model) rowLabel(i int) string {
	if i < 0 || i >= len(m.rows) {
		return ""
	}
	return m.rows[i].Node.Name
}

func (m *model) nodeAt(i int) ui.TreeNode {
	if i < 0 || i >= len(m.rows) {
		return ui.TreeNode{}
	}
	r := m.rows[i]
	return ui.TreeNode{
		Depth:    r.Depth,
		Branch:   r.Node.Branch(),
		Expanded: r.Node.Expanded,
		Selected: m.selectedKey != "" && r.Node.Key == m.selectedKey,
	}
}

func (m *model) rebuildRows() {
	m.rows = m.rows[:0]
	if m.root == nil {
		return
	}
	var walk func(n *Node, depth int)
	walk = func(n *Node, depth int) {
		for _, c := range n.Children {
			m.rows = append(m.rows, row{Node: c, Depth: depth})
			if c.Branch() && c.Expanded {
				walk(c, depth+1)
			}
		}
	}
	walk(m.root.Root, 0)
}

func (m *model) toggle(i int) {
	if i < 0 || i >= len(m.rows) {
		return
	}
	n := m.rows[i].Node
	if !n.Branch() {
		return
	}
	n.Expanded = !n.Expanded
	if n.Expanded {
		delete(m.collapsed, n.Key)
	} else {
		m.collapsed[n.Key] = true
	}
	m.rebuildRows()
}

func (m *model) choose(i int) {
	if i < 0 || i >= len(m.rows) {
		return
	}
	n := m.rows[i].Node
	now := time.Now()
	if n.Key == m.lastChosenKey && now.Sub(m.lastChosenAt) < 450*time.Millisecond &&
		(n.Kind == KindProject || n.Kind == KindFile) {
		m.openInSystem(n)
	}
	m.lastChosenKey, m.lastChosenAt = n.Key, now
	m.selectedKey = n.Key
	m.selectSystemNode(n)
}

func (m *model) openInSystem(n *Node) {
	if m.root == nil || n.Path == "" {
		return
	}
	full := filepath.Join(m.root.Dir, filepath.FromSlash(n.Path))
	if err := openInDefaultApp(full); err != nil {
		m.errText = err.Error()
	}
}

// ----- loading and watching ----------------------------------------------

func (m *model) openPath(path string) {
	if path == "" {
		return
	}
	abs := path
	if resolved, err := filepath.Abs(path); err == nil {
		abs = resolved
	}
	if index := m.findTab(abs); index > 0 {
		m.activateTab(index)
		m.addRecent(abs)
		return
	}

	tree, err := LoadTree(abs)
	if err != nil {
		m.errText = err.Error()
		return
	}
	m.tabs = append(m.tabs, m.newTab(TabSolution, abs, tree))
	m.activateTab(len(m.tabs) - 1)
	m.addRecent(abs)
}

func (m *model) reloadNow() {
	if m.path == "" {
		return
	}
	tree, err := LoadTree(m.path)
	if err != nil {
		m.errText = err.Error()
		return
	}
	m.applyTree(tree)
}

func (m *model) applyTree(tree *Tree) {
	m.root = tree
	m.errText = ""
	m.missing = false
	applyCollapsed(tree.Root, m.collapsed)
	if m.selectedKey != "" && findKey(tree.Root, m.selectedKey) == nil {
		m.selectedKey = ""
	}
	switch node := findKey(tree.Root, m.selectedKey); {
	case node != nil && node.Kind == KindProject:
		m.selectSystemNode(node)
	default:
		m.clearProjectFiles()
	}
	m.rebuildRows()
	m.updateSummary()
	m.updatedText = time.Now().Format("15:04:05")
}

func findKey(n *Node, key string) *Node {
	if n.Key == key {
		return n
	}
	for _, c := range n.Children {
		if found := findKey(c, key); found != nil {
			return found
		}
	}
	return nil
}

func (m *model) updateSummary() {
	if m.root == nil {
		m.countsText = ""
		return
	}
	m.countsText = fmt.Sprintf("%s · %s",
		plural(m.root.Projects, "project", "projects"),
		plural(m.root.Folders, "folder", "folders"),
	)
	if m.root.Files > 0 {
		m.countsText += " · " + plural(m.root.Files, "file", "files")
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

func fileSignature(path string) (string, bool) {
	fi, err := os.Stat(path)
	if err != nil {
		return "", false
	}
	return fmt.Sprintf("%d:%d", fi.ModTime().UnixNano(), fi.Size()), true
}

func (m *model) startWatcher() {
	m.stopWatcher()
	if !m.watchOn || m.path == "" {
		return
	}
	m.watchGen++
	gen := m.watchGen
	stop := make(chan struct{})
	m.watchStop = stop
	path := m.path
	go func() {
		defer func() {
			if r := recover(); r != nil {
				writePanic("watcher", r)
			}
		}()
		m.watchLoop(path, gen, stop)
	}()
}

func (m *model) stopWatcher() {
	m.watchGen++
	if m.watchStop != nil {
		close(m.watchStop)
		m.watchStop = nil
	}
}

func (m *model) watchLoop(path string, gen int, stop <-chan struct{}) {
	last, ok := fileSignature(path)
	missing := !ok
	ticker := time.NewTicker(350 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}

		sig, ok := fileSignature(path)
		if !ok {
			if !missing {
				missing = true
				m.inv.Post(func() {
					if gen != m.watchGen {
						return
					}
					m.missing = true
				})
			}
			continue
		}
		if missing {
			missing = false
			m.inv.Post(func() {
				if gen != m.watchGen {
					return
				}
				m.missing = false
			})
		}
		if sig == last {
			continue
		}
		last = sig

		tree, err := LoadTree(path)
		if err != nil {
			msg := err.Error()
			m.inv.Post(func() {
				if gen != m.watchGen {
					return
				}
				m.errText = msg
			})
			continue
		}
		m.inv.Post(func() {
			if gen != m.watchGen {
				return
			}
			m.applyTree(tree)
		})
	}
}

// ----- page ---------------------------------------------------------------

func (m *model) page(c ui.C) {
	theme := *c.Theme()

	if m.allowIndex && !m.indexStarted {
		m.indexStarted = true
		m.startIndexing()
	}
	m.tree.RowHeight = m.fs(30)
	m.tree.Indent = m.settings.TreeIndent

	if ui.Shortcut(c, ui.Primary, "o") {
		m.chooseFile(c)
	}
	if m.showTree && ui.Shortcut(c, ui.Primary, "r") {
		m.reloadNow()
	}
	if ui.Shortcut(c, ui.Primary, "w") && m.active > 0 {
		m.closeTab(m.active)
	}
	for n := 1; n <= 9; n++ {
		if ui.Shortcut(c, ui.Primary, fmt.Sprintf("%d", n)) {
			m.activateTab(n - 1)
		}
	}

	ui.Column(c).Fill().Children(func() {
		m.tabBar(c, theme)
		ui.Divider(c)
		m.header(c, theme)
		ui.Divider(c)
		ui.Column(c).Grow(1).DropFiles(&m.drop).Children(func() {
			if m.showTree && m.root != nil {
				m.treeView(c)
			} else {
				m.homeView(c, theme)
			}
		})
		ui.Divider(c)
		m.status(c, theme)
	})

	if _, paths := m.drop.Dropped(); len(paths) > 0 {
		for _, p := range paths {
			if isSolutionPath(p) {
				picked := p
				c.After(func() { m.openPath(picked) })
				break
			}
		}
	}

	m.alertDialog(c)
	m.aboutDialog(c)
}

func (m *model) header(c ui.C, theme gfx.Theme) {
	if m.showTree && m.root != nil {
		m.treeHeader(c, theme)
	} else {
		m.homeHeader(c, theme)
	}
}

func (m *model) homeHeader(c ui.C, theme gfx.Theme) {
	ui.Row(c).Height(66).PadX(18).Gap(12).Items(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Text(c, "SlnViewer").FontSize(m.fs(18)).Weight(gfx.WeightSemibold).Ellipsis()
			ui.Text(c, "Recent solutions and the indexed library").FontSize(m.fs(11.5)).Muted().Ellipsis()
		})
	})
}

func (m *model) treeHeader(c ui.C, theme gfx.Theme) {
	ui.Row(c).Height(66).PadX(18).Gap(8).Items(ui.Center).Children(func() {
		ui.Column(c).Grow(1).Gap(3).Children(func() {
			ui.Text(c, m.root.Root.Name).FontSize(m.fs(18)).Weight(gfx.WeightSemibold).Ellipsis()
			ui.Text(c, m.path).FontSize(m.fs(11.5)).Muted().Ellipsis()
		})
		if ui.Button(c, "Expand all").Icon(ChevronsDown).IconOnly().Ghost().Tooltip("Expand all").Clicked() {
			m.setAllExpanded(true)
		}
		if ui.Button(c, "Collapse all").Icon(ChevronsUp).IconOnly().Ghost().Tooltip("Collapse all").Clicked() {
			m.setAllExpanded(false)
		}
		if ui.Button(c, "Reload").Outline().Small().Clicked() {
			m.reloadNow()
		}
	})
}

func (m *model) setAllExpanded(expanded bool) {
	if m.root == nil {
		return
	}
	var walk func(n *Node)
	walk = func(n *Node) {
		if n.Kind == KindFolder {
			n.Expanded = expanded
			if expanded {
				delete(m.collapsed, n.Key)
			} else {
				m.collapsed[n.Key] = true
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(m.root.Root)
	m.rebuildRows()
}

func (m *model) treeView(c ui.C) {
	theme := *c.Theme()

	ui.Row(c).Fill().Children(func() {
		ui.Column(c).Width(m.treeSplit.Pos).Children(func() {
			ui.Tree(c, &m.tree, len(m.rows), m.rowLabel, func(i int) {
				m.declareRow(c, i)
			}).Grow(1)

			if i, ok := m.tree.Toggled(); ok {
				m.toggle(i)
			}
			if i, ok := m.tree.Chosen(); ok {
				m.choose(i)
			}
		})
		ui.Splitter(c, &m.treeSplit).Mins(420, 300).Label("Resize the tree and files panes")
		ui.Column(c).Grow(1).Children(func() {
			m.filesPane(c, theme)
		})
	})
}

func (m *model) declareRow(c ui.C, i int) {
	if i < 0 || i >= len(m.rows) {
		return
	}
	r := m.rows[i]
	n := r.Node
	theme := *c.Theme()

	rowBox := ui.Row(c).FillWidth()
	if !n.Branch() {
		// components.Tree reserves 24px for the chevron on branch rows only;
		// reserve the same room on leaves so children line up to the right of
		// their folder instead of under it.
		rowBox = rowBox.PadLeft(24)
	}
	rowBox.Gap(8).Items(ui.Center).Children(func() {
		icon := Folder
		color := ayuBlue
		switch n.Kind {
		case KindProject:
			icon = FileCode
			color = typeColor(n.TypeLabel, theme)
		case KindFile:
			icon = FileCode
			color = theme.MutedForeground
		}
		ui.Icon(c, icon).Size(m.fs(15), m.fs(15)).Color(color)
		ui.Text(c, n.Name).FontSize(m.fs(14)).MaxWidthPercent(55).Ellipsis()
		if n.Path != "" {
			ui.Text(c, n.Path).FontSize(m.fs(12)).Muted().Grow(1).Ellipsis()
		} else {
			ui.Spacer(c)
		}
		if n.Kind == KindProject && n.TypeLabel != "" {
			tc := typeColor(n.TypeLabel, theme)
			ui.Text(c, n.TypeLabel).FontSize(m.fs(10.5)).Mono().PadX(6).PadY(1).Radius(4).
				Background(tc.WithAlpha(0.14)).Color(tc)
		}
	})
}

func (m *model) status(c ui.C, theme gfx.Theme) {
	ui.Row(c).Height(30).PadX(14).Gap(16).Items(ui.Center).Children(func() {
		if m.showTree && m.root != nil {
			if m.countsText != "" {
				ui.Text(c, m.countsText).FontSize(m.fs(11.5)).Muted()
			}

			dot, label := theme.MutedForeground, "not watching"
			if m.watchOn {
				dot, label = theme.Success, "watching"
				if m.missing {
					dot, label = theme.Danger, "file missing"
				}
			}
			ui.Row(c).Gap(6).Items(ui.Center).Children(func() {
				ui.Row(c).Size(7, 7).Radius(3.5).Background(dot)
				ui.Text(c, label).FontSize(m.fs(11.5)).Muted()
			})

			if m.updatedText != "" {
				ui.Text(c, "updated "+m.updatedText).FontSize(m.fs(11.5)).Muted()
			}

			ui.Spacer(c)
			if m.errText != "" {
				ui.Text(c, m.errText).FontSize(m.fs(11.5)).Color(theme.Danger).MaxWidthPercent(55).Ellipsis()
			} else {
				ui.Text(c, "Cmd+O open · Cmd+R reload · double-click opens project").FontSize(m.fs(11.5)).Muted()
			}
			return
		}

		ui.Text(c, fmt.Sprintf("%d recent · %d indexed", len(m.session.Recent), len(m.indexed))).
			FontSize(m.fs(11.5)).Muted()
		if m.indexing {
			ui.Spinner(c)
			ui.Text(c, "indexing…").FontSize(m.fs(11.5)).Muted()
		}
		ui.Spacer(c)
		if m.errText != "" {
			ui.Text(c, m.errText).FontSize(m.fs(11.5)).Color(theme.Danger).MaxWidthPercent(55).Ellipsis()
		} else {
			ui.Text(c, "Double-click to open · Cmd+O open file").FontSize(m.fs(11.5)).Muted()
		}
	})
}

func (m *model) chooseFile(c ui.C) {
	// Opening the native panel inside the paint blocks in a nested run loop
	// while the page keeps painting: any declaration made after it returns is
	// "after the page was laid out". Run it outside the paint instead.
	now := time.Now()
	if m.pickerOpen || now.Sub(m.pickerAt) < 500*time.Millisecond {
		return
	}
	m.pickerOpen = true
	m.pickerOpens++
	m.pickerAt = now

	c.After(func() {
		paths, err := app.OpenFiles(app.OpenFileOptions{
			Title:   "Open solution",
			Filters: []app.FileFilter{{Name: "Solutions", Pattern: "*.sln;*.slnx"}},
		})
		m.inv.Post(func() {
			m.pickerOpen = false
			m.pickerAt = time.Now()
			switch {
			case err == app.ErrCanceled:
			case err != nil:
				m.errText = err.Error()
			case len(paths) > 0:
				m.openPath(paths[0])
			}
		})
	})
}

// maximizeOnStart waits for the window to exist, then fills the screen's work area.
func (m *model) maximizeOnStart() {
	for i := 0; i < 100; i++ {
		if m.inv.Post(maximizeMainWindow) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func writePanic(where string, r any) {
	msg := fmt.Sprintf("%s: panic: %v\n\n%s\n", where, r, debug.Stack())
	path := "sln-viewer-go-panic.log"
	if home, err := os.UserHomeDir(); err == nil {
		path = filepath.Join(home, "SlnViewer-panic.log")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err == nil {
		_, _ = file.WriteString(msg)
		_ = file.Close()
	}
	fmt.Fprintln(os.Stderr, msg)
}

// maximizeMainWindow is a no-op unless a platform file replaces it.
var maximizeMainWindow = func() {}

func main() {
	defer func() {
		if r := recover(); r != nil {
			writePanic("main", r)
			panic(r)
		}
	}()

	printOnly := flag.Bool("print", false, "print the tree and exit")
	noWatch := flag.Bool("no-watch", false, "do not watch the solution file")
	flag.Parse()

	path := flag.Arg(0)

	if *printOnly {
		if path == "" {
			if found, ok := findSolution("."); ok {
				path = found
			}
		}
		if path == "" {
			fmt.Fprintln(os.Stderr, "no .sln or .slnx found")
			os.Exit(1)
		}
		tree, err := LoadTree(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printTree(tree)
		return
	}

	m := newModel()
	m.allowIndex = true
	m.watchOn = !*noWatch
	if os.Getenv("VIVA_HEADLESS") == "" && !platformMaximized() {
		go m.maximizeOnStart()
	}
	if path != "" {
		m.openPath(path)
	}

	if err := ui.Run(config(m), ui.PageConfig{View: m.page, Theme: &m.theme}); err != nil {
		log.Fatal(err)
	}
}
