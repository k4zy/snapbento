package main

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func check(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}

func fixture(t *testing.T, p string, w, h int, v uint8) {
	t.Helper()
	im := image.NewNRGBA(image.Rect(0, 0, w, h))
	im.SetNRGBA(0, 0, color.NRGBA{v, 0, 0, 255})
	var b bytes.Buffer
	check(t, png.Encode(&b, im))
	check(t, write(p, b.Bytes()))
}

func setup(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	for _, d := range []string{"a", "b"} {
		check(t, os.Mkdir(d, 0755))
	}
}

func results(t *testing.T, dir string) report {
	t.Helper()
	b, e := os.ReadFile(dir + "/results.json")
	check(t, e)
	var r report
	check(t, json.Unmarshal(b, &r))
	return r
}

func TestReview(t *testing.T) {
	setup(t)
	for _, d := range []string{"a", "b"} {
		fixture(t, d+"/same.png", 2, 2, 1)
		fixture(t, d+"/"+d+".png", 1, 1, 0)
	}
	fixture(t, "a/test.png", 2, 3, 0)
	fixture(t, "b/test.png", 3, 2, 10)
	args := []string{"compare", "-title", "<script>evil()</script>", "a", "b"}
	check(t, run(args))
	if run(args) == nil {
		t.Fatal("overwrote report")
	}
	r := results(t, "review")
	if r.Counts != (counts{1, 1, 1, 1, 0}) || !r.Cards[0].Resized || r.Cards[0].Changed != 5 || r.Cards[0].Total != 8 || r.Cards[0].Percent != 62.5 {
		t.Fatal(r)
	}
	for _, p := range []string{"index.html", "pr.html"} {
		b, e := os.ReadFile("review/" + p)
		check(t, e)
		if bytes.Contains(b, []byte("<script>evil")) || !bytes.Contains(b, []byte("data:image/png;base64,")) || bytes.Contains(b, []byte("ZgotmplZ")) {
			t.Fatal("unsafe or missing image")
		}
	}
}

func TestIncomplete(t *testing.T) {
	for _, bad := range []string{"../a/test.png", "/tmp/test.png", "broken.png", "missing.png", "link.png"} {
		t.Run(bad, func(t *testing.T) {
			setup(t)
			fixture(t, "a/test.png", 2, 2, 0)
			check(t, write("b/broken.png", []byte("broken")))
			if bad == "link.png" {
				check(t, os.Symlink("../a/test.png", "b/link.png"))
			}
			m := manifest{Scope: "directory", Complete: true, Items: []entry{{ID: "extra", Path: bad}}}
			b, _ := json.Marshal(m)
			check(t, write("b/manifest.json", b))
			if run([]string{"compare", "a", "b"}) == nil {
				t.Fatal("accepted bad input")
			}
			if bad != "link.png" && results(t, "review").Counts != (counts{Error: 2}) {
				t.Fatal("false deletion")
			}
		})
	}
}

func TestAndroid(t *testing.T) {
	p := preview{MethodFqn: "demo.F", ParameterProvider: map[string]any{"provider": "Foo"}}
	l := listing{Success: true, Previews: []preview{p}}
	a := result{MethodFqn: "demo.F", PreviewID: "demo.F_abc", ImagePath: "images/F_0.png"}
	b := a
	b.ImagePath = "images/F_1.png"
	r := listing{Success: true, Results: []result{b, a}}
	m := normalize(":app@debug", ".", l, r)
	if !m.Complete || m.Items[0].ID == m.Items[1].ID || !m.Items[0].Provider {
		t.Fatal(m)
	}
	for _, rows := range [][]result{{a, a}, {b}, {}, {a, {MethodFqn: "unknown"}}} {
		if normalize(":app@debug", ".", l, listing{Success: true, Results: rows}).Complete {
			t.Fatal(rows)
		}
	}
	l.Previews = append(l.Previews, p)
	if normalize(":app@debug", ".", l, r).Complete {
		t.Fatal("ambiguous conditions")
	}
	l.Previews = []preview{{MethodFqn: "demo.F"}}
	if normalize(":app@debug", ".", l, r).Complete {
		t.Fatal("duplicate ID without provider")
	}
}

func TestGit(t *testing.T) {
	setup(t)
	gitCmd := func(args ...string) {
		t.Helper()
		c := exec.Command("git", args...)
		if out, e := c.CombinedOutput(); e != nil {
			t.Fatal(e, string(out))
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	gitCmd("init", "-q", "-b", "main")
	fixture(t, "a/test.png", 1, 1, 1)
	fixture(t, "b/test.png", 1, 1, 1)
	commit := func() {
		gitCmd("add", "a")
		gitCmd("-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "-qm", "fixture")
	}
	commit()
	gitCmd("branch", "topic")
	fixture(t, "a/extra.png", 1, 1, 1)
	commit()
	gitCmd("switch", "-q", "topic")
	check(t, run([]string{"compare", "-git", "main", "-merge-base", "a", "b"}))
	if results(t, "review").Counts.Unchanged != 1 || results(t, "review").Counts.Deleted != 0 {
		t.Fatal("wrong merge base")
	}
	check(t, run([]string{"compare", "-git", "main", "-out", "direct", "a", "b"}))
	if results(t, "direct").Counts.Deleted != 1 {
		t.Fatal("wrong git tree")
	}
	for _, ref := range []string{"--help", "HEAD:foo", "$(touch pwned)", "HEAD~1", "a..b"} {
		if _, e := gitTree(ref, "a", false); e == nil {
			t.Fatal(ref)
		}
	}
}

func TestLimits(t *testing.T) {
	if _, e := limited(strings.NewReader("123"), 2); e == nil {
		t.Fatal("byte limit")
	}
	setup(t)
	fixture(t, "a/big.png", 8193, 1, 0)
	fixture(t, "b/big.png", 1, 1, 0)
	if run([]string{"compare", "a", "b"}) == nil {
		t.Fatal("oversized PNG")
	}
	if _, e := index(manifest{Items: make([]entry, maxItems+1)}); e == nil {
		t.Fatal("item limit")
	}
	if valid(filepath.ToSlash("../unsafe")) {
		t.Fatal("traversal")
	}
}

func TestImportAndPortableManifest(t *testing.T) {
	setup(t)
	check(t, os.Mkdir("a/images", 0755))
	fixture(t, "a/images/F_0.png", 2, 3, 7)
	abs, e := filepath.Abs("a/images/F_0.png")
	check(t, e)
	check(t, write("a/list.json", []byte(`{"success":true,"previews":[{"methodFqn":"demo.F"}]}`)))
	encoded, _ := json.Marshal(listing{Success: true, Results: []result{{MethodFqn: "demo.F", PreviewID: "demo.F", ImagePath: abs}}})
	check(t, write("a/render.json", encoded))
	check(t, run([]string{"android", ":ui@debug", "a"}))
	check(t, os.Rename("a", "moved"))
	check(t, run([]string{"compare", "moved", "moved"}))
	if results(t, "review").Counts.Unchanged != 1 {
		t.Fatal("nonportable import")
	}
}
func TestIncompleteManifest(t *testing.T) {
	setup(t)
	fixture(t, "a/old.png", 1, 1, 0)
	check(t, write("b/manifest.json", []byte(`{"Scope":"directory","Complete":false,"Items":[]}`)))
	if run([]string{"compare", "a", "b"}) == nil || results(t, "review").Counts.Error != 1 {
		t.Fatal("incomplete inventory")
	}
}
func TestSummary(t *testing.T) {
	setup(t)
	r := report{Cards: []card{{ID: "large", Pictures: []picture{{Small: data("png", make([]byte, 800000))}}}}}
	check(t, r.save("a"))
	b, e := os.ReadFile("a/pr.html")
	check(t, e)
	if len(b) > defaultPRBytes || !bytes.Contains(b, []byte("Summary only")) {
		t.Fatal("missing fallback")
	}
}

func TestSidebarEllipsisMarkup(t *testing.T) {
	setup(t)
	names := []string{
		"short.png",
		"app/src/main/java/com/example/very/deep/nested/feature/checkout/PaymentSummaryCard.png",
		"画面/設定/アカウント/プロフィール編集/日本語プレビュー_ダークモード.png",
	}
	for _, n := range names {
		for _, dir := range []string{"a", "b"} {
			check(t, os.MkdirAll(filepath.Dir(dir+"/"+n), 0755))
		}
		fixture(t, "a/"+n, 2, 2, 1)
		fixture(t, "b/"+n, 2, 2, 2)
	}
	check(t, run([]string{"compare", "--out", "out", "a", "b"}))
	for _, f := range []string{"out/index.html", "out/pr.html"} {
		b, err := os.ReadFile(f)
		check(t, err)
		s := string(b)
		if strings.Contains(s, "direction:rtl") || strings.Contains(s, "fitNames") {
			t.Fatalf("%s should not contain obsolete middle-ellipsis CSS/JS", f)
		}
		for _, n := range names {
			if !strings.Contains(s, `title="`+n+`"`) {
				t.Fatalf("%s missing title for %s", f, n)
			}
			if !strings.Contains(s, `data-search="`+n+` `) {
				t.Fatalf("%s missing data-search for %s", f, n)
			}
			if !strings.Contains(s, `<h2>`+n+`</h2>`) {
				t.Fatalf("%s missing main heading for %s", f, n)
			}
		}
		if !strings.Contains(s, `<span class="item-name">short.png</span>`) {
			t.Fatalf("%s missing plain short.png", f)
		}
		if !strings.Contains(s, `<span class="sr-only">app/src/main/java/com/example/very/deep/nested/feature/checkout/PaymentSummaryCard.png</span><span aria-hidden="true">PaymentSummaryCard.png</span>`) {
			t.Fatalf("%s missing filename-only PaymentSummaryCard.png", f)
		}
		if !strings.Contains(s, `<span class="sr-only">画面/設定/アカウント/プロフィール編集/日本語プレビュー_ダークモード.png</span><span aria-hidden="true">日本語プレビュー_ダークモード.png</span>`) {
			t.Fatalf("%s missing filename-only Unicode path", f)
		}
	}
}
