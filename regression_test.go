package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

func TestGitFromSubdirectory(t *testing.T) {
	setup(t)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	gitCmd := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatal(err, string(out))
		}
	}
	gitCmd("init", "-q", "-b", "topic")
	check(t, os.Mkdir("a/sub", 0755))
	check(t, os.Mkdir("sub", 0755))
	fixture(t, "a/sub/test.png", 1, 1, 1)
	fixture(t, "a/test.png", 1, 1, 2)
	fixture(t, "a/removed.png", 1, 1, 2)
	fixture(t, "b/test.png", 1, 1, 1)
	gitCmd("add", "a")
	gitCmd("-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "-qm", "fixture")
	for _, mode := range []string{"direct", "merge"} {
		t.Run(mode, func(t *testing.T) {
			args := []string{"compare", "-git", "HEAD"}
			if mode == "merge" {
				args = append(args, "-merge-base")
			}
			check(t, run(append(args, "-out", mode, "a", "b")))
			want := results(t, mode)
			if want.Counts != (counts{Changed: 1, Deleted: 2}) {
				t.Fatal(want.Counts)
			}
			t.Chdir("sub")
			check(t, run(append(args, "-out", mode, "a", "../b")))
			if got := results(t, mode); !reflect.DeepEqual(got, want) {
				t.Fatalf("subdirectory changed result: %+v", got)
			}
		})
	}
}

func putJSON(t *testing.T, path string, v any) {
	t.Helper()
	b, err := json.Marshal(v)
	check(t, err)
	check(t, write(path, b))
}

func TestInvalidCapture(t *testing.T) {
	for _, kind := range []string{"missing", "corrupt", "alias", "hardlink", "symlink", "oversized"} {
		t.Run(kind, func(t *testing.T) {
			setup(t)
			check(t, os.Mkdir("a/images", 0755))
			first := "images/F_0.png"
			second := "images/G_0.png"
			fixture(t, "a/"+first, 2, 3, 7)
			switch kind {
			case "missing":
			case "corrupt":
				check(t, write("a/"+second, []byte("invalid PNG")))
			case "alias":
				second = "images/f_0.png"
			case "hardlink":
				check(t, os.Link("a/"+first, "a/"+second))
			case "symlink":
				check(t, os.Symlink("F_0.png", "a/"+second))
			case "oversized":
				fixture(t, "a/"+second, 8193, 1, 7)
			}
			putJSON(t, "a/list.json", listing{Success: true, Previews: []preview{{MethodFqn: "demo.F"}, {MethodFqn: "demo.G"}}})
			putJSON(t, "a/render.json", listing{Success: true, Results: []result{{MethodFqn: "demo.F", PreviewID: "demo.F", ImagePath: first}, {MethodFqn: "demo.G", PreviewID: "demo.G", ImagePath: second}}})
			if run([]string{"android", ":ui@debug", "a"}) == nil {
				t.Fatal("accepted invalid image")
			}
			var m manifest
			b, err := os.ReadFile("a/manifest.json")
			check(t, err)
			check(t, json.Unmarshal(b, &m))
			if m.Complete || len(m.Problems) == 0 {
				t.Fatal("expected incomplete capture")
			}
		})
	}
}

func TestManifestImageAliases(t *testing.T) {
	for _, path := range []string{"F.png", "f.png", "alias.png"} {
		t.Run(path, func(t *testing.T) {
			setup(t)
			fixture(t, "a/F.png", 2, 3, 7)
			if path == "alias.png" {
				check(t, os.Link("a/F.png", "a/alias.png"))
			}
			putJSON(t, "a/manifest.json", manifest{Scope: "dir", Complete: true, Items: []entry{{ID: "F", Path: "F.png"}, {ID: "G", Path: path}}})
			fixture(t, "b/other.png", 2, 3, 7)
			putJSON(t, "b/manifest.json", manifest{Scope: "dir", Complete: true, Items: []entry{{ID: "other", Path: "other.png"}}})
			if run([]string{"compare", "b", "a"}) == nil {
				t.Fatal("image alias counted as two successful previews")
			}
			if c := results(t, "review").Counts; c.Deleted != 0 || c.New != 0 || c.Error != 3 {
				t.Fatal(c)
			}
		})
	}
}

// The same render output is valid on a case-sensitive volume and
// ambiguous on a case-insensitive one. Exercise the host's actual semantics.
func TestCaseSensitivePreviews(t *testing.T) {
	setup(t)
	check(t, os.Mkdir("a/images", 0755))
	first, second := "images/Card_0.png", "images/card_0.png"
	fixture(t, "a/"+first, 2, 2, 1)
	_, err := os.Stat("a/" + second)
	distinct := os.IsNotExist(err)
	if distinct {
		fixture(t, "a/"+second, 2, 2, 1)
	} else {
		check(t, err)
	}
	putJSON(t, "a/list.json", listing{Success: true, Previews: []preview{{MethodFqn: "demo.Card"}, {MethodFqn: "demo.card"}}})
	putJSON(t, "a/render.json", listing{Success: true, Results: []result{{MethodFqn: "demo.Card", PreviewID: "demo.Card", ImagePath: first}, {MethodFqn: "demo.card", PreviewID: "demo.card", ImagePath: second}}})
	err = run([]string{"android", ":ui@debug", "a"})
	if (err == nil) != distinct {
		t.Fatalf("distinct=%v, import=%v", distinct, err)
	}
	m := manifest{Scope: "android :ui@debug", Complete: true, Items: []entry{{ID: "demo.Card", Path: first}, {ID: "demo.card", Path: second}}}
	check(t, os.Mkdir("b/images", 0755))
	fixture(t, "b/"+first, 2, 2, 1)
	if distinct {
		fixture(t, "b/"+second, 2, 2, 1)
	}
	putJSON(t, "b/manifest.json", m)
	err = run([]string{"compare", "b", "b"})
	got := results(t, "review").Counts
	if distinct {
		check(t, err)
		if got != (counts{Unchanged: 2}) {
			t.Fatal(got)
		}
	} else if err == nil || got != (counts{Error: 2}) {
		t.Fatal(got)
	}
}

func TestAggregateBudgetStopsReads(t *testing.T) {
	setup(t)
	fixture(t, "a/test.png", 1, 1, 1)
	src, closeSrc, err := openInput("a", "", false)
	check(t, err)
	defer closeSrc()
	for _, b := range []budget{{bytes: 48 << 20}, {pixels: 250e6}} {
		if _, _, err := b.decode(src, "test.png"); err == nil {
			t.Fatal("accepted over-budget input")
		}
		if _, _, err := b.decode(src, "missing.png"); err == nil || !strings.Contains(err.Error(), "exhausted") {
			t.Fatal("read after budget exhaustion", err)
		}
	}
}
