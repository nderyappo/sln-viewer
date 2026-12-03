package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Watching the selected project's folders: every loaded directory is read
// again on a timer, and a change refreshes just that directory, keeping the
// expansion state and selection of the rest of the tree.

func (m *model) startFileWatcher() {
	m.fileWatchGen++
	if m.fileWatchStop != nil {
		close(m.fileWatchStop)
		m.fileWatchStop = nil
	}
	if m.fileDir == "" {
		return
	}

	m.publishFileWatchDirs()
	gen := m.fileWatchGen
	stop := make(chan struct{})
	m.fileWatchStop = stop
	go func() {
		defer func() {
			if r := recover(); r != nil {
				writePanic("file watcher", r)
			}
		}()
		m.fileWatchLoop(gen, stop)
	}()
}

func (m *model) stopFileWatcher() {
	m.fileWatchGen++
	if m.fileWatchStop != nil {
		close(m.fileWatchStop)
		m.fileWatchStop = nil
	}
	m.fileWatchMu.Lock()
	m.fileWatchDirs = nil
	m.fileWatchMu.Unlock()
}

func (m *model) publishFileWatchDirs() {
	if m.fileDir == "" {
		return
	}
	dirs := []string{m.fileDir}
	var walk func(nodes []*FileNode)
	walk = func(nodes []*FileNode) {
		for _, node := range nodes {
			if node.Dir && node.Loaded {
				dirs = append(dirs, node.Path)
				walk(node.Children)
			}
		}
	}
	walk(m.fileRoots)

	m.fileWatchMu.Lock()
	m.fileWatchDirs = dirs
	m.fileWatchMu.Unlock()
}

func (m *model) fileWatchDirSnapshot() []string {
	m.fileWatchMu.Lock()
	defer m.fileWatchMu.Unlock()
	return append([]string(nil), m.fileWatchDirs...)
}

func (m *model) fileWatchLoop(gen int, stop <-chan struct{}) {
	signatures := make(map[string]string)
	for _, dir := range m.fileWatchDirSnapshot() {
		signatures[dir] = dirFingerprint(dir)
	}

	ticker := time.NewTicker(450 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}

		dirs := m.fileWatchDirSnapshot()
		changed := make([]string, 0, len(dirs))
		live := make(map[string]struct{}, len(dirs))
		for _, dir := range dirs {
			live[dir] = struct{}{}
			signature := dirFingerprint(dir)
			if previous, ok := signatures[dir]; !ok || previous != signature {
				changed = append(changed, dir)
			}
			signatures[dir] = signature
		}
		for dir := range signatures {
			if _, ok := live[dir]; !ok {
				delete(signatures, dir)
			}
		}
		if len(changed) == 0 {
			continue
		}

		m.inv.Post(func() {
			if gen != m.fileWatchGen {
				return
			}
			for _, dir := range changed {
				m.refreshFileDir(dir)
			}
		})
	}
}

// dirFingerprint summarizes a directory listing: names, kinds, sizes and
// modification times. Hidden entries (bin, obj, .DS_Store) do not take part.
func dirFingerprint(dir string) string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "!" + err.Error()
	}
	var builder strings.Builder
	for _, entry := range entries {
		if skipFileEntry(entry.Name(), entry.IsDir()) {
			continue
		}
		var size int64
		var modified int64
		if info, err := entry.Info(); err == nil {
			size = info.Size()
			modified = info.ModTime().UnixNano()
		}
		fmt.Fprintf(&builder, "%s|%t|%d|%d\n", entry.Name(), entry.IsDir(), size, modified)
	}
	return builder.String()
}

func (m *model) refreshFileDir(dir string) {
	if dir == m.fileDir {
		// The .fsproj may have a new compile order; read it before the folder
		// listing is merged so the root and expanded folders are sorted.
		m.reloadFileOrder()
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if dir == m.fileDir {
			m.fileErr = err.Error()
		}
		return
	}

	if dir == m.fileDir {
		m.fileRoots = m.mergeFileNodes(dir, entries, m.fileRoots)
		m.sortLoadedFileNodes(m.fileRoots)
		m.fileErr = ""
	} else {
		node := findFileNode(m.fileRoots, dir)
		if node == nil || !node.Dir {
			return
		}
		node.Children = m.mergeFileNodes(dir, entries, node.Children)
		node.Loaded = true
	}

	if m.fileSelected != "" && findFileNode(m.fileRoots, m.fileSelected) == nil {
		m.fileSelected = ""
	}
	m.rebuildFileRows()
	m.publishFileWatchDirs()
}
