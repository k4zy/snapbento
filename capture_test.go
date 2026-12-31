package main

import (
	"bytes"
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
		if mode == "listGlobal" {
			fmt.Fprintln(os.Stderr, "LOCAL_STDERR_CANARY")
			fmt.Print(`{"success":false,"globalError":"LIST_SECRET_CANARY"}`)
			os.Exit(1)
		}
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
	fmt.Fprintln(os.Stderr, "LOCAL_STDERR_CANARY")
	switch mode {
	case "renderGlobal":
		r.GlobalError = "RENDER_SECRET_CANARY"
	case "issue":
		r.Results[0].Issues = []struct{ Severity, Message string }{{"ERROR", "ISSUE_SECRET_CANARY"}}
	}
	json.NewEncoder(os.Stdout).Encode(r)
	if mode == "renderExit" {
		os.Exit(13)
	}
}

func installFakeAndroid(t *testing.T) string {
	t.Helper()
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
	return dir
}

func TestCapture(t *testing.T) {
	dir := installFakeAndroid(t)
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
	if _, e := os.Stat("injected"); !os.IsNotExist(e) {
		t.Fatal("shell expansion")
	}
	if run([]string{"capture", "-target", ":app@debug;bad", "-out", filepath.Join(dir, "new")}) == nil {
		t.Fatal("unsafe target")
	}
}

func TestAndroidDiagnosticsStayLocal(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "snapbento.exe")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	installFakeAndroid(t)
	for _, tc := range []struct{ mode, stage, secret string }{
		{"listGlobal", "list", "LIST_SECRET_CANARY"},
		{"renderGlobal", "render", "RENDER_SECRET_CANARY"},
		{"issue", "render", "ISSUE_SECRET_CANARY"},
	} {
		t.Run(tc.mode, func(t *testing.T) {
			t.Setenv("FAKE_MODE", tc.mode)
			dir := t.TempDir()
			snapshot := filepath.Join(dir, "snapshot")
			review := filepath.Join(dir, "review")
			read := func(base, name string) string {
				t.Helper()
				b, err := os.ReadFile(filepath.Join(base, name))
				check(t, err)
				return string(b)
			}
			failCLI := func(args ...string) string {
				t.Helper()
				cmd := exec.Command(bin, args...)
				var stdout, stderr bytes.Buffer
				cmd.Stdout, cmd.Stderr = &stdout, &stderr
				if err := cmd.Run(); err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 {
					t.Fatalf("expected exit 1: %v", err)
				}
				if strings.Contains(stdout.String()+stderr.String(), "CANARY") {
					t.Errorf("%s leaked diagnostics to console", args[0])
				}
				return stderr.String()
			}
			stderr := failCLI("capture", "-target", ":app@debug", "-out", snapshot)
			raw := tc.stage + ".json"
			if !strings.Contains(read(snapshot, raw), tc.secret) || !strings.Contains(read(snapshot, tc.stage+".log"), "LOCAL_STDERR_CANARY") {
				t.Fatal("missing local diagnostics")
			}
			manifestJSON := read(snapshot, "manifest.json")
			if strings.Contains(manifestJSON, "CANARY") || !strings.Contains(manifestJSON, `"Complete": false`) {
				t.Error("expected sanitized incomplete manifest")
			}
			if !strings.Contains(stderr, raw) || !strings.Contains(manifestJSON, raw) {
				t.Error("missing local file reference")
			}
			failCLI("compare", "-out", review, snapshot, snapshot)
			for _, name := range []string{"index.html", "pr.html", "results.json"} {
				if strings.Contains(read(review, name), "CANARY") {
					t.Errorf("diagnostics leaked into %s", name)
				}
			}
		})
	}
}

// Manual import also normalizes list failures, even if render.json exists.
func TestImportListDiagnostic(t *testing.T) {
	dir := t.TempDir()
	check(t, write(filepath.Join(dir, "list.json"), []byte(`{"success":false,"globalError":"IMPORT_CANARY"}`)))
	check(t, write(filepath.Join(dir, "render.json"), []byte(`{"success":false}`)))
	err := run([]string{"android", ":app@debug", dir})
	if err == nil || strings.Contains(err.Error(), "CANARY") || !strings.Contains(err.Error(), "list.json") {
		t.Fatal("expected sanitized list failure")
	}
	b, e := os.ReadFile(filepath.Join(dir, "manifest.json"))
	check(t, e)
	if bytes.Contains(b, []byte("CANARY")) {
		t.Fatal("manual import leaked list diagnostic")
	}
}
