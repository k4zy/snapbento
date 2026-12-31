package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	for _, v := range []string{"dev", "v0.1.0"} {
		bin := filepath.Join(t.TempDir(), "snapbento.exe")
		args := []string{"build", "-o", bin}
		if v != "dev" {
			args = append(args, "-ldflags", "-X main.version="+v)
		}
		if out, e := exec.Command("go", args...).CombinedOutput(); e != nil {
			t.Fatalf("%v: %s", e, out)
		}
		out, e := exec.Command(bin, "--version").CombinedOutput()
		check(t, e)
		if string(out) != v+"\n" {
			t.Fatalf("version: %q", out)
		}
	}
}

// Execute this test binary as a standalone fake Android CLI.
func TestMain(m *testing.M) {
	if os.Getenv("SNAPBENTO_TEST_ANDROID") == "1" {
		fakeAndroid()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

const method = "a.Card $(touch injected)"

func fakeAndroid() {
	args := os.Args[1:]
	mode := os.Getenv("FAKE_MODE")
	if len(args) < 6 || args[0] != "--no-metrics" || args[1] != "preview" || args[3] != ":app@debug" || args[len(args)-1] != "--format=json" {
		os.Exit(10)
	}
	if args[2] == "list" && slices.Equal(args[4:6], []string{"--all", "--format=json"}) {
		if mode == "badJSON" {
			fmt.Print("{")
			return
		}
		if mode == "empty" {
			fmt.Print(`{"success":true,"previews":[]}`)
			return
		}
		json.NewEncoder(os.Stdout).Encode(listing{Success: true, Previews: []preview{{MethodFqn: "z.Card"}, {MethodFqn: method, Name: "day"}, {MethodFqn: method, Name: "night"}}})
		if mode == "listExit" {
			os.Exit(11)
		}
		return
	}
	if args[2] != "render" || len(args) != 8 || args[4] != "--fqn="+method || args[5] != "--fqn=z.Card" || !strings.HasPrefix(args[6], "--output=") {
		os.Exit(12)
	}
	dir := strings.TrimPrefix(args[6], "--output=")
	if err := os.Mkdir(dir, 0700); err != nil {
		panic(err)
	}
	b, err := os.ReadFile("testdata/before/phone.png")
	if err != nil {
		panic(err)
	}
	r := listing{Success: true}
	for i, f := range []string{method, method, "z.Card"} {
		if mode == "partial" && i == 2 {
			break
		}
		path := filepath.Join(dir, fmt.Sprintf("card%d_0.png", i))
		if err := write(path, b); err != nil {
			panic(err)
		}
		r.Results = append(r.Results, result{MethodFqn: f, PreviewID: fmt.Sprintf("%s_%d", f, i), ImagePath: path})
	}
	json.NewEncoder(os.Stdout).Encode(r)
	if mode == "renderExit" {
		os.Exit(13)
	}
}

func TestCapture(t *testing.T) {
	dir := t.TempDir()
	exe, e := os.Executable()
	check(t, e)
	data, e := os.ReadFile(exe)
	check(t, e)
	name := "android"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	check(t, os.WriteFile(filepath.Join(dir, name), data, 0700))
	t.Setenv("PATH", dir)
	t.Setenv("SNAPBENTO_TEST_ANDROID", "1")
	for _, mode := range []string{"ok", "listExit", "badJSON", "empty", "partial", "renderExit"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("FAKE_MODE", mode)
			out := filepath.Join(dir, mode+" space")
			args := []string{"capture", "-target", ":app@debug", "-out", out}
			err := run(args)
			b, e := os.ReadFile(filepath.Join(out, "manifest.json"))
			check(t, e)
			var m manifest
			check(t, json.Unmarshal(b, &m))
			ok := mode == "ok"
			if m.Complete != ok || (err == nil) != ok || (!ok && len(m.Problems) == 0) {
				t.Fatalf("%v: %+v", err, m)
			}
			if ok && (len(m.Items) != 3 || strings.Contains(string(b), dir)) {
				t.Fatal(string(b))
			}
			if mode == "listExit" || mode == "empty" || mode == "badJSON" {
				if _, e = os.Stat(filepath.Join(out, "render.json")); !os.IsNotExist(e) {
					t.Fatal("render ran")
				}
			}
			if run(args) == nil {
				t.Fatal("reused output")
			}
		})
	}
	if _, e = os.Stat("injected"); !os.IsNotExist(e) {
		t.Fatal("shell expansion")
	}
	if run([]string{"capture", "-target", ":app@debug;bad", "-out", filepath.Join(dir, "new")}) == nil {
		t.Fatal("unsafe target")
	}
}
