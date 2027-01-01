package main

import (
	"bytes"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestLanguages(t *testing.T) {
	setup(t)
	fixture(t, "a/card.png", 2, 3, 0)
	fixture(t, "b/card.png", 3, 2, 10)
	if run([]string{"compare", "-lang", "xx", "a", "b"}) == nil {
		t.Fatal("invalid language accepted")
	}
	var original *report
	for _, lang := range []string{"auto", "ja", "en"} {
		check(t, run([]string{"compare", "-out", lang, "-lang", lang, "-title", "Cards", "-title-ja", "カード</script><script>alert(1)</script>", "a", "b"}))
		data := results(t, lang)
		info, e := os.Stat(lang + "/pr.html")
		check(t, e)
		if data.PR == nil || int(info.Size()) != data.PR.BodyBytes {
			t.Fatal("wrong localized size")
		}
		data.PR.BodyBytes = 0
		if original == nil {
			original = &data
		}
		if !reflect.DeepEqual(data, *original) || data.Cards[0].Changed != 5 {
			t.Fatal("language changed comparison")
		}
		for _, name := range []string{"index.html", "pr.html"} {
			b, e := os.ReadFile(lang + "/" + name)
			check(t, e)
			html, _, _ := strings.Cut(string(b), "<script>")
			want := []string{`lang="en"`, "Cards", "Size changed", "Before", "After", "Diff", "Find a preview"}
			if lang == "ja" {
				want = []string{`lang="ja"`, "カード&lt;", "サイズ変更", "変更前", "変更後", "差分", "名前やIDで検索"}
			}
			for _, value := range want {
				if !strings.Contains(html, value) {
					t.Errorf("%s %s missing %s", lang, name, value)
				}
			}
			if strings.Count(string(b), "<script>") != 1 || strings.Contains(string(b), "ZgotmplZ") || strings.Contains(string(b), "navigator.language") != (lang == "auto") {
				t.Fatal("unsafe title or wrong detection")
			}
		}
	}
}

func TestJapaneseSummary(t *testing.T) {
	setup(t)
	r := report{Problems: []string{"<img onerror=alert(1)>"}, Cards: []card{{ID: "<script>", Status: "error", Error: "Before: image budget exceeded", Pictures: []picture{{Label: "After", Width: 30, Height: 20, Full: data("png", []byte{1}), Small: data("png", make([]byte, 800000))}}}}}
	check(t, r.saveLanguage("a", "ja", ""))
	b, e := os.ReadFile("a/pr.html")
	check(t, e)
	html, _, _ := strings.Cut(string(b), "<script>")
	if len(b) > defaultPRBytes || strings.Contains(html, "data:image") || strings.Contains(html, "<img onerror") || !strings.Contains(html, "結果のみ") || !strings.Contains(html, "画素数が上限") || !strings.Contains(html, "30 × 20 px") || !strings.Contains(html, "&lt;script&gt;") {
		t.Fatal("missing or unsafe Japanese summary")
	}
	full, e := os.ReadFile("a/index.html")
	check(t, e)
	if !bytes.Contains(full, []byte("data:image/png")) {
		t.Fatal("lost original")
	}
}

func TestCompactOmitsUnchangedGhosts(t *testing.T) {
	setup(t)
	fixture(t, "a/same.png", 2, 2, 1)
	fixture(t, "b/same.png", 2, 2, 1)
	fixture(t, "a/diff.png", 2, 2, 1)
	fixture(t, "b/diff.png", 2, 2, 9)
	check(t, run([]string{"compare", "-out", "out", "a", "b"}))
	full, e := os.ReadFile("out/index.html")
	check(t, e)
	compact, e := os.ReadFile("out/pr.html")
	check(t, e)
	fullHTML, _, _ := strings.Cut(string(full), "<script>")
	compactHTML, _, _ := strings.Cut(string(compact), "<script>")
	if !strings.Contains(fullHTML, `data-status="unchanged"`) || !strings.Contains(fullHTML, "same.png") {
		t.Fatal("full report missing unchanged item")
	}
	if strings.Contains(compactHTML, `class="item" href="#p-1"`) || strings.Contains(compactHTML, "same.png") {
		t.Fatal("compact report leaked ghost unchanged item")
	}
	if !strings.Contains(compactHTML, "omitted") || !strings.Contains(compactHTML, "diff.png") {
		t.Fatal("compact report missing omitted notice or changed item")
	}
	for _, html := range []string{fullHTML, compactHTML} {
		if strings.Contains(html, `id="prev-btn"`) || strings.Contains(html, `id="next-btn"`) || strings.Contains(html, `class="pager"`) {
			t.Fatal("stale pager controls present")
		}
		if !strings.Contains(html, `class="item" href="#p-0"`) || !strings.Contains(html, `id="p-0"`) || !strings.Contains(html, `class="list-empty"`) {
			t.Fatal("missing anchor navigation or sidebar empty state")
		}
	}
}

func TestCompactAllUnchangedNotice(t *testing.T) {
	setup(t)
	fixture(t, "a/same.png", 2, 2, 1)
	fixture(t, "b/same.png", 2, 2, 1)
	check(t, run([]string{"compare", "-out", "out", "a", "b"}))
	compact, err := os.ReadFile("out/pr.html")
	check(t, err)
	markup, _, _ := strings.Cut(string(compact), "<script>")
	if !strings.Contains(markup, `class="empty"><strong><span data-i="noChanges">No visual differences.</span>`) || strings.Contains(markup, "<article ") {
		t.Fatal("all-unchanged compact report lacks a visible no-difference notice")
	}
}

func TestMinimalHeaderAndNoExplanatoryBanner(t *testing.T) {
	setup(t)
	fixture(t, "a/card.png", 2, 2, 1)
	fixture(t, "b/card.png", 2, 2, 9)
	for _, lang := range []string{"ja", "en"} {
		check(t, run([]string{"compare", "-lang", lang, "-out", lang, "a", "b"}))
		for _, name := range []string{"index.html", "pr.html"} {
			b, e := os.ReadFile(lang + "/" + name)
			check(t, e)
			markup, _, _ := strings.Cut(string(b), "<script>")
			for _, value := range []string{`class="scope"`, `class="stage-bar"`, `class="hint"`, `data-i="title"`, `data-i="compact"`, `data-i="pink"`, `data-i="zoom"`} {
				if strings.Contains(markup, value) {
					t.Errorf("%s/%s includes unnecessary %s", lang, name, value)
				}
			}
			if !strings.Contains(markup, `<h1 class="brand">`) || !strings.Contains(markup, `class="mob-toggle"`) || !strings.Contains(markup, `<article id="p-0"`) {
				t.Fatal("missing essential review controls")
			}
		}
	}
}
