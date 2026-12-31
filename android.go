package main

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type preview struct {
	MethodFqn, Name                  string
	PreviewParams, ParameterProvider map[string]any
}

type result struct {
	MethodFqn, PreviewID, ImagePath string
	Issues                          []struct{ Severity, Message string }
}

const listFailure = "list failed or empty (see list.json)"

type listing struct {
	Success     bool
	GlobalError string
	Previews    []preview
	Results     []result
}

var suffix = regexp.MustCompile(`_([0-9]+)\.png$`)

var targetPattern = regexp.MustCompile(`^(:[\w.-]+)+@[\w.-]+$`)

func validTarget(target string) bool {
	return len("android "+target) <= 256 && targetPattern.MatchString(target)
}

func android(dir, target string) error {
	if !validTarget(target) {
		return errors.New("expected :module@variant")
	}
	root, e := os.OpenRoot(dir)
	if e != nil {
		return e
	}
	defer root.Close()
	list, e := readListing(local{root}, "list.json")
	if e != nil {
		return e
	}
	render, e := readListing(local{root}, "render.json")
	if e != nil {
		return e
	}
	abs, e := filepath.Abs(dir)
	if e != nil {
		return e
	}
	m := normalize(target, abs, list, render)
	return saveCapture(dir, local{root}, m)
}

func readListing(src local, path string) (listing, error) {
	b, err := src.read(path, maxJSON)
	if err != nil {
		return listing{}, err
	}
	var l listing
	err = json.Unmarshal(b, &l)
	return l, err
}

func saveCapture(dir string, src local, m manifest) error {
	m.validateCapture(src)
	b, e := json.MarshalIndent(m, "", "  ")
	if e != nil {
		return e
	}
	if len(b) > maxJSON {
		return errors.New("manifest too large")
	}
	if e = write(filepath.Join(dir, "manifest.json"), b); e != nil {
		return e
	}
	if !m.Complete {
		return fmt.Errorf("incomplete capture: %v", m.Problems)
	}
	return nil
}

func (m *manifest) validateCapture(src local) {
	names, err := src.names()
	if err != nil {
		m.Complete = false
		m.Problems = append(m.Problems, err.Error())
		return
	}
	m.checkPaths(src, names)
	var limits budget
	for i := range m.Items {
		item := &m.Items[i]
		if item.Error == "" {
			if _, _, err := limits.decode(src, item.Path); err != nil {
				item.Error = err.Error()
			}
		}
		if item.Error != "" {
			m.Complete = false
			if len(m.Problems) < 30 {
				m.Problems = append(m.Problems, item.ID+": "+item.Error)
			}
		}
	}
}

// Android does not return annotation parameters with each result. Bind the
// entire sorted set to the method and use the opaque render ID within it.
func normalize(target, dir string, l, r listing) manifest {
	m := manifest{Scope: "android " + target, Complete: true, Items: []entry{}}
	fail := func(msg string) {
		m.Complete = false
		if len(m.Problems) < 30 {
			m.Problems = append(m.Problems, msg)
		}
	}
	// Android diagnostic text may contain build secrets. Keep it in raw files only.
	if !l.Success || l.GlobalError != "" || len(l.Previews) == 0 {
		fail(listFailure)
	}
	if !r.Success || r.GlobalError != "" || len(r.Results) == 0 {
		fail("render failed or empty (see render.json)")
	}
	if len(l.Previews) > maxItems || len(r.Results) > maxItems {
		fail("too many previews")
		return m
	}
	conditions := map[string][]string{}
	providers := map[string]bool{}
	for _, p := range l.Previews {
		f := p.MethodFqn
		b, _ := json.Marshal(p)
		if f == "" || slices.Contains(conditions[f], string(b)) {
			fail("ambiguous listing: " + f)
		}
		conditions[f] = append(conditions[f], string(b))
		if p.ParameterProvider != nil {
			providers[f] = true
		}
	}
	signatures := map[string]string{}
	groups := map[string]map[string]map[int]bool{}
	for f, c := range conditions {
		slices.Sort(c)
		signatures[f] = fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join(c, "\n"))))
		groups[f] = map[string]map[int]bool{}
	}

	for _, x := range r.Results {
		f, id := x.MethodFqn, x.PreviewID
		if groups[f] == nil || !(id == f || strings.HasPrefix(id, f+"_")) || id == "" {
			fail("unlisted or invalid result: " + id)
			continue
		}
		item := entry{ID: id + " · " + signatures[f], Provider: providers[f]}
		path := x.ImagePath
		if filepath.IsAbs(path) {
			path, _ = filepath.Rel(dir, path)
		}
		path = filepath.ToSlash(path)
		match := suffix.FindStringSubmatch(path)
		if match == nil || !valid(path) || !strings.HasPrefix(path, "images/") {
			item.Error = "missing or unsafe image path"
		} else {
			idx, e := strconv.Atoi(match[1])
			if groups[f][id] == nil {
				groups[f][id] = map[int]bool{}
			}
			indices := groups[f][id]
			if e != nil || idx >= maxItems || indices[idx] || (!providers[f] && idx != 0) {
				item.Error = "ambiguous provider index"
			}
			indices[idx] = true
			item.ID = fmt.Sprintf("%s [%d] · %s", id, idx, signatures[f])
			item.Path = path
		}
		for _, issue := range x.Issues {
			if strings.EqualFold(issue.Severity, "ERROR") {
				item.Error = "render error (see render.json)"
			}
		}
		if item.Error != "" {
			fail(f + ": " + item.Error)
		}
		m.Items = append(m.Items, item)
	}
	for f, g := range groups {
		if len(g) != len(conditions[f]) {
			fail("missing or ambiguous conditions: " + f)
		}
		for id, indices := range g {
			for i := range len(indices) {
				if !indices[i] {
					fail("provider index gap: " + id)
					break
				}
			}
		}
	}
	slices.SortFunc(m.Items, func(a, b entry) int { return strings.Compare(a.ID, b.ID) })
	slices.Sort(m.Problems)
	return m
}
