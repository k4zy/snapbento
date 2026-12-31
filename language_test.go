package main

import (
	"bytes"
	"os"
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
	var original []byte
	for _, lang := range []string{"auto", "ja", "en"} {
		check(t, run([]string{"compare", "-out", lang, "-lang", lang, "-title", "Cards", "-title-ja", "カード</script><script>alert(1)</script>", "a", "b"}))
		data, e := os.ReadFile(lang + "/results.json")
		check(t, e)
		if original == nil {
			original = data
		}
		if !bytes.Equal(data, original) || results(t, lang).Cards[0].Changed != 5 {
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
	r := report{Problems: []string{"<img onerror=alert(1)>"}, Cards: []card{{ID: "<script>", Status: "error", Error: "Before: image budget exceeded", Pictures: []picture{{Label: "After", Width: 30, Height: 20, Full: data("png", []byte{1}), Small: data("png", make([]byte, 400000))}}}}}
	check(t, r.saveLanguage("a", "ja", ""))
	b, e := os.ReadFile("a/pr.html")
	check(t, e)
	html, _, _ := strings.Cut(string(b), "<script>")
	if len(b) > 512<<10 || strings.Contains(html, "data:image") || strings.Contains(html, "<img onerror") || !strings.Contains(html, "結果のみ") || !strings.Contains(html, "画素数が上限") || !strings.Contains(html, "30 × 20 px") || !strings.Contains(html, "&lt;script&gt;") {
		t.Fatal("missing or unsafe Japanese summary")
	}
	full, e := os.ReadFile("a/index.html")
	check(t, e)
	if !bytes.Contains(full, []byte("data:image/png")) {
		t.Fatal("lost original")
	}
}
