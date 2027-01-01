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
