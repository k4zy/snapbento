package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const maxItems = 500
const maxFile = 16 << 20
const maxJSON = 4 << 20

type entry struct {
	ID       string
	Path     string
	Error    string `json:",omitempty"`
	Provider bool   `json:",omitempty"`
}

type manifest struct {
	Scope    string
	Complete bool
	Items    []entry
	Problems []string `json:",omitempty"`
}

type source interface {
	names() ([]string, error)
	read(string, int) ([]byte, error)
}

func valid(s string) bool {
	return fs.ValidPath(s) && s != "." && utf8.ValidString(s) && !strings.ContainsAny(s, "\\:\x00") && len(s) <= 2048
}

func limited(r io.Reader, n int) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(r, int64(n+1)))
	if len(b) > n {
		return nil, errors.New("input exceeds byte limit")
	}
	return b, e
}

type local struct{ *os.Root }

func (l local) read(path string, n int) ([]byte, error) {
	if !valid(path) {
		return nil, errors.New("unsafe path")
	}
	info, err := l.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("missing or irregular file %q", path)
	}
	f, err := l.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return limited(f, n)
}

func (l local) names() ([]string, error) {
	var names []string
	err := fs.WalkDir(l.FS(), ".", func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("symlink %q", p)
		}
		if !d.IsDir() {
			names = append(names, p)
		}
		if len(names) > 2000 {
			return errors.New("too many input files")
		}
		return nil
	})
	return names, err
}

type tree map[string]string

func (t tree) names() ([]string, error) {
	var a []string
	for p := range t {
		a = append(a, p)
	}
	return a, nil
}

func (t tree) read(p string, n int) ([]byte, error) {
	oid, ok := t[p]
	if !ok {
		return nil, errors.New("missing git blob")
	}
	return git(n, "cat-file", "blob", oid)
}

func git(n int, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err = cmd.Start(); err != nil {
		return nil, err
	}
	b, err := limited(out, n)
	if err != nil {
		cancel()
	}
	if e := cmd.Wait(); err == nil {
		err = e
	}
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return b, nil
}

func gitTree(ref, dir string, merge bool) (tree, error) {
	return readGitTree(ref, dir, merge, false)
}

var errBaselineMissing = errors.New("baseline directory absent from git tree")

// Walk one literal component at a time. A missing child is meaningful only
// after Git successfully lists its parent and every ancestor is a tree.
func baselineTree(commit, dir string) (string, error) {
	oid := commit
	for _, name := range strings.Split(dir, "/") {
		b, err := git(maxJSON, "--literal-pathspecs", "ls-tree", "--full-tree", "-z", oid, "--", name)
		if err != nil {
			return "", err
		}
		if len(b) == 0 {
			return "", errBaselineMissing
		}
		meta, path, _ := strings.Cut(string(b), "\t")
		fields := strings.Fields(meta)
		if path != name+"\x00" || len(fields) != 3 || fields[0] != "040000" || fields[1] != "tree" {
			return "", fmt.Errorf("expected git directory at %q", name)
		}
		oid = fields[2]
	}
	return oid, nil
}

func readGitTree(ref, dir string, merge, allowMissing bool) (tree, error) {
	if !valid(dir) || !regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9._/-]*$`).MatchString(ref) || strings.Contains(ref, "..") {
		return nil, errors.New("expected a git ref and repository-relative directory")
	}
	b, e := git(128, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if e != nil {
		return nil, e
	}
	if merge {
		b, e = git(128, "merge-base", strings.TrimSpace(string(b)), "HEAD")
		if e != nil {
			return nil, e
		}
	}
	commit := strings.TrimSpace(string(b))
	target := commit + ":" + dir
	if allowMissing {
		target, e = baselineTree(commit, dir)
		if e != nil {
			return nil, e
		}
	}
	b, e = git(maxJSON, "ls-tree", "--full-tree", "-rz", target)
	if e != nil {
		return nil, e
	}
	t := tree{}
	for _, row := range bytes.Split(b, []byte{0}) {
		if len(row) == 0 {
			continue
		}
		meta, path, _ := strings.Cut(string(row), "\t")
		fields := strings.Fields(meta)
		if len(fields) != 3 || !strings.HasPrefix(fields[0], "100") || fields[1] != "blob" || !valid(path) || len(t) >= 2000 {
			return nil, errors.New("unsafe or oversized git tree")
		}
		t[path] = fields[2]
	}
	return t, nil
}

// Require exact directory entries even on case- or normalization-insensitive
// filesystems. Different names may also resolve to the same local inode.
// Git blobs may share an object ID for independent, pixel-identical files.
func (m *manifest) checkPaths(s source, names []string) {
	listed := make(map[string]bool, len(names))
	for _, name := range names {
		listed[name] = true
	}
	seen := map[string]int{}
	physical := make([]os.FileInfo, len(m.Items))
	for i := range m.Items {
		item := &m.Items[i]
		if item.Error != "" {
			continue
		}
		p := item.Path
		if !valid(p) {
			item.Error = "missing or unsafe image path: " + p
			continue
		}
		if j, ok := seen[p]; ok {
			item.Error = "duplicate image path"
			m.Items[j].Error = item.Error
			continue
		}
		seen[p] = i
		if l, ok := s.(local); ok {
			info, e := l.Lstat(p)
			if e != nil || !info.Mode().IsRegular() {
				item.Error = "missing or irregular image"
				continue
			}
			for j, prev := range physical[:i] {
				if prev != nil && os.SameFile(prev, info) {
					item.Error = "multiple paths reference one image"
					m.Items[j].Error = item.Error
					break
				}
			}
			physical[i] = info
		}
		// A differently spelled alias can still resolve through Lstat. Check
		// spelling after inode comparison so both conflicting rows are flagged.
		if !listed[p] && item.Error == "" {
			item.Error = "image path not in inventory: " + p
		}
	}
}

func load(s source) (manifest, error) {
	names, e := s.names()
	if e != nil {
		return manifest{}, e
	}
	m := manifest{Scope: "directory", Complete: true}
	for _, p := range names {
		if p == "manifest.json" {
			b, e := s.read(p, maxJSON)
			if e != nil {
				return m, e
			}
			m = manifest{}
			if e = json.Unmarshal(b, &m); e != nil {
				return m, e
			}
			if m.Scope == "" || len(m.Scope) > 256 || m.Items == nil || len(m.Items) > maxItems {
				return m, errors.New("invalid manifest")
			}
			m.checkPaths(s, names)
			return m, nil
		}
		if strings.HasSuffix(strings.ToLower(p), ".png") {
			m.Items = append(m.Items, entry{ID: p, Path: p})
		}
	}
	if len(m.Items) == 0 {
		return m, errors.New("empty PNG directory: use an explicit complete manifest for an empty snapshot")
	}
	for _, p := range names {
		if p == "render.json" || p == "list.json" {
			return m, errors.New("run android import first")
		}
	}
	return m, nil
}

// Only the explicit Git initialization path can produce this marker.
type missingBaseline struct{ tree }

func openInput(dir, ref string, merge bool) (source, func(), error) {
	return openBaseline(dir, ref, merge, false)
}

func openBaseline(dir, ref string, merge, allowMissing bool) (source, func(), error) {
	if allowMissing && ref == "" {
		return nil, nil, errors.New("--allow-missing-baseline requires -git")
	}
	if ref != "" {
		t, e := readGitTree(ref, dir, merge, allowMissing)
		if errors.Is(e, errBaselineMissing) {
			return missingBaseline{}, func() {}, nil
		}
		return t, func() {}, e
	}
	r, e := os.OpenRoot(filepath.Clean(dir))
	if e != nil {
		return nil, nil, e
	}
	return local{r}, func() { r.Close() }, nil
}
