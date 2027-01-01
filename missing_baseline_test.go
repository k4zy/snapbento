package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMissingBaseline(t *testing.T) {
	setup(t)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	gitCmd := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("git", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("git %v: %v: %s", args, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	commit := func() {
		gitCmd("-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "--allow-empty", "-qm", "fixture")
	}
	gitCmd("init", "-q", "-b", "main")
	commit()
	root := gitCmd("rev-parse", "HEAD")
	gitCmd("branch", "topic")
	check(t, write("a/manifest.json", []byte("{")))
	gitCmd("add", "a")
	commit()
	gitCmd("switch", "-q", "topic")
	check(t, os.Mkdir("nested", 0755))
	check(t, write("nested/file", []byte("x")))
	check(t, os.Symlink("file", "nested/link"))
	gitCmd("add", "nested")
	gitCmd("update-index", "--add", "--cacheinfo", "160000,"+root+",nested/module")
	commit()
	m := manifest{Scope: "android :ui@debug", Complete: true}
	saveCurrent := func() {
		data, err := json.Marshal(m)
		check(t, err)
		check(t, os.WriteFile("b/manifest.json", data, 0644))
	}
	for i := 0; i < 79; i++ {
		id := fmt.Sprint(i)
		fixture(t, "b/"+id+".png", 2, 2, 1)
		m.Items = append(m.Items, entry{ID: id, Path: id + ".png"})
	}
	saveCurrent()
	const allow = "--allow-missing-baseline"
	fail := func(args ...string) {
		t.Helper()
		if err := run(append([]string{"compare"}, args...)); err == nil {
			t.Fatalf("accepted %v", args)
		}
	}
	fail("-git", "main", "-merge-base", "a", "b")
	fail(allow, "absent", "b")
	fail("absent", "b")
	fail(allow, "-git", "unknown", "-merge-base", "a", "b")
	fail(allow, "-git", "main", "a", "b")
	for _, p := range []string{"nested", "nested/file", "nested/link", "nested/module", "nested/link/sub", "nested/file/sub", "nested/module/sub", "../bad"} {
		fail(allow, "-git", "HEAD", p, "b")
	}
	check(t, run([]string{"compare", allow, "-git", "main", "-merge-base", "-out", "initial", "a", "b"}))
	if r := results(t, "initial"); !r.BaselineMissing || r.Scope != m.Scope || r.Counts != (counts{New: 79}) {
		t.Fatalf("unexpected initialization: %+v", r.Counts)
	}
	for _, name := range []string{"index.html", "pr.html"} {
		data, err := os.ReadFile("initial/" + name)
		check(t, err)
		if !strings.Contains(string(data), `data-i="noBase"`) {
			t.Fatal("missing notice")
		}
	}
	check(t, run([]string{"compare", allow, "-git", "HEAD", "-out", "direct", "nested/*", "b"}))
	if !results(t, "direct").BaselineMissing {
		t.Fatal("literal path")
	}
	m.Complete = false
	saveCurrent()
	fail(allow, "-git", "HEAD", "-out", "partial", "a", "b")
	if r := results(t, "partial"); !r.BaselineMissing || r.Counts.New != 0 || r.Counts.Error != 79 {
		t.Fatal("uncertain inventory")
	}
	m.Complete = true
	m.Items = m.Items[:1]
	m.Items[0].Path = "missing.png"
	saveCurrent()
	fail(allow, "-git", "HEAD", "-out", "broken", "a", "b")
	if results(t, "broken").Counts.Error != 1 {
		t.Fatal("missing image")
	}
	check(t, os.Mkdir("a", 0755))
	fixture(t, "a/image.png", 2, 2, 1)
	m.Items[0] = entry{ID: "image.png", Path: "0.png"}
	saveCurrent()
	gitCmd("add", "a")
	commit()
	fail(allow, "-git", "HEAD", "a", "b")
	m.Scope = "directory"
	saveCurrent()
	check(t, run([]string{"compare", allow, "-git", "HEAD", "-out", "present", "a", "b"}))
	if r := results(t, "present"); r.BaselineMissing || r.Counts.Unchanged != 1 {
		t.Fatal("existing tree ignored")
	}
	unrelated := gitCmd("-c", "user.name=Test", "-c", "user.email=test@example.org", "commit-tree", "HEAD^{tree}", "-m", "independent")
	fail(allow, "-git", unrelated, "-merge-base", "absent", "b")
	check(t, os.WriteFile(".git/shallow", []byte(gitCmd("rev-parse", "HEAD")+"\n"), 0644))
	fail(allow, "-git", "main", "-merge-base", "absent", "b")
	check(t, os.Remove(".git/shallow"))

	blob := gitCmd("rev-parse", "HEAD:a/image.png")
	check(t, os.Remove(".git/objects/"+blob[:2]+"/"+blob[2:]))
	fail(allow, "-git", "HEAD", "-out", "lost", "a", "b")
	if r := results(t, "lost"); r.BaselineMissing || r.Counts.Error != 1 {
		t.Fatal("lost blob ignored")
	}
	oid := gitCmd("rev-parse", "HEAD:a")
	check(t, os.Remove(".git/objects/"+oid[:2]+"/"+oid[2:]))
	fail(allow, "-git", "HEAD", "a/missing", "b")
}
