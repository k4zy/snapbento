package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func maestroSnapshot(t *testing.T, ok bool, args ...string) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "candidate")
	err := run(append([]string{"maestro", "-suite", "shop", "-out", out}, args...))
	if (err == nil) != ok {
		t.Fatalf("success=%v: %v", ok, err)
	}
	b, e := os.ReadFile(filepath.Join(out, "manifest.json"))
	check(t, e)
	var m manifest
	check(t, json.Unmarshal(b, &m))
	if m.Complete != ok || m.Scope != "maestro shop" || strings.Contains(string(b), "PRIVATE") || (!ok && len(m.Problems) == 0) {
		t.Fatalf("%s", b)
	}
	return out
}

func TestMaestroImport(t *testing.T) {
	png, e := os.ReadFile("testdata/before/phone.png")
	check(t, e)
	src := t.TempDir()
	test := func(ok bool, names ...string) string {
		args := []string{"-from", src, "-passed"}
		for _, n := range names {
			args = append(args, "-expect", n)
		}
		return maestroSnapshot(t, ok, args...)
	}
	test(false, "phone.png")
	check(t, os.WriteFile(filepath.Join(src, "phone.png"), png, 0600))
	test(false)
	for _, p := range []string{"../phone.png", "/phone.png", "a\\phone.png", "./phone.png", "a/../phone.png", "phone.png", "PHONE.png", "other.png"} {
		test(false, "phone.png", p)
	}
	maestroSnapshot(t, false, "-from", src, "-expect", "phone.png")
	check(t, os.Mkdir(filepath.Join(src, "nested"), 0700))
	other := filepath.Join(src, "nested", "phone.png")
	check(t, os.WriteFile(other, png, 0600))
	test(false, "phone.png")
	out := test(true, "phone.png", "nested/phone.png")
	if run([]string{"maestro", "-from", src, "-passed", "-out", out, "-suite", "shop", "-expect", "phone.png"}) == nil {
		t.Fatal("reused output")
	}
	check(t, os.WriteFile(other, []byte("broken"), 0600))
	test(false, "phone.png", "nested/phone.png")
	if runtime.GOOS != "windows" {
		check(t, os.WriteFile(other, png, 0600))
		check(t, os.Symlink(t.TempDir(), filepath.Join(src, "escape")))
		test(false, "phone.png", "nested/phone.png")
	}
}

func TestMaestroAliases(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink privileges vary")
	}
	src := t.TempDir()
	data, e := os.ReadFile("testdata/before/phone.png")
	check(t, e)
	original := filepath.Join(src, "original.png")
	check(t, os.WriteFile(original, data, 0600))
	link := filepath.Join(t.TempDir(), "linked")
	check(t, os.Symlink(src, link))
	maestroSnapshot(t, false, "-from", link, "-passed", "-expect", "original.png")
	check(t, os.Link(original, filepath.Join(src, "alias.png")))
	maestroSnapshot(t, false, "-from", src, "-passed", "-expect", "original.png", "-expect", "alias.png")
}

func TestMaestroRunner(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX fake")
	}
	dir := t.TempDir()
	flow := filepath.Join(dir, "shop $(exit 1).yaml")
	check(t, os.WriteFile(flow, nil, 0600))
	args := []string{"-flow", flow, "-device", "emulator-5680", "-expect", "phone.png"}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FLOW", flow)
	check(t, os.WriteFile(filepath.Join(dir, "maestro"), []byte(`#!/bin/sh
set -eu
[ "$MAESTRO_CLI_NO_ANALYTICS" = 1 ] && [ "$MAESTRO_CLI_ANALYSIS_NOTIFICATION_DISABLED" = true ] || exit 2
[ "$#" = 6 ] && [ "$1" = --device=emulator-5680 ] && [ "$2" = test ] && [ "$3" = --flatten-debug-output ] && [ "$6" = "$FLOW" ] || exit 3
root=${5#--test-output-dir=}
[ "$root" != "$5" ] && [ ! -e "$root" ] || exit 4
mkdir -p "$root/screenshots"
echo PRIVATE >&2
echo PRIVATE > "$root/commands.json"
if [ "$MODE" = empty ]; then exit 0; fi
cp testdata/after/phone.png "$root/screenshots/phone.png"
[ "$MODE" = pass ]
`), 0700))
	t.Setenv("MODE", "pass")
	maestroSnapshot(t, false, args...)
	check(t, os.WriteFile(flow, []byte("flow"), 0600))
	after := maestroSnapshot(t, true, args...)
	before := maestroSnapshot(t, true, "-from", "testdata/before", "-passed", "-expect", "phone.png")
	compareTo := func(path string, ok bool) {
		out := filepath.Join(t.TempDir(), "review")
		err := run([]string{"compare", "-out", out, before, path})
		if (err == nil) != ok {
			t.Fatalf("compare: %v", err)
		}
		b, e := os.ReadFile(filepath.Join(out, "results.json"))
		check(t, e)
		var r report
		check(t, json.Unmarshal(b, &r))
		if r.Counts.Deleted != 0 || strings.Contains(string(b), "PRIVATE") || ok && (r.Counts.Changed != 1 || r.Cards[0].ID != "phone.png") {
			t.Fatalf("%+v", r.Counts)
		}
	}
	compareTo(after, true)
	for _, mode := range []string{"fail", "empty"} {
		t.Setenv("MODE", mode)
		compareTo(maestroSnapshot(t, false, args...), false)
	}
}
