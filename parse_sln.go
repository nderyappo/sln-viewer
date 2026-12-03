package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const slnSolutionFolderGUID = "2150E333-8FDC-42A3-9474-1A3956D46DE8"

type slnCreated struct {
	node   *Node
	key    string
	folder bool
}

func parseSln(path string) (*Tree, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read %q: %w", path, err)
	}
	defer f.Close()

	t := newTree(path)
	created := make([]slnCreated, 0, 32)
	nested := make(map[string]string, 32)
	inNested := false
	firstLine := true

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if firstLine {
			line = strings.TrimPrefix(line, "\ufeff")
			firstLine = false
		}

		switch {
		case strings.HasPrefix(line, `Project("`):
			name, rel, typeGUID, guid, ok := parseSlnProjectLine(line)
			if !ok {
				continue
			}
			key := normalizeGUID(guid)
			if key == "" {
				continue
			}
			if _, exists := t.byKey[key]; exists {
				continue
			}

			isFolder := isSolutionFolderType(typeGUID)
			rel = normalizePath(rel)
			if rel != "" && filepath.IsAbs(rel) {
				if r, relErr := filepath.Rel(t.Dir, rel); relErr == nil {
					rel = filepath.ToSlash(r)
				}
			}

			var n *Node
			if isFolder {
				n = t.add(KindFolder, strings.TrimSpace(name), "", "Folder", key, nil)
				t.Folders++
			} else {
				display := strings.TrimSpace(name)
				if display == "" {
					display = projectNameFromPath(rel)
				}
				n = t.add(KindProject, display, rel, typeLabelForGUID(typeGUID, rel), key, nil)
				t.Projects++
			}
			t.byKey[key] = n
			created = append(created, slnCreated{node: n, key: key, folder: isFolder})

		case strings.HasPrefix(line, "GlobalSection(NestedProjects)"):
			inNested = true

		case inNested && strings.HasPrefix(line, "EndGlobalSection"):
			inNested = false

		case inNested:
			if eq := strings.Index(line, "="); eq > 0 {
				child := normalizeGUID(strings.TrimSpace(line[:eq]))
				parent := normalizeGUID(strings.TrimSpace(line[eq+1:]))
				if child != "" && parent != "" {
					nested[child] = parent
				}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("cannot read %q: %w", path, err)
	}

	if len(created) == 0 {
		return nil, fmt.Errorf("%s: no projects found", path)
	}

	for _, c := range created {
		parent := t.Root
		if parentKey, ok := nested[c.key]; ok {
			if p, found := t.byKey[parentKey]; found && p.Kind == KindFolder && !isAncestorOf(c.node, p) {
				parent = p
			}
		}
		c.node.Parent = parent
		parent.Children = append(parent.Children, c.node)
	}

	t.sort()
	return t, nil
}

func parseSlnProjectLine(line string) (name, rel, typeGUID, guid string, ok bool) {
	const prefix = `Project("`
	const separator = `") = "`

	rest := line[len(prefix):]
	sep := strings.Index(rest, separator)
	if sep < 0 {
		return
	}
	typeGUID = rest[:sep]
	body := rest[sep+len(separator):]

	nameEnd := strings.Index(body, `", "`)
	if nameEnd < 0 {
		return
	}
	name = body[:nameEnd]

	tail := body[nameEnd+len(`", "`):]
	last := strings.LastIndex(tail, `", "`)
	if last < 0 {
		return
	}
	rel = tail[:last]
	guid = strings.Trim(tail[last+len(`", "`):], `"`)
	ok = true
	return
}

func isSolutionFolderType(typeGUID string) bool {
	g := strings.Trim(strings.TrimSpace(typeGUID), `"{} `)
	return strings.EqualFold(g, slnSolutionFolderGUID) ||
		strings.EqualFold(g, "66A26720-8FB5-11D2-AA7E-00C04F688DDE")
}

func typeLabelForGUID(typeGUID, path string) string {
	g := strings.Trim(strings.TrimSpace(typeGUID), `"{} `)
	switch {
	case strings.EqualFold(g, "FAE04EC0-301F-11D3-BF4B-00C04F79EFBC"):
		return "C#"
	case strings.EqualFold(g, "9A19103F-16F7-4668-BE54-9A1E7A4F7556"):
		return "C# SDK"
	case strings.EqualFold(g, "8BC9CEB8-8B4A-11D0-8D11-00A0C91BC942"):
		return "C++"
	case strings.EqualFold(g, "F2A71F9B-5D33-465A-A702-920D77279786"):
		return "F#"
	case strings.EqualFold(g, "F184B08F-C81C-45F6-A57F-5ABD9991F28F"):
		return "VB"
	case strings.EqualFold(g, "13B669BE-BB05-4DDF-9536-439F39A36129"):
		return "SQL"
	case strings.EqualFold(g, "E53339B2-1760-4266-BCC7-CA923CBCF16C"):
		return "Docker"
	case strings.EqualFold(g, "D954291E-2A0B-460D-AE68-AE4B90F3F4E0"):
		return "Shared"
	}
	return typeLabelForPath(path)
}

func normalizeGUID(raw string) string {
	return strings.ToUpper(strings.Trim(strings.TrimSpace(raw), `"{} `))
}
