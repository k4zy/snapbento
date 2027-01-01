package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"maps"
	"path/filepath"
)

//go:embed review.html
var page string

func (r report) save(dir string) error {
	return r.saveLanguage(dir, "auto", "")
}

func (r report) saveLanguage(dir, language, titleJA string) error {
	return r.savePR(dir, language, titleJA, &prOptions{MaxBytes: defaultPRBytes})
}

func (r report) savePR(dir, language, titleJA string, opts *prOptions) error {
	included := make([]bool, len(r.Cards))
	locale := "en"
	if language == "ja" {
		locale = "ja"
	}
	texts := labels
	if titleJA != "" {
		texts = maps.Clone(labels)
		texts["custom"] = [2]string{r.Title, titleJA}
	}
	tr := func(key string) string {
		pair := texts[key]
		if locale == "ja" {
			return pair[1]
		}
		return pair[0]
	}
	t, e := template.New("report").Funcs(template.FuncMap{
		"included": func(i int) bool { return included[i] },
		"omitted": func(i int) bool {
			c := r.Cards[i]
			return !included[i] && c.Status != "unchanged" && len(c.Pictures) > 0
		},
		"tr": tr, "locale": func() string { return locale }, "auto": func() bool { return language == "auto" },
		"labels": func() map[string][2]string { return texts },
		"custom": func() bool { return titleJA != "" },
	}).Parse(page)
	if e != nil {
		return e
	}
	var buf bytes.Buffer
	if e = t.Execute(&buf, r); e != nil {
		return e
	}
	if e = write(filepath.Join(dir, "index.html"), buf.Bytes()); e != nil {
		return e
	}

	stats, err := opts.selectImages(t, r, included, &buf)
	if err != nil {
		return err
	}
	r.PR = &stats
	b, e := json.MarshalIndent(r, "", "  ")
	if e != nil {
		return e
	}
	if e = write(filepath.Join(dir, "results.json"), b); e != nil {
		return e
	}
	if stats.BodyBytes == 0 {
		return fmt.Errorf("PR metadata needs %d bytes, exceeds --pr-max-bytes %d; see index.html and results.json", buf.Len(), opts.MaxBytes)
	}
	return write(filepath.Join(dir, "pr.html"), buf.Bytes())
}
