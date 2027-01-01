package main

import (
	"bytes"
	"flag"
	"fmt"
	"html/template"
	"regexp"
	"slices"
	"strconv"
)

// GitHub's current REST endpoint accepted exactly 1 MiB and rejected
// 1 MiB + 1 byte (2027-01-01). Count UTF-8 bytes conservatively.
const maxPRBytes = 1 << 20
const defaultPRBytes = maxPRBytes

type prImages struct {
	MaxWidth, MaxHeight, JPEGQuality int
	Original                         bool
}

type prOptions struct {
	images              prImages
	MaxBytes, MaxImages int
	priority            []*regexp.Regexp
}

func prFlags(flags *flag.FlagSet) *prOptions {
	o := new(prOptions)
	flags.IntVar(&o.images.MaxWidth, "pr-max-width", 320, "maximum PR JPEG width in pixels (1–8192)")
	flags.IntVar(&o.images.MaxHeight, "pr-max-height", 700, "maximum PR JPEG height in pixels (1–8192)")
	flags.IntVar(&o.images.JPEGQuality, "pr-jpeg-quality", 72, "PR JPEG quality (1–100)")
	flags.BoolVar(&o.images.Original, "pr-original-images", false, "use native PNGs in pr.html, ignoring JPEG settings")
	flags.IntVar(&o.MaxBytes, "pr-max-bytes", defaultPRBytes, "maximum pr.html bytes (1–1048576)")
	flags.IntVar(&o.MaxImages, "pr-max-images", 0, "maximum embedded PR images (0 = unlimited, groups stay intact)")
	flags.Func("pr-priority", "preview ID regexp to prioritize (repeatable, first match wins)", func(pattern string) error {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return err
		}
		o.priority = append(o.priority, re)
		return nil
	})
	return o
}

func (o *prOptions) validate() error {
	if o.images.MaxWidth < 1 || o.images.MaxWidth > 8192 {
		return fmt.Errorf("--pr-max-width must be between 1 and 8192")
	}
	if o.images.MaxHeight < 1 || o.images.MaxHeight > 8192 {
		return fmt.Errorf("--pr-max-height must be between 1 and 8192")
	}
	if o.images.JPEGQuality < 1 || o.images.JPEGQuality > 100 {
		return fmt.Errorf("--pr-jpeg-quality must be between 1 and 100")
	}
	if o.MaxBytes < 1 || o.MaxBytes > maxPRBytes {
		return fmt.Errorf("--pr-max-bytes must be between 1 and 1048576")
	}
	if o.MaxImages < 0 {
		return fmt.Errorf("--pr-max-images must be nonnegative")
	}
	return nil
}

type prStats struct {
	MaxBytes, MaxImages, BodyBytes                int
	EligibleCards, IncludedCards, OmittedCards    int
	EligibleImages, IncludedImages, OmittedImages int
	OmittedUnchanged                              int
}

func (o *prOptions) selectImages(t *template.Template, r report, included []bool, buf *bytes.Buffer) (prStats, error) {
	s := prStats{MaxBytes: o.MaxBytes, MaxImages: o.MaxImages, OmittedUnchanged: r.Counts.Unchanged}
	r.Compact = true
	type candidate struct{ index, priority, rank int }
	var order []candidate
	ranks := map[string]int{"changed": 0, "new": 1, "deleted": 2, "error": 3}
	for i, c := range r.Cards {
		if c.Status == "unchanged" || len(c.Pictures) == 0 {
			continue
		}
		s.EligibleCards++
		s.EligibleImages += len(c.Pictures)
		p := len(o.priority)
		for j, re := range o.priority {
			if re.MatchString(c.ID) {
				p = j
				break
			}
		}
		order = append(order, candidate{i, p, ranks[c.Status]})
	}
	s.OmittedCards = s.EligibleCards
	s.OmittedImages = s.EligibleImages
	r.PR = &s
	buf.Reset()
	if err := t.Execute(buf, r); err != nil {
		return s, err
	}
	size := buf.Len()
	// Comparison already orders ties by ID. Selection never moves anchors.
	slices.SortStableFunc(order, func(a, b candidate) int {
		if a.priority != b.priority {
			return a.priority - b.priority
		}
		return a.rank - b.rank
	})
	// Measure the same escaped fragments as the page. Only two page passes
	// are needed, independent of the number of candidates.
	var fragment bytes.Buffer
	summaryLen := func(st prStats) (int, error) {
		fragment.Reset()
		if err := t.ExecuteTemplate(&fragment, "prSummary", &st); err != nil {
			return 0, err
		}
		return fragment.Len(), nil
	}
	curSummaryLen, err := summaryLen(s)
	if err != nil {
		return s, err
	}
	curOmittedCountLen := len(strconv.Itoa(s.OmittedCards))
	for _, v := range order {
		c := r.Cards[v.index]
		n := len(c.Pictures)
		if size > o.MaxBytes || o.MaxImages > 0 && n > o.MaxImages-s.IncludedImages {
			continue
		}
		fragment.Reset()
		if err := t.ExecuteTemplate(&fragment, "metadata", c); err != nil {
			return s, err
		}
		without := fragment.Len()
		fragment.Reset()
		if err := t.ExecuteTemplate(&fragment, "images", c); err != nil {
			return s, err
		}
		with := fragment.Len()
		nextStats := s
		nextStats.IncludedCards++
		nextStats.IncludedImages += n
		nextStats.OmittedCards = nextStats.EligibleCards - nextStats.IncludedCards
		nextStats.OmittedImages = nextStats.EligibleImages - nextStats.IncludedImages
		nextSummaryLen, err := summaryLen(nextStats)
		if err != nil {
			return s, err
		}
		nextOmittedCountLen := len(strconv.Itoa(nextStats.OmittedCards))
		next := size - without + with - curSummaryLen + nextSummaryLen - curOmittedCountLen + nextOmittedCountLen
		if next > o.MaxBytes {
			continue
		}
		included[v.index] = true
		size = next
		s = nextStats
		curSummaryLen = nextSummaryLen
		curOmittedCountLen = nextOmittedCountLen
	}
	if size > o.MaxBytes {
		return s, nil
	}
	r.PR = &s
	buf.Reset()
	if err := t.Execute(buf, r); err != nil {
		return s, err
	}
	if buf.Len() != size {
		return s, fmt.Errorf("PR size mismatch: measured %d, rendered %d", size, buf.Len())
	}
	s.BodyBytes = buf.Len()
	return s, nil
}
