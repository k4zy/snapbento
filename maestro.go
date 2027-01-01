package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

func maestro(args []string) error {
	f := flag.NewFlagSet("bnt maestro", flag.ContinueOnError)
	flow := f.String("flow", "", "trusted Maestro flow YAML")
	device := f.String("device", "", "single Maestro device ID")
	from := f.String("from", "", "existing single-run screenshots directory")
	passed := f.Bool("passed", false, "confirm imported run succeeded and used fresh output")
	suite := f.String("suite", "", "stable suite name")
	out := f.String("out", "", "new snapshot directory")
	var paths []string
	f.Func("expect", "expected relative PNG path (repeat for each screenshot)", func(p string) error { paths = append(paths, p); return nil })
	if err := f.Parse(args); err != nil {
		return err
	}
	runFlow := *flow != "" && *from == "" && !*passed && strings.TrimSpace(*device) != "" && !strings.Contains(*device, ",")
	importRun := *from != "" && *flow == "" && *device == ""
	validSuite := valid(*suite) && len(*suite) <= 240 && strings.TrimSpace(*suite) != "" && strings.IndexFunc(*suite, unicode.IsControl) < 0
	if f.NArg() != 0 || *out == "" || !validSuite || (!runFlow && !importRun) {
		return errors.New("expected -suite NAME -out NEW_DIR -expect NAME.png ... and either -flow FILE -device ID or -from DIR [-passed]")
	}
	dir, err := filepath.Abs(*out)
	if err != nil {
		return err
	}
	if err = os.Mkdir(dir, 0700); err != nil {
		return err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer root.Close()
	m := manifest{Scope: "maestro " + *suite, Items: []entry{}}
	captureErr := func() error {
		if len(paths) == 0 || len(paths) > maxItems {
			return errors.New("expected 1 to 500 screenshots")
		}
		slices.Sort(paths)
		for i, p := range paths {
			if !valid("images/"+p) || !strings.HasSuffix(p, ".png") || strings.IndexFunc(p, unicode.IsControl) >= 0 {
				return errors.New("unsafe or invalid expected PNG path")
			}
			for _, prev := range paths[:i] {
				if strings.EqualFold(prev, p) {
					return errors.New("duplicate expected screenshot")
				}
			}
		}
		input := *from
		if *flow != "" {
			var e error
			input, e = runMaestro(*flow, *device, dir)
			if e != nil {
				return e
			}
		} else if !*passed {
			return errors.New("unconfirmed Maestro run (use -passed only for fresh successful output)")
		}
		return importMaestro(input, local{root}, paths, &m)
	}()
	if captureErr != nil {
		m.Problems = []string{captureErr.Error()}
	} else {
		m.Complete = true
	}
	if err = saveCapture(dir, local{root}, m); err != nil {
		return err
	}
	fmt.Printf("complete capture: %d images in %s\n", len(m.Items), dir)
	return nil
}

func runMaestro(flow, device, dir string) (string, error) {
	path, err := filepath.Abs(flow)
	if err != nil {
		return "", err
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return "", errors.New("expected nonempty regular Maestro flow")
	}
	raw, err := os.MkdirTemp(filepath.Dir(dir), ".maestro-run-")
	if err != nil {
		return "", err
	}
	fmt.Fprintln(os.Stderr, "local Maestro diagnostics:", raw)
	log, err := os.OpenFile(filepath.Join(raw, "runner.log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return "", err
	}
	artifacts := filepath.Join(raw, "artifacts")
	cmd := exec.Command("maestro", "--device="+device, "test", "--flatten-debug-output", "--debug-output="+raw, "--test-output-dir="+artifacts, path)
	// Keep a local screenshot run independent of optional Maestro analytics.
	cmd.Env = append(os.Environ(), "MAESTRO_CLI_NO_ANALYTICS=1", "MAESTRO_CLI_ANALYSIS_NOTIFICATION_DISABLED=true")
	cmd.Stdout, cmd.Stderr = log, log
	err = errors.Join(cmd.Run(), log.Close())
	if errors.Is(err, exec.ErrNotFound) {
		return "", errors.New("maestro not found on PATH")
	}
	if err != nil {
		return "", errors.New("Maestro failed (see local runner.log)")
	}
	// Maestro 2.0.10 resolves takeScreenshot paths under this fixed child.
	info, err = os.Lstat(artifacts)
	if err != nil || !info.IsDir() {
		return "", errors.New("missing or unsafe Maestro artifacts")
	}
	return filepath.Join(artifacts, "screenshots"), nil
}

func importMaestro(input string, dst local, paths []string, m *manifest) error {
	info, err := os.Lstat(filepath.Clean(input))
	if err != nil || !info.IsDir() {
		return errors.New("expected regular Maestro output directory")
	}
	root, err := os.OpenRoot(filepath.Clean(input))
	if err != nil {
		return err
	}
	defer root.Close()
	src := local{root}
	names, err := src.names()
	if err != nil {
		return errors.New("unsafe or unreadable Maestro inventory")
	}
	var pngs []string
	for _, p := range names {
		if strings.EqualFold(filepath.Ext(p), ".png") {
			pngs = append(pngs, p)
		}
	}
	slices.Sort(pngs)
	if !slices.Equal(paths, pngs) {
		return errors.New("missing or unexpected Maestro screenshots (check -expect and local artifacts)")
	}
	// Keep source paths out of the snapshot even on partial copy failure.
	var inventory manifest
	for _, p := range paths {
		inventory.Items = append(inventory.Items, entry{ID: p, Path: p})
	}
	inventory.checkPaths(src, names)
	var limits budget
	for _, item := range inventory.Items {
		if item.Error != "" {
			return errors.New("invalid or aliased Maestro image")
		}
		_, b, e := limits.decode(src, item.Path)
		if e != nil {
			return fmt.Errorf("invalid Maestro PNG %q: %w", item.Path, e)
		}
		dest := "images/" + item.Path
		if e = dst.MkdirAll(filepath.Dir(dest), 0700); e != nil {
			return e
		}
		f, e := dst.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		_, e = f.Write(b)
		if e = errors.Join(e, f.Close()); e != nil {
			return e
		}
		m.Items = append(m.Items, entry{ID: item.ID, Path: dest})
	}
	return nil
}
