package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type slnxSolution struct {
	XMLName  xml.Name     `xml:"Solution"`
	Folders  []slnxFolder `xml:"Folder"`
	Projects []slnxItem   `xml:"Project"`
	Files    []slnxItem   `xml:"File"`
}

type slnxFolder struct {
	Name     string       `xml:"Name,attr"`
	Folders  []slnxFolder `xml:"Folder"`
	Projects []slnxItem   `xml:"Project"`
	Files    []slnxItem   `xml:"File"`
}

type slnxItem struct {
	Path string `xml:"Path,attr"`
}

func parseSlnx(path string) (*Tree, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read %q: %w", path, err)
	}
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	var doc slnxSolution
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("cannot parse %q: %w", path, err)
	}

	t := newTree(path)
	t.walkSlnx(t.Root, doc.Folders, doc.Projects, doc.Files)

	if t.Projects == 0 {
		return nil, fmt.Errorf("%s: no projects found", path)
	}
	t.sort()
	return t, nil
}

func (t *Tree) walkSlnx(parent *Node, folders []slnxFolder, projects, files []slnxItem) {
	for i := range folders {
		sub := t.ensureSlnxFolder(parent, folders[i].Name)
		t.walkSlnx(sub, folders[i].Folders, folders[i].Projects, folders[i].Files)
	}
	for _, p := range projects {
		t.addSlnxProject(parent, p.Path)
	}
	for _, f := range files {
		t.addSlnxFile(parent, f.Path)
	}
}

func (t *Tree) ensureSlnxFolder(parent *Node, rawName string) *Node {
	name := strings.Trim(normalizePath(rawName), "/")
	if name == "" {
		return parent
	}

	cur := parent
	for _, seg := range strings.Split(name, "/") {
		seg = strings.TrimSpace(seg)
		if seg == "" {
			continue
		}
		var found *Node
		for _, c := range cur.Children {
			if c.Kind == KindFolder && strings.EqualFold(c.Name, seg) {
				found = c
				break
			}
		}
		if found == nil {
			key := cur.Key + "/" + seg
			found = t.add(KindFolder, seg, "", "Folder", key, cur)
			t.Folders++
		}
		cur = found
	}
	return cur
}

func (t *Tree) addSlnxProject(parent *Node, rawPath string) {
	rel := normalizePath(rawPath)
	if rel == "" {
		return
	}
	key := "project:" + rel
	if _, exists := t.byKey[key]; exists {
		return
	}
	n := t.add(KindProject, projectNameFromPath(rel), rel, typeLabelForPath(rel), key, parent)
	t.byKey[key] = n
	t.Projects++
}

func (t *Tree) addSlnxFile(parent *Node, rawPath string) {
	rel := normalizePath(rawPath)
	if rel == "" {
		return
	}
	key := "file:" + rel
	if _, exists := t.byKey[key]; exists {
		return
	}
	n := t.add(KindFile, filepath.Base(rel), rel, "File", key, parent)
	t.byKey[key] = n
	t.Files++
}
