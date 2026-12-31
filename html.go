package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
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
	b, e := json.MarshalIndent(r, "", "  ")
	if e != nil {
		return e
	}
	if e = write(filepath.Join(dir, "results.json"), b); e != nil {
		return e
	}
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
		"tr": tr, "locale": func() string { return locale }, "auto": func() bool { return language == "auto" },
		"labels": func() map[string][2]string { return texts },
		"custom": func() bool { return titleJA != "" },
	}).Parse(page)
	if e != nil {
		return e
	}
	for _, name := range []string{"index.html", "pr.html"} {
		r.Compact = name == "pr.html"
		var buf bytes.Buffer
		if e = t.Execute(&buf, r); e != nil {
			return e
		}
		if r.Compact && buf.Len() > 512<<10 {
			r.Summary = true
			buf.Reset()
			if e = t.Execute(&buf, r); e != nil {
				return e
			}
			if buf.Len() > 512<<10 {
				return errors.New("summary exceeds 512 KiB, use full report")
			}
		}
		if e = write(filepath.Join(dir, name), buf.Bytes()); e != nil {
			return e
		}
	}
	return nil
}
