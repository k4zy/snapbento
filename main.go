package main

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

var version = "dev"

//go:embed LICENSE
var licenseText string

func write(path string, b []byte) error {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0644)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	return errors.Join(e, f.Close())
}

const usage = "usage: bnt --version | bnt --license | bnt capture -target :module@variant -out DIR | bnt maestro -h | bnt android :module@variant DIR | bnt compare [flags] BEFORE AFTER | bnt publish [--repo OWNER/REPO] --pr N --head SHA --html FILE [--name NAME] [--same-repo-only]"

func run(args []string) error {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h" || args[0] == "help") {
		fmt.Println(usage)
		return nil
	}
	if len(args) == 1 && (args[0] == "--version" || args[0] == "version") {
		fmt.Println(version)
		return nil
	}
	if len(args) == 1 && args[0] == "--license" {
		fmt.Print(licenseText)
		return nil
	}
	if len(args) > 0 && args[0] == "publish" {
		return publish(args[1:], nil, os.Stdout)
	}
	if len(args) > 0 && args[0] == "maestro" {
		return maestro(args[1:])
	}
	if len(args) > 0 && args[0] == "capture" {
		return capture(args[1:])
	}
	if len(args) == 3 && args[0] == "android" {
		return android(args[2], args[1])
	}
	if len(args) == 0 || args[0] != "compare" {
		return errors.New(usage)
	}
	flags := flag.NewFlagSet("bnt compare", flag.ContinueOnError)
	ref := flags.String("git", "", "read BEFORE from this git ref")
	allowMissing := flags.Bool("allow-missing-baseline", false, "treat an absent Git baseline directory as empty")
	merge := flags.Bool("merge-base", false, "use common ancestor with HEAD")
	out := flags.String("out", "review", "new output directory")
	lang := flags.String("lang", "auto", "report language: auto, en or ja")
	titleJA := flags.String("title-ja", "", "optional Japanese report heading")
	title := flags.String("title", "Visual review", "report heading")
	pr := prFlags(flags)
	if e := flags.Parse(args[1:]); e != nil {
		return e
	}
	if err := pr.validate(); err != nil {
		return err
	}
	if *lang != "auto" && *lang != "ja" && *lang != "en" {
		return errors.New("-lang must be auto, en or ja")
	}
	if flags.NArg() != 2 || (*merge && *ref == "") || len(*title) > 240 || len(*titleJA) > 240 {
		return errors.New("expected BEFORE AFTER, -merge-base requires -git")
	}
	a, closeA, e := openBaseline(flags.Arg(0), *ref, *merge, *allowMissing)
	if e != nil {
		return e
	}
	defer closeA()
	b, closeB, e := openInput(flags.Arg(1), "", false)
	if e != nil {
		return e
	}
	defer closeB()
	report, e := compare(a, b, pr.images)
	if e != nil {
		return e
	}
	report.Title = *title
	if e = os.Mkdir(*out, 0755); e != nil {
		return e
	}
	if e = report.savePR(filepath.Clean(*out), *lang, *titleJA, pr); e != nil {
		return e
	}
	fmt.Printf("%+v\n", report.Counts)
	if report.Counts.Error > 0 || len(report.Problems) > 0 {
		return errors.New("review incomplete, see report")
	}
	return nil
}

func main() {
	if e := run(os.Args[1:]); e != nil && !errors.Is(e, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
