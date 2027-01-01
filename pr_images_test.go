package main

import (
	"bytes"
	"encoding/base64"
	"html"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math/rand"
	"strconv"
	"strings"
	"testing"
)

func TestPRImageBounds(t *testing.T) {
	for flag, limit := range map[string]int{"--pr-max-width": 8192, "--pr-max-height": 8192, "--pr-jpeg-quality": 100} {
		for _, value := range []string{"-1", "0", strconv.Itoa(limit + 1), "bad"} {
			err := run([]string{"compare", flag, value, "a", "b"})
			if err == nil || !strings.Contains(err.Error(), flag[1:]) {
				t.Fatalf("%s %s: %v", flag, value, err)
			}
		}
	}
}

func TestPRImageEncoding(t *testing.T) {
	for _, tc := range []struct{ w, h, width, height int }{
		{800, 2400, 120, 360}, {8192, 8, 256, 1}, {8, 8192, 1, 360}, {96, 128, 96, 128}, {1, 1, 0, 0},
	} {
		img := image.NewNRGBA(image.Rect(0, 0, tc.w, tc.h))
		_, err := rand.New(rand.NewSource(42)).Read(img.Pix)
		check(t, err)
		var raw bytes.Buffer
		check(t, png.Encode(&raw, img))
		c := card{Status: "new"}
		check(t, c.add("After", img, raw.Bytes(), prImages{MaxWidth: 256, MaxHeight: 360, JPEGQuality: 90}))
		p := c.Pictures[0]
		if p.Full != data("png", raw.Bytes()) {
			t.Fatal("original changed")
		}
		if tc.width == 0 {
			if p.Small != p.Full {
				t.Fatal("small PNG converted")
			}
			continue
		}
		b, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(string(p.Small), "data:image/jpeg;base64,"))
		check(t, err)
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(b))
		check(t, err)
		if cfg.Width != tc.width || cfg.Height != tc.height {
			t.Fatalf("%+v got %dx%d", tc, cfg.Width, cfg.Height)
		}
	}
}

func TestPRQualityAndOriginal(t *testing.T) {
	setup(t)
	check(t, write("a/manifest.json", []byte(`{"Scope":"directory","Complete":true,"Items":[]}`)))
	img := image.NewGray(image.Rect(0, 0, 128, 128))
	_, err := rand.New(rand.NewSource(17)).Read(img.Pix)
	check(t, err)
	var raw bytes.Buffer
	check(t, png.Encode(&raw, img))
	check(t, write("b/test.png", raw.Bytes()))
	var index string
	for _, q := range []string{"1", "90", "100", "native"} {
		args := []string{"compare", "--out", q}
		if q == "native" {
			args = append(args, "--pr-original-images")
		} else {
			args = append(args, "--pr-jpeg-quality", q)
		}
		check(t, run(append(args, "a", "b")))
		full := prFile(t, q+"/index.html")
		expected := data("png", raw.Bytes())
		if !strings.Contains(html.UnescapeString(full), string(expected)) || index != "" && index != full {
			t.Fatal("full report changed")
		}
		index = full
		// At quality 100 the JPEG is larger than this grayscale PNG.
		if q == "1" || q == "90" {
			var b bytes.Buffer
			quality, _ := strconv.Atoi(q)
			rgba := image.NewRGBA(img.Rect)
			draw.Draw(rgba, img.Rect, img, image.Point{}, draw.Src)
			check(t, jpeg.Encode(&b, rgba, &jpeg.Options{Quality: quality}))
			expected = data("jpeg", b.Bytes())
		}
		if !strings.Contains(html.UnescapeString(prFile(t, q+"/pr.html")), string(expected)) {
			t.Fatalf("wrong encoding at %s", q)
		}
	}
}
