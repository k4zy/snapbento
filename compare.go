package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"slices"
	"strings"
)

type counts struct{ Changed, New, Deleted, Unchanged, Error int }

type report struct {
	Title, Scope     string
	BaselineMissing  bool `json:",omitempty"`
	Counts           counts
	Problems         []string
	Cards            []card
	Compact, Summary bool
	PR               *prStats `json:",omitempty"`
}

type card struct {
	ID, Status, Error string
	Changed, Total    int
	Percent           float64
	Resized           bool
	Pictures          []picture
}

type picture struct {
	Label         string
	Width, Height int
	Full, Small   template.URL `json:"-"`
}

func (c card) Name() string {
	a, _, _ := strings.Cut(c.ID, " · ")
	if a == c.ID {
		return a
	}
	parts := strings.Split(a, ".")
	return parts[len(parts)-1]
}

func (c card) ShortName() string {
	name := strings.TrimRight(c.Name(), "/\\")
	if i := strings.LastIndexAny(name, "/\\"); i >= 0 && i+1 < len(name) {
		return name[i+1:]
	}
	return c.Name()
}

func data(kind string, b []byte) template.URL {
	return template.URL("data:image/" + kind + ";base64," + base64.StdEncoding.EncodeToString(b))
}

func (c *card) add(label string, img *image.NRGBA, raw []byte, opts prImages) error {
	w, h := img.Rect.Dx(), img.Rect.Dy()
	if raw == nil {
		var b bytes.Buffer
		enc := png.Encoder{CompressionLevel: png.BestSpeed}
		if e := enc.Encode(&b, img); e != nil {
			return e
		}
		raw = b.Bytes()
	}
	p := picture{Label: label, Width: w, Height: h, Full: data("png", raw)}
	if c.Status != "unchanged" {
		p.Small = p.Full
		if !opts.Original && len(raw) > 10000 {
			scale := max(1., float64(w)/float64(opts.MaxWidth), float64(h)/float64(opts.MaxHeight))
			thumb := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(w)/scale)), max(1, int(float64(h)/scale))))
			tw, th := thumb.Rect.Dx(), thumb.Rect.Dy()
			for y := 0; y < th; y++ {
				for x := 0; x < tw; x++ {
					var red, green, blue, n uint64
					for yy := y * h / th; yy < (y+1)*h/th; yy++ {
						for xx := x * w / tw; xx < (x+1)*w/tw; xx++ {
							r, g, b, a := img.NRGBAAt(xx, yy).RGBA()
							red += uint64(r + 65535 - a)
							green += uint64(g + 65535 - a)
							blue += uint64(b + 65535 - a)
							n++
						}
					}
					thumb.SetRGBA(x, y, color.RGBA{uint8(red / n >> 8), uint8(green / n >> 8), uint8(blue / n >> 8), 255})
				}
			}
			var b bytes.Buffer
			if e := jpeg.Encode(&b, thumb, &jpeg.Options{Quality: opts.JPEGQuality}); e != nil {
				return e
			}
			if b.Len() < len(raw) {
				p.Small = data("jpeg", b.Bytes())
			}
		}
	}
	c.Pictures = append(c.Pictures, p)
	return nil
}

type budget struct {
	pixels, bytes int
	exhausted     bool
}

func (b *budget) decode(s source, p string) (*image.NRGBA, []byte, error) {
	if !valid(p) {
		return nil, nil, errors.New("unsafe image path")
	}
	if b.exhausted {
		return nil, nil, errors.New("aggregate image budget exhausted")
	}
	raw, e := s.read(p, maxFile)
	if e != nil {
		return nil, nil, e
	}
	b.bytes += len(raw)
	if b.bytes > 48<<20 {
		b.exhausted = true
		return nil, nil, errors.New("aggregate image budget exceeded")
	}
	cfg, e := png.DecodeConfig(bytes.NewReader(raw))
	if e != nil {
		return nil, nil, e
	}
	w, h := cfg.Width, cfg.Height
	if w > 8192 || h > 8192 || w*h > 12e6 {
		return nil, nil, errors.New("image budget exceeded")
	}
	b.pixels += w * h
	if b.pixels > 250e6 {
		b.exhausted = true
		return nil, nil, errors.New("aggregate pixel budget exceeded")
	}
	img, e := png.Decode(bytes.NewReader(raw))
	if e != nil {
		return nil, nil, e
	}
	n, ok := img.(*image.NRGBA)
	if !ok {
		n = image.NewNRGBA(img.Bounds())
		draw.Draw(n, n.Bounds(), img, image.Point{}, draw.Src)
	}
	return n, raw, nil
}

// Compare the union of both rectangles, anchored at the upper left.
func (c *card) diff(a, b *image.NRGBA, opts prImages) error {
	c.Resized = a.Rect != b.Rect
	bounds := a.Rect.Union(b.Rect)
	if bounds.Dx()*bounds.Dy() > 16e6 {
		return errors.New("diff canvas too large")
	}
	if !c.Resized && bytes.Equal(a.Pix, b.Pix) {
		c.Total = bounds.Dx() * bounds.Dy()
		c.Status = "unchanged"
		return nil
	}
	var d *image.NRGBA
	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			pt := image.Pt(x, y)
			insideA, insideB := pt.In(a.Rect), pt.In(b.Rect)
			if !insideA && !insideB {
				continue
			}
			c.Total++
			l, r := a.NRGBAAt(x, y), b.NRGBAAt(x, y)
			if insideA != insideB || l != r && (l.A != 0 || r.A != 0) {
				if d == nil {
					d = image.NewNRGBA(bounds)
				}
				c.Changed++
				d.SetNRGBA(x, y, color.NRGBA{240, 33, 92, 255})
			}
		}
	}
	if d == nil {
		c.Status = "unchanged"
		return nil
	}
	c.Status = "changed"
	c.Percent = 100 * float64(c.Changed) / float64(c.Total)
	return c.add("Diff", d, nil, opts)
}

func index(m manifest) (map[string]entry, error) {
	if len(m.Items) > maxItems {
		return nil, errors.New("too many images")
	}
	entries := map[string]entry{}
	for _, v := range m.Items {
		if v.ID == "" || len(v.ID) > 2048 {
			return nil, errors.New("invalid ID")
		}
		if _, ok := entries[v.ID]; ok {
			v.Error = "duplicate ID"
		}
		entries[v.ID] = v
	}
	return entries, nil
}

func compare(a, b source, opts prImages) (report, error) {
	var r report
	var left manifest
	var e error
	_, r.BaselineMissing = a.(missingBaseline)
	if !r.BaselineMissing {
		left, e = load(a)
		if e != nil {
			return r, e
		}
	}
	right, e := load(b)
	if e != nil {
		return r, e
	}
	if r.BaselineMissing {
		left = manifest{Scope: right.Scope, Complete: true}
	}
	if left.Scope != right.Scope {
		return r, errors.New("different capture scopes")
	}
	r.Scope = left.Scope
	r.Problems = append(left.Problems, right.Problems...)
	if !left.Complete || !right.Complete {
		r.Problems = append(r.Problems, "Incomplete inventory")
	}
	x, e := index(left)
	if e != nil {
		return r, e
	}
	y, e := index(right)
	if e != nil {
		return r, e
	}
	var ids []string
	for id := range x {
		ids = append(ids, id)
	}
	for id := range y {
		if _, ok := x[id]; !ok {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	var budget budget
	output := 0
	for _, id := range ids {
		u, v := x[id], y[id]
		c := card{ID: id}
		var before, after *image.NRGBA
		var originals [2][]byte
		for i, item := range []entry{u, v} {
			if item.ID == "" {
				continue
			}
			label := []string{"Before", "After"}[i]
			if item.Error != "" {
				c.Error += label + ": " + item.Error + " "
				continue
			}
			img, raw, err := budget.decode([]source{a, b}[i], item.Path)
			if err != nil {
				c.Error += fmt.Sprintf("%s: %v ", label, err)
				continue
			}
			if i == 0 {
				before = img
			} else {
				after = img
			}
			originals[i] = raw
		}
		switch {
		case c.Error != "":
		case before == nil:
			c.Status = "new"
		case after == nil:
			if u.Provider {
				c.Error = "missing provider row, verify inventory"
			} else {
				c.Status = "deleted"
			}
		default:
			if err := c.diff(before, after, opts); err != nil {
				c.Error = err.Error()
			}
		}
		if c.Error != "" {
			c.Status = "error"
			r.Counts.Error++
		}
		diff := c.Pictures
		c.Pictures = nil
		if before != nil {
			if err := c.add("Before", before, originals[0], opts); err != nil {
				return r, err
			}
		}
		if after != nil && c.Status != "unchanged" {
			if err := c.add("After", after, originals[1], opts); err != nil {
				return r, err
			}
		}
		c.Pictures = append(c.Pictures, diff...)
		for _, p := range c.Pictures {
			output += len(p.Full)
			// Native PNGs reuse the same encoded string.
			if p.Small != p.Full {
				output += len(p.Small)
			}
		}
		if output > 96<<20 {
			return r, errors.New("report exceeds image budget")
		}
		r.Cards = append(r.Cards, c)
	}
	incomplete := r.Counts.Error > 0 || len(r.Problems) > 0
	for i := range r.Cards {
		c := &r.Cards[i]
		if incomplete && (c.Status == "deleted" || c.Status == "new") {
			c.Status = "error"
			c.Error = "unpaired in incomplete inventory"
			r.Counts.Error++
		}
		switch c.Status {
		case "changed":
			r.Counts.Changed++
		case "new":
			r.Counts.New++
		case "deleted":
			r.Counts.Deleted++
		case "unchanged":
			r.Counts.Unchanged++
			c.Pictures[0].Label = "Identical"
		}
	}
	order := map[string]int{"changed": 0, "error": 1, "new": 2, "deleted": 3, "unchanged": 4}
	slices.SortStableFunc(r.Cards, func(a, b card) int { return order[a.Status] - order[b.Status] })
	return r, nil
}
