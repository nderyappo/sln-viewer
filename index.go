package main

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// The indexer walks the folders from Settings and collects .sln/.slnx files,
// handing them to the window in batches and writing the result to
// ~/Library/Application Support/sln-tree/index.json.

var skippedIndexDirs = map[string]bool{
	"node_modules": true,
	"bin":          true,
	"obj":          true,
	"target":       true,
	"dist":         true,
	"build":        true,
	"packages":     true,
	"TestResults":  true,
	"Library":      true,
	"Applications": true,
	"System":       true,
	"private":      true,
	"Volumes":      true,
	"cores":        true,
}

func skipIndexDir(name string) bool {
	return strings.HasPrefix(name, ".") || skippedIndexDirs[name]
}

func stopped(stop <-chan struct{}) bool {
	select {
	case <-stop:
		return true
	default:
		return false
	}
}

func (m *model) startIndexing() {
	m.stopIndexing()

	folders := splitFolders(m.settings.SearchFolders)
	if len(folders) == 0 {
		m.indexCurrent = ""
		m.indexFound = 0
		m.indexed = m.indexed[:0]
		m.rebuildIndexedView()
		return
	}

	m.indexGen++
	gen := m.indexGen
	stop := make(chan struct{})
	m.indexStop = stop
	m.indexing = true
	m.indexFound = 0
	m.indexCurrent = ""
	m.indexed = m.indexed[:0]
	m.rebuildIndexedView()

	go func() {
		defer func() {
			if r := recover(); r != nil {
				writePanic("indexer", r)
			}
		}()
		m.scanIndex(folders, gen, stop)
	}()
}

func (m *model) stopIndexing() {
	m.indexGen++
	if m.indexStop != nil {
		close(m.indexStop)
		m.indexStop = nil
	}
	m.indexing = false
}

func (m *model) scanIndex(folders []string, gen int, stop <-chan struct{}) {
	seen := make(map[string]struct{})
	var batch []IndexEntry
	lastFlush := time.Now()

	post := func(fn func()) {
		m.inv.Post(func() {
			if gen != m.indexGen {
				return
			}
			fn()
		})
	}
	flush := func() {
		if len(batch) == 0 {
			return
		}
		files := batch
		batch = nil
		lastFlush = time.Now()
		post(func() { m.appendIndexed(files) })
	}

	for _, root := range folders {
		if stopped(stop) {
			return
		}
		current := root
		post(func() { m.indexCurrent = current })

		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if stopped(stop) {
				return filepath.SkipAll
			}
			if d.IsDir() {
				if path != root && skipIndexDir(d.Name()) {
					return filepath.SkipDir
				}
				if time.Since(lastFlush) > 150*time.Millisecond {
					flush()
				}
				return nil
			}
			if !d.Type().IsRegular() || !isSolutionPath(path) {
				return nil
			}
			key := strings.ToLower(path)
			if _, ok := seen[key]; ok {
				return nil
			}
			seen[key] = struct{}{}
			batch = append(batch, IndexEntry{Path: path})
			if len(batch) >= 25 {
				flush()
			}
			return nil
		})
	}

	flush()
	post(func() { m.finishIndexing(folders) })
}

func (m *model) appendIndexed(files []IndexEntry) {
	m.indexed = append(m.indexed, files...)
	m.indexFound = len(m.indexed)
	m.rebuildIndexedView()
}

func (m *model) finishIndexing(folders []string) {
	sort.SliceStable(m.indexed, func(i, j int) bool {
		a, b := strings.ToLower(filepath.Base(m.indexed[i].Path)), strings.ToLower(filepath.Base(m.indexed[j].Path))
		if a != b {
			return a < b
		}
		return strings.ToLower(m.indexed[i].Path) < strings.ToLower(m.indexed[j].Path)
	})

	unique := m.indexed[:0]
	previous := ""
	for _, entry := range m.indexed {
		key := strings.ToLower(entry.Path)
		if key == previous {
			continue
		}
		previous = key
		unique = append(unique, entry)
	}
	m.indexed = unique

	m.indexing = false
	m.indexCurrent = ""
	m.indexFound = len(m.indexed)
	m.rebuildIndexedView()
	if err := saveIndex(m.dataDir, folders, m.indexed); err != nil {
		m.errText = err.Error()
	}
}

func (m *model) rebuildIndexedView() {
	m.filtered = m.filtered[:0]
	query := strings.ToLower(strings.TrimSpace(m.indexFilter))
	for i, entry := range m.indexed {
		if query == "" || strings.Contains(strings.ToLower(entry.Path), query) {
			m.filtered = append(m.filtered, i)
		}
	}
}
