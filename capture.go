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
)

func capture(args []string) error {
	flags := flag.NewFlagSet("bnt capture", flag.ContinueOnError)
	target := flags.String("target", "", "Android :module@variant")
	out := flags.String("out", "", "new snapshot directory")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || !validTarget(*target) || *out == "" {
		return errors.New("expected bnt capture -target :module@variant -out NEW_DIR")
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
	src := local{root}
	list, listErr := previewCommand(src, "list", *target, "--all")
	var methods []string
	if listErr == nil {
		methods, listErr = renderMethods(list)
	}
	if listErr != nil {
		return saveCapture(dir, src, manifest{
			Scope: "android " + *target, Complete: false, Items: []entry{},
			Problems: []string{listErr.Error()},
		})
	}
	methods = append(methods, "--output="+filepath.Join(dir, "images"))
	render, renderErr := previewCommand(src, "render", *target, methods...)
	m := normalize(*target, dir, list, render)
	// Even a successful JSON payload cannot override a process failure.
	if renderErr != nil {
		m.Complete = false
		m.Problems = append(m.Problems, renderErr.Error())
	}
	if err = saveCapture(dir, src, m); err != nil {
		return err
	}
	fmt.Printf("complete capture: %d images in %s\n", len(m.Items), dir)
	return nil
}

func renderMethods(list listing) ([]string, error) {
	if !list.Success || list.GlobalError != "" || len(list.Previews) == 0 {
		return nil, errors.New(listFailure)
	}
	if len(list.Previews) > maxItems {
		return nil, errors.New("too many previews (see list.json)")
	}
	var args []string
	for _, p := range list.Previews {
		if strings.TrimSpace(p.MethodFqn) == "" || strings.ContainsAny(p.MethodFqn, "\x00\r\n") {
			return nil, errors.New("invalid preview method (see list.json)")
		}
		args = append(args, "--fqn="+p.MethodFqn)
	}
	slices.Sort(args)
	return slices.Compact(args), nil
}

func previewCommand(src local, stage, target string, options ...string) (listing, error) {
	name := stage + ".json"
	out, err := src.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return listing{}, err
	}
	log, err := src.OpenFile(stage+".log", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		out.Close()
		return listing{}, err
	}
	args := append([]string{"--no-metrics", "preview", stage, target}, options...)
	cmd := exec.Command("android", append(args, "--format=json")...)
	cmd.Stdout, cmd.Stderr = out, log
	runErr := errors.Join(cmd.Run(), out.Close(), log.Close())
	payload, parseErr := readListing(src, name)
	if errors.Is(runErr, exec.ErrNotFound) {
		return payload, fmt.Errorf("android preview %s: android not found on PATH", stage)
	}
	if runErr != nil {
		return payload, fmt.Errorf("android preview %s failed (see %s and %s.log)", stage, name, stage)
	}
	if parseErr != nil {
		return listing{}, fmt.Errorf("invalid preview %s output (see %s and %s.log)", stage, name, stage)
	}
	return payload, nil
}
