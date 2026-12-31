package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"html/template"
	"path/filepath"
)

//go:embed review.html
var page string

func (r report) save(dir string) error {
	b, e := json.MarshalIndent(r, "", "  ")
	if e != nil {
		return e
	}
	if e = write(filepath.Join(dir, "results.json"), b); e != nil {
		return e
	}
	t, e := template.New("report").Parse(page)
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
