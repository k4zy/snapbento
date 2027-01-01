package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const maxPublishHTML = maxPRBytes

var (
	repoPattern     = regexp.MustCompile(`^[a-zA-Z0-9](-?[a-zA-Z0-9])*/[a-zA-Z0-9_.-]{1,100}$`)
	shaPattern      = regexp.MustCompile(`^[a-fA-F0-9]{40}$`)
	artifactPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,230}$`)
	digits          = regexp.MustCompile(`^[0-9]+$`)
)

func readPublishHTML(path string) (string, error) {
	invalid := errors.New("expected a regular, nonempty UTF-8 .html file up to 1 MiB (1048576 bytes)")
	info, err := os.Lstat(path)
	if err != nil || !strings.EqualFold(filepath.Ext(path), ".html") || !info.Mode().IsRegular() || info.Size() > maxPublishHTML {
		return "", invalid
	}
	f, err := os.Open(path)
	if err != nil {
		return "", invalid
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return "", invalid
	}
	data, err := io.ReadAll(io.LimitReader(f, maxPublishHTML+1))
	if err != nil || len(data) > maxPublishHTML || len(bytes.TrimSpace(data)) == 0 || !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return "", invalid
	}
	return string(data), nil
}

type publisher struct {
	client       http.Client
	token        string
	path         string
	requiredRepo string
	repoID       int64
}

type artifactContent struct {
	Type   string `json:"type"`
	Body   string `json:"body"`
	Commit string `json:"commit_oid"`
}

type publishedArtifact struct {
	artifactContent
	Number int64  `json:"number"`
	Name   string `json:"name"`
}

func publish(args []string, transport http.RoundTripper, out io.Writer) error {
	fs := flag.NewFlagSet("publish", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	repo := fs.String("repo", os.Getenv("GITHUB_REPOSITORY"), "")
	pr := fs.String("pr", "", "")
	sameRepo := fs.Bool("same-repo-only", false, "")
	head := fs.String("head", "", "")
	path := fs.String("html", "", "")
	name := fs.String("name", "snapbento", "")
	if err := fs.Parse(args); errors.Is(err, flag.ErrHelp) {
		_, err = fmt.Fprintln(out, "usage: bnt publish [--repo OWNER/REPO] --pr N --head FULL_SHA --html FILE.html [--name NAME] [--same-repo-only]\n--same-repo-only requires the PR head and base to match the target repository before and after upload.\nDefaults: GITHUB_REPOSITORY and snapbento. Set GH_TOKEN or GITHUB_TOKEN with Pull requests write permission.")
		return err
	} else if err != nil || fs.NArg() != 0 {
		return errors.New("invalid arguments, see bnt publish --help")
	}
	owner, project, _ := strings.Cut(*repo, "/")
	if !repoPattern.MatchString(*repo) || len(owner) > 39 || project == "." || project == ".." {
		return errors.New("invalid --repo or GITHUB_REPOSITORY")
	}
	n, err := strconv.ParseInt(*pr, 10, 64)
	if err != nil || n <= 0 || !digits.MatchString(*pr) {
		return errors.New("--pr must be a positive number")
	}
	if !shaPattern.MatchString(*head) {
		return errors.New("--head requires a full 40-digit hex SHA")
	}
	if !artifactPattern.MatchString(*name) || digits.MatchString(*name) {
		return errors.New("invalid artifact --name")
	}
	token := os.Getenv("GH_TOKEN")
	if token == "" {
		token = os.Getenv("GITHUB_TOKEN")
	}
	if strings.TrimSpace(token) == "" {
		return errors.New("set GH_TOKEN or GITHUB_TOKEN with Pull requests write permission")
	}
	body, err := readPublishHTML(*path)
	if err != nil {
		return err
	}
	p := publisher{
		client: http.Client{Transport: transport, Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		token:  token, path: fmt.Sprintf("https://api.github.com/repos/%s/pulls/%d", *repo, n),
	}
	if *sameRepo {
		p.requiredRepo = *repo
	}
	want := artifactContent{"embedded_html", body, strings.ToLower(*head)}
	if err = p.checkHead(want.Commit); err != nil {
		return fmt.Errorf("before upload: %w", err)
	}
	var result struct {
		Number int64 `json:"number"`
	}
	if err = p.request("/artifacts/"+*name, &want, &result); err != nil {
		return fmt.Errorf("upload unconfirmed: %w", err)
	}
	if result.Number <= 0 {
		return errors.New("upload unconfirmed: missing valid artifact number")
	}
	var response struct {
		publishedArtifact
		Artifact *publishedArtifact `json:"artifact"`
	}
	if err = p.request(fmt.Sprintf("/artifacts/%d?per_page=1", result.Number), nil, &response); err != nil {
		return fmt.Errorf("artifact read-back: %w", err)
	}
	got := response.publishedArtifact
	if response.Artifact != nil {
		got = *response.Artifact
	}
	if got.artifactContent != want || got.Name != *name || got.Number != result.Number {
		return errors.New("artifact read-back mismatch")
	}
	if err = p.checkHead(want.Commit); err != nil {
		return fmt.Errorf("after upload: %w", err)
	}
	_, err = fmt.Fprintf(out, "https://github.com/%s/pull/%d/artifacts/%d\n", *repo, n, result.Number)
	return err
}

func (p *publisher) checkHead(sha string) error {
	var pr struct {
		State string
		Head  struct {
			SHA  string
			Repo json.RawMessage
		}
		Base json.RawMessage
	}
	if err := p.request("", nil, &pr); err != nil {
		return err
	}
	if pr.State != "open" {
		return errors.New("PR is not open")
	}
	if !strings.EqualFold(pr.Head.SHA, sha) {
		return errors.New("PR head mismatch")
	}
	if p.requiredRepo != "" {
		type repository struct {
			ID       int64
			FullName string `json:"full_name"`
		}
		var head repository
		var base struct{ Repo repository }
		matches := func(r repository) bool {
			return r.ID > 0 && repoPattern.MatchString(r.FullName) && strings.EqualFold(r.FullName, p.requiredRepo)
		}
		if json.Unmarshal(pr.Head.Repo, &head) != nil || json.Unmarshal(pr.Base, &base) != nil ||
			!matches(head) || !matches(base.Repo) || head.ID != base.Repo.ID ||
			(p.repoID != 0 && head.ID != p.repoID) {
			return errors.New("--same-repo-only: cannot verify PR head and base against target repository")
		}
		p.repoID = head.ID
	}
	return nil
}

func (p *publisher) request(suffix string, upload *artifactContent, dst any) error {
	method := http.MethodGet
	var body io.Reader
	if upload != nil {
		method = http.MethodPut
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(upload); err != nil {
			return errors.New("cannot encode artifact")
		}
		body = &buf
	}
	req, err := http.NewRequest(method, p.path+suffix, body)
	if err != nil {
		return errors.New("invalid GitHub request")
	}
	req.Header.Set("Authorization", "Bearer "+p.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2026-03-10")
	if upload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := p.client.Do(req)
	if err != nil {
		return errors.New("GitHub request failed or timed out")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 && !(upload != nil && res.StatusCode == 201) {
		return fmt.Errorf("GitHub HTTP %d", res.StatusCode)
	}
	// JSON escapes can expand one input byte into six; read-back may
	// include both the current artifact and one retained version.
	limit := 1 << 20
	if suffix != "" {
		limit += 12 * maxPublishHTML
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, int64(limit+1)))
	if err != nil || len(data) > limit || !utf8.Valid(data) || json.Unmarshal(data, dst) != nil {
		return errors.New("invalid or oversized GitHub response")
	}
	return nil
}
