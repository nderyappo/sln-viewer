package main

import (
	"path/filepath"
	"time"

	"github.com/vivaui/viva/ui"
)

// A Tab is one open solution (or the pinned Home screen). The model's solution
// fields are the active tab's view; switching tabs copies them back and forth,
// so the tree, selection, scroll state and file pane survive a switch.

type TabKind uint8

const (
	TabHome TabKind = iota
	TabSolution
)

type Tab struct {
	id   int
	kind TabKind
	path string

	tree        *Tree
	rows        []row
	collapsed   map[string]bool
	selectedKey string
	treeState   ui.TreeState

	countsText  string
	updatedText string
	errText     string
	missing     bool

	lastChosenKey string
	lastChosenAt  time.Time

	fileTree        ui.TreeState
	fileRoots       []*FileNode
	fileRows        []FileRow
	fileProject     string
	fileDir         string
	fileProjectPath string
	fileErr         string
	fileSelected    string
	fileNextID      int
	lastFileKey     string
	lastFileAt      time.Time
}

func (m *model) newTab(kind TabKind, path string, tree *Tree) *Tab {
	tab := &Tab{
		id:        m.nextTabID,
		kind:      kind,
		path:      path,
		tree:      tree,
		collapsed: make(map[string]bool),
	}
	m.nextTabID++

	tab.treeState.Node = m.nodeAt
	tab.treeState.Key = m.rowKey
	tab.treeState.Label = m.rowLabel
	tab.treeState.SelectedColor = m.theme.Selection
	tab.fileTree.Node = m.fileNodeAt
	tab.fileTree.Key = m.fileRowKey
	tab.fileTree.Label = m.fileRowLabel
	tab.fileTree.SelectedColor = m.theme.Selection
	return tab
}

func (m *model) saveActiveTab() {
	if m.active <= 0 || m.active >= len(m.tabs) {
		return
	}
	tab := m.tabs[m.active]
	tab.path = m.path
	tab.tree = m.root
	tab.rows = m.rows
	tab.collapsed = m.collapsed
	tab.selectedKey = m.selectedKey
	tab.treeState = m.tree
	tab.countsText = m.countsText
	tab.updatedText = m.updatedText
	tab.errText = m.errText
	tab.missing = m.missing
	tab.lastChosenKey = m.lastChosenKey
	tab.lastChosenAt = m.lastChosenAt
	tab.fileTree = m.fileTree
	tab.fileRoots = m.fileRoots
	tab.fileRows = m.fileRows
	tab.fileProject = m.fileProject
	tab.fileDir = m.fileDir
	tab.fileProjectPath = m.fileProjectPath
	tab.fileErr = m.fileErr
	tab.fileSelected = m.fileSelected
	tab.fileNextID = m.fileNextID
	tab.lastFileKey = m.lastFileKey
	tab.lastFileAt = m.lastFileAt
}

func (m *model) applyTab(tab *Tab) {
	m.showTree = tab.kind == TabSolution
	m.path = tab.path
	m.root = tab.tree
	m.rows = tab.rows
	m.collapsed = tab.collapsed
	m.selectedKey = tab.selectedKey
	m.tree = tab.treeState
	m.countsText = tab.countsText
	m.updatedText = tab.updatedText
	m.errText = tab.errText
	m.missing = tab.missing
	m.lastChosenKey = tab.lastChosenKey
	m.lastChosenAt = tab.lastChosenAt
	m.fileTree = tab.fileTree
	m.fileRoots = tab.fileRoots
	m.fileRows = tab.fileRows
	m.fileProject = tab.fileProject
	m.fileDir = tab.fileDir
	m.fileProjectPath = tab.fileProjectPath
	m.fileErr = tab.fileErr
	m.fileSelected = tab.fileSelected
	m.fileNextID = tab.fileNextID
	m.lastFileKey = tab.lastFileKey
	m.lastFileAt = tab.lastFileAt

	// A project file can change while its tab is in the background; restore
	// the order and the rows from the current .fsproj before the next paint.
	m.reloadFileOrder()
	if m.fileRoots != nil {
		m.sortLoadedFileNodes(m.fileRoots)
		m.rebuildFileRows()
	}

	if m.showTree && tab.rows == nil {
		m.rebuildRows()
		m.updateSummary()
	}
}

// activateTab makes tab i current. The previous tab is saved first, and its
// watchers stop; only the active tab is watched.
func (m *model) activateTab(i int) {
	if i < 0 || i >= len(m.tabs) || i == m.active {
		return
	}
	if m.active > 0 {
		m.saveActiveTab()
		m.stopWatcher()
		m.stopFileWatcher()
	}
	m.active = i
	tab := m.tabs[i]
	m.applyTab(tab)
	if m.showTree {
		m.startWatcher()
		if m.fileDir != "" {
			m.publishFileWatchDirs()
			m.startFileWatcher()
		}
	}
	m.saveSession()
}

func (m *model) findTab(path string) int {
	want := filepath.Clean(path)
	for i, tab := range m.tabs {
		if tab.kind == TabSolution && filepath.Clean(tab.path) == want {
			return i
		}
	}
	return -1
}

func (m *model) closeTab(i int) {
	if i <= 0 || i >= len(m.tabs) {
		return
	}
	wasActive := i == m.active
	if wasActive {
		m.saveActiveTab()
		m.stopWatcher()
		m.stopFileWatcher()
	}
	m.tabs = append(m.tabs[:i], m.tabs[i+1:]...)
	if i < m.active {
		m.active--
	}
	if wasActive {
		if m.active >= len(m.tabs) {
			m.active = len(m.tabs) - 1
		}
		tab := m.tabs[m.active]
		m.applyTab(tab)
		if m.showTree {
			m.startWatcher()
			if m.fileDir != "" {
				m.publishFileWatchDirs()
				m.startFileWatcher()
			}
		}
	}
	m.saveSession()
}
