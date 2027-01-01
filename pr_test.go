package main

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

func prFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	check(t, err)
	return string(b)
}

func TestPRPortraits(t *testing.T) {
	setup(t)
	check(t, write("a/manifest.json", []byte(`{"Scope":"directory","Complete":true,"Items":[]}`)))
	rng := rand.New(rand.NewSource(79))
	im := image.NewNRGBA(image.Rect(0, 0, 96, 192))
	for i := 0; i < 79; i++ {
		_, err := rng.Read(im.Pix)
		check(t, err)
		for j := 3; j < len(im.Pix); j += 4 {
			im.Pix[j] = 255
		}
		var b bytes.Buffer
		check(t, png.Encode(&b, im))
		check(t, write(fmt.Sprintf("b/%02d.png", i), b.Bytes()))
	}
	var first string
	for _, dir := range []string{"one", "two"} {
		check(t, run([]string{"compare", "--out", dir, "a", "b"}))
		r := results(t, dir)
		body := prFile(t, dir+"/pr.html")
		s := r.PR
		if r.Counts != (counts{New: 79}) || len(r.Cards) != 79 || s == nil || s.BodyBytes != len(body) || len(body) > defaultPRBytes || s.EligibleImages != 79 || s.EligibleCards != 79 || s.IncludedImages < 1 || s.IncludedImages >= 79 || s.IncludedCards != s.IncludedImages || s.OmittedCards != 79-s.IncludedCards || s.OmittedImages != s.OmittedCards {
			t.Fatalf("counts %+v stats %+v", r.Counts, s)
		}
		markup, _, _ := strings.Cut(body, "<script>")
		if strings.Count(markup, "Images omitted") != s.OmittedCards || strings.Count(markup, "data:image/") != s.IncludedImages || strings.Count(markup, "<article ") != 79 || strings.Count(prFile(t, dir+"/index.html"), "data:image/png") != 79 {
			t.Fatal("incorrect image or card coverage")
		}
		for i := 0; i < 79; i++ {
			if !strings.Contains(markup, fmt.Sprintf("<small>%02d.png</small>", i)) || !strings.Contains(markup, fmt.Sprintf(`href="#p-%d"`, i)) {
				t.Fatalf("missing card %d", i)
			}
		}
		if first != "" && first != body {
			t.Fatal("unstable selection")
		}
		first = body
	}
}

func TestPRLimits(t *testing.T) {
	setup(t)
	fixture(t, "a/c.png", 2, 3, 1)
	fixture(t, "b/c.png", 2, 3, 2)
	fixture(t, "a/d.png", 2, 3, 3)
	fixture(t, "b/n.png", 2, 3, 4)
	fixture(t, "a/s.png", 2, 3, 5)
	fixture(t, "b/s.png", 2, 3, 5)
	render := func(dir string, want []int, flags ...string) int {
		t.Helper()
		args := append([]string{"compare", "--out", dir, "--lang", "ja"}, flags...)
		check(t, run(append(args, "a", "b")))
		body := prFile(t, dir+"/pr.html")
		parts := strings.Split(body, "<article ")
		s := results(t, dir).PR
		if len(parts) != 4 || s.OmittedUnchanged != 1 || s.BodyBytes != len(body) || s.EligibleImages != 5 || s.EligibleCards != 3 {
			t.Fatalf("bad metadata %+v", s)
		}
		images, cards := 0, 0
		for i, n := range want {
			article, _, _ := strings.Cut(parts[i+1], "</article>")
			if strings.Count(article, "data:image/") != n || strings.Contains(article, "画像を省略") != (n == 0) {
				t.Fatalf("%s card %d", dir, i)
			}
			images += n
			if n > 0 {
				cards++
			}
		}
		if s.IncludedCards != cards || s.IncludedImages != images || s.OmittedImages != 5-images || s.OmittedCards != 3-cards {
			t.Fatalf("bad totals %+v", s)
		}
		return len(body)
	}
	size := render("three", []int{3, 0, 0}, "--pr-max-images", "3")
	render("exact", []int{3, 0, 0}, "--pr-max-bytes", strconv.Itoa(size))
	render("less", []int{0, 1, 1}, "--pr-max-bytes", strconv.Itoa(size-1))
	render("two", []int{0, 1, 1}, "--pr-max-images", "2")
	render("ordered", []int{0, 0, 1}, "--pr-max-images", "1", "--pr-priority", "^d", "--pr-priority", ".*")
	render("all", []int{3, 1, 1}, "--pr-max-images", "0", "--pr-max-bytes", "1048576")
	if err := run([]string{"compare", "--pr-max-bytes", "1", "a", "b"}); err == nil || !strings.Contains(err.Error(), "metadata") {
		t.Fatalf("unexpected error %v", err)
	}
	if _, err := os.Stat("review/pr.html"); !os.IsNotExist(err) || results(t, "review").PR.BodyBytes != 0 || strings.Count(prFile(t, "review/index.html"), "data:image/") != 6 {
		t.Fatal("bad metadata fallback")
	}
}

func TestPRInvalid(t *testing.T) {
	setup(t)
	fixture(t, "a/c.png", 1, 1, 1)
	fixture(t, "b/c.png", 1, 1, 1)
	for _, arg := range []string{"--pr-max-images=-1", "--pr-max-bytes=0", "--pr-max-bytes=1048577", "--pr-max-bytes=1MiB", "--pr-priority=["} {
		if run([]string{"compare", arg, "a", "b"}) == nil {
			t.Fatal(arg)
		}
		if _, err := os.Stat("review"); !os.IsNotExist(err) {
			t.Fatal("created output for", arg)
		}
	}
}

func TestPRSkipOversized(t *testing.T) {
	setup(t)
	large := data("png", make([]byte, 800000))
	small := data("png", []byte{1})
	r := report{Cards: []card{
		{ID: "large", Status: "new", Pictures: []picture{{Label: "After", Full: large, Small: large}}},
		{ID: "small", Status: "new", Pictures: []picture{{Label: "After", Full: small, Small: small}}},
	}}
	check(t, r.save("a"))
	body := prFile(t, "a/pr.html")
	if !strings.Contains(body, string(small)) || strings.Contains(body, string(large)) || results(t, "a").PR.OmittedImages != 1 {
		t.Fatal("oversized preview blocked later image")
	}
}

func TestPRSummaryAndFilter(t *testing.T) {
	setup(t)
	// Mixed: changed (3 images), new (1 image), deleted (1 image), unchanged (excluded), error without pictures (not eligible).
	fixture(t, "a/c.png", 2, 3, 1)
	fixture(t, "b/c.png", 2, 3, 2)
	fixture(t, "a/d.png", 2, 3, 3)
	fixture(t, "b/n.png", 2, 3, 4)
	fixture(t, "a/s.png", 2, 3, 5)
	fixture(t, "b/s.png", 2, 3, 5)
	check(t, write("b/bad.png", []byte("not a png")))

	// None omitted (5/5 images shown, 0 omitted) in EN.
	if err := run([]string{"compare", "--out", "en-all", "--lang", "en", "a", "b"}); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("expected incomplete error for bad.png, got %v", err)
	}
	prEN := prFile(t, "en-all/pr.html")
	idxEN := prFile(t, "en-all/index.html")
	if !strings.Contains(prEN, `<strong>5/5</strong><span data-i="prShown"> images shown, </span><strong>0</strong><span data-i="prOmitted"> omitted</span>`) {
		t.Fatalf("missing EN none-omitted summary")
	}
	if !strings.Contains(prEN, `data-mode="omitted"`) || !strings.Contains(prEN, `<span data-i="omittedFilter">Omitted</span> <em>0</em>`) {
		t.Fatalf("missing EN omitted filter")
	}
	_, idxBody, _ := strings.Cut(idxEN, "<body>")
	idxBody, _, _ = strings.Cut(idxBody, "<script>")
	if strings.Contains(idxBody, `pr-summary`) || strings.Contains(idxBody, `data-mode="omitted"`) || strings.Contains(idxBody, `data-omitted=`) {
		t.Fatalf("full index.html should not contain compact-only summary or filter")
	}
	// Error card without pictures must not be marked omitted.
	if strings.Contains(prEN, `data-status="error" data-omitted="1"`) {
		t.Fatalf("error without pictures marked omitted")
	}

	// Partial omitted (--pr-max-images 2 -> skips 3-image changed card, includes new+deleted = 2/5 shown, 3 omitted, 1 omitted card) in JA.
	if err := run([]string{"compare", "--out", "ja-part", "--lang", "ja", "--pr-max-images", "2", "a", "b"}); err == nil || !strings.Contains(err.Error(), "incomplete") {
		t.Fatalf("expected incomplete error for bad.png, got %v", err)
	}
	prJA := prFile(t, "ja-part/pr.html")
	sJA := results(t, "ja-part").PR
	if sJA.EligibleImages != 5 || sJA.IncludedImages != 2 || sJA.OmittedImages != 3 || sJA.OmittedCards != 1 || sJA.BodyBytes != len(prJA) {
		t.Fatalf("unexpected JA partial stats %+v", sJA)
	}
	if !strings.Contains(prJA, `<strong>2/5</strong><span data-i="prShown">枚表示、</span><strong>3</strong><span data-i="prOmitted">枚省略</span>`) {
		t.Fatalf("missing JA partial summary")
	}
	if !strings.Contains(prJA, `<span data-i="omittedFilter">省略画像</span> <em>1</em>`) {
		t.Fatalf("missing JA omitted filter count")
	}
	_, prJABody, _ := strings.Cut(prJA, "<body>")
	prJABody, _, _ = strings.Cut(prJABody, "<script>")
	if strings.Count(prJABody, `data-omitted="1"`) != 1 {
		t.Fatalf("expected 1 omitted sidebar row, got %d", strings.Count(prJABody, `data-omitted="1"`))
	}

	// All omitted (3-image changed card only, --pr-max-images 1 -> 0/3 shown, 3 omitted).
	rAllOmitted := report{Cards: []card{
		{ID: "only.png", Status: "changed", Pictures: []picture{
			{Label: "Before", Small: data("png", []byte{1})},
			{Label: "After", Small: data("png", []byte{2})},
			{Label: "Diff", Small: data("png", []byte{3})},
		}},
	}}
	check(t, os.MkdirAll("all-omitted", 0755))
	check(t, rAllOmitted.savePR("all-omitted", "ja", "", &prOptions{MaxBytes: defaultPRBytes, MaxImages: 1}))
	prAllOm := prFile(t, "all-omitted/pr.html")
	if !strings.Contains(prAllOm, `<strong>0/3</strong><span data-i="prShown">枚表示、</span><strong>3</strong><span data-i="prOmitted">枚省略</span>`) {
		t.Fatalf("missing all-omitted summary")
	}

	// No eligible images (only unchanged + error without pictures).
	rNoElig := report{
		Counts: counts{Unchanged: 1, Error: 1},
		Cards: []card{
			{ID: "same.png", Status: "unchanged"},
			{ID: "err.png", Status: "error", Error: "failed"},
		},
	}
	check(t, os.MkdirAll("no-elig", 0755))
	check(t, rNoElig.savePR("no-elig", "en", "", &prOptions{MaxBytes: defaultPRBytes}))
	prNoElig := prFile(t, "no-elig/pr.html")
	_, prNoEligBody, _ := strings.Cut(prNoElig, "<body>")
	prNoEligBody, _, _ = strings.Cut(prNoEligBody, "<script>")
	if !strings.Contains(prNoEligBody, `<span data-i="prNoImages">No eligible images</span>`) || strings.Contains(prNoEligBody, `data-omitted="1"`) {
		t.Fatalf("unexpected no-eligible summary")
	}
}

func TestSidebarShortName(t *testing.T) {
	setup(t)
	r := report{
		Counts: counts{New: 4},
		Cards: []card{
			{ID: "plain.png", Status: "new"},
			{ID: "dir/a/dup.png", Status: "new"},
			{ID: "dir/b/dup.png", Status: "new"},
			{ID: "画面/サブ/ホーム.png", Status: "new"},
		},
	}
	check(t, os.MkdirAll("names", 0755))
	check(t, r.saveLanguage("names", "ja", ""))
	for _, f := range []string{"names/index.html", "names/pr.html"} {
		body := prFile(t, f)
		// Plain name renders directly without sr-only wrapper.
		if !strings.Contains(body, `<span class="item-name">plain.png</span>`) {
			t.Fatalf("%s: plain name mismatch", f)
		}
		// Slash-separated duplicate names show filename visually and full path in sr-only, title, data-search, and h2.
		for _, full := range []string{"dir/a/dup.png", "dir/b/dup.png"} {
			if !strings.Contains(body, `<span class="item-name"><span class="sr-only">`+full+`</span><span aria-hidden="true">dup.png</span></span>`) {
				t.Fatalf("%s: missing short name for %s", f, full)
			}
			if !strings.Contains(body, `title="`+full+`"`) || !strings.Contains(body, `<h2>`+full+`</h2>`) {
				t.Fatalf("%s: missing full path metadata for %s", f, full)
			}
		}
		// Unicode path.
		if !strings.Contains(body, `<span class="item-name"><span class="sr-only">画面/サブ/ホーム.png</span><span aria-hidden="true">ホーム.png</span></span>`) {
			t.Fatalf("%s: missing unicode short name", f)
		}
	}
}

func TestNoImageUpscaleMarkup(t *testing.T) {
	setup(t)
	// Synthetic 1080x189 wide image (triggers PR thumbnail downscale) and small 40x20 PNG.
	rng := rand.New(rand.NewSource(1080))
	wide := image.NewNRGBA(image.Rect(0, 0, 1080, 189))
	_, err := rng.Read(wide.Pix)
	check(t, err)
	for j := 3; j < len(wide.Pix); j += 4 {
		wide.Pix[j] = 255
	}
	var wb bytes.Buffer
	check(t, png.Encode(&wb, wide))
	check(t, write("b/wide.png", wb.Bytes()))
	fixture(t, "b/small.png", 40, 20, 7)
	check(t, write("a/manifest.json", []byte(`{"Scope":"directory","Complete":true,"Items":[]}`)))

	check(t, run([]string{"compare", "--out", "out", "a", "b"}))
	for _, f := range []string{"out/index.html", "out/pr.html"} {
		body := prFile(t, f)
		if !strings.Contains(body, "img{display:block;width:auto;max-width:100%;height:auto;margin:auto;") {
			t.Fatalf("%s: missing intrinsic-width img CSS", f)
		}
		if !strings.Contains(body, "dialog img{width:auto;height:auto;max-width:none;cursor:zoom-out}") {
			t.Fatalf("%s: missing natural-resolution dialog img CSS", f)
		}
		if strings.Contains(body, "clientWidth*2") {
			t.Fatalf("%s: should not upscale dialog zoom with clientWidth*2", f)
		}
		if !strings.Contains(body, "1080 × 189 px") || !strings.Contains(body, "40 × 20 px") {
			t.Fatalf("%s: missing original-dimension captions", f)
		}
	}
}
