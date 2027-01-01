package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
)

type publishTransport func(*http.Request) (*http.Response, error)

func (f publishTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

const testSHA = "0123456789abcdef0123456789abcdef01234567"
const testHTML = "<html>日本語 & private-report\r\n<script>throw 1</script></html>"

func publishArgs(t *testing.T) []string {
	setup(t)
	t.Setenv("GITHUB_REPOSITORY", "owner/repo")
	t.Setenv("GITHUB_TOKEN", "secret-token")
	t.Setenv("GH_TOKEN", "")
	check(t, write("pr.html", []byte(testHTML)))
	return []string{"--pr", "12", "--head", testSHA, "--html", "pr.html"}
}

func TestPublishInvalid(t *testing.T) {
	args := publishArgs(t)
	check(t, write("bad.html", []byte{255}))
	check(t, write("large.html", nil))
	check(t, os.Truncate("large.html", maxPublishHTML+1))
	check(t, os.Symlink("pr.html", "link.html"))
	check(t, os.Mkdir("dir.html", 0755))
	never := publishTransport(func(*http.Request) (*http.Response, error) { t.Fatal("unexpected request"); return nil, nil })
	for _, bad := range []string{"--repo a/..", "--repo a/b/c", "--repo -a/b", "--repo a/b?x", "--repo a%2Fb/c", "--pr 0", "--pr -1", "--pr +2", "--head abc", "--head " + strings.Repeat("z", 40), "--name 012", "--name ../bad", "--name a#b", "--name " + strings.Repeat("x", 232), "--html missing.html", "--html dir.html", "--html bad.html", "--html large.html", "--html link.html", "--token secret-token"} {
		if err := publish(append(args, strings.Fields(bad)...), never, io.Discard); err == nil || strings.Contains(err.Error(), "secret-token") {
			t.Errorf("validation failed for %s", bad)
		}
	}
	t.Setenv("GITHUB_TOKEN", "")
	if err := publish(args, never, io.Discard); err == nil {
		t.Fatal("missing token accepted")
	}
}

func TestPublish(t *testing.T) {
	args := publishArgs(t)
	for _, tc := range []struct {
		scenario string
		calls    int
		failure  string
	}{
		{"same", 4, ""},
		{"default fork", 4, ""},
		{"changed repo", 4, "after upload"},
		{"late fork", 4, "after upload"},
		{"fork", 1, "before upload: --same-repo-only"},
		{"null head", 1, "before upload: --same-repo-only"},
		{"null base", 1, "before upload: --same-repo-only"},
		{"missing", 1, "before upload: --same-repo-only"},
		{"different ID", 1, "before upload: --same-repo-only"},
		{"wrong head", 1, "before upload: --same-repo-only"},
		{"wrong base", 1, "before upload: --same-repo-only"},
		{"renamed", 1, "before upload: --same-repo-only"},
		{"zero ID", 1, "before upload: --same-repo-only"},
		{"bad ID", 1, "before upload: --same-repo-only"},
		{"created", 4, ""},
		{"updated", 4, ""},
		{"closed", 1, "not open"},
		{"stale", 1, "head mismatch"},
		{"race", 4, "after upload"},
		{"redirect", 2, "307"},
		{"denied", 2, "403"},
		{"no number", 2, "number"},
		{"bad JSON", 3, "invalid"},
		{"large", 1, "oversized"},
		{"body", 3, "mismatch"},
		{"name", 3, "mismatch"},
		{"commit_oid", 3, "mismatch"},
		{"type", 3, "mismatch"},
		{"read failure", 3, "404"},
	} {
		t.Run(tc.scenario, func(t *testing.T) {
			const path = "/repos/owner/repo/pulls/12"
			name, token := "snapbento", "secret-token"
			flags := args
			const targetRepo = `{"id":42,"full_name":"Owner/Repo"}`
			const fork = `{"id":43,"full_name":"other/repo"}`
			head, base := targetRepo, targetRepo
			switch tc.scenario {
			case "fork", "default fork":
				head = fork
			case "null head":
				head = "null"
			case "null base":
				base = "null"
			case "different ID":
				head = `{"id":43,"full_name":"owner/repo"}`
			case "wrong head":
				head = `{"id":42,"full_name":"other/repo"}`
			case "wrong base":
				base = `{"id":42,"full_name":"other/repo"}`
			case "renamed":
				head = `{"id":42,"full_name":"owner/new"}`
				base = head
			case "zero ID":
				head = `{"id":0,"full_name":"owner/repo"}`
				base = head
			case "bad ID":
				head = `{"id":"42","full_name":"owner/repo"}`
			case "same", "changed repo", "late fork":
			default:
				head, base = "", ""
			}
			if (head != "" && tc.scenario != "default fork") || tc.scenario == "missing" {
				flags = append(args, "--same-repo-only")
			}
			if tc.scenario == "updated" {
				name, token = "custom-name", "preferred-secret"
				t.Setenv("GH_TOKEN", token)
				flags = append(args, "--name", name, "--repo", "owner/repo")
			}
			want := map[string]string{"type": "embedded_html", "commit_oid": testSHA, "body": testHTML}
			steps := []string{"GET " + path, "PUT " + path + "/artifacts/" + name, "GET " + path + "/artifacts/7?per_page=1", "GET " + path}
			calls := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer "+token || r.Header.Get("Accept") != "application/vnd.github+json" || r.Header.Get("X-GitHub-Api-Version") != "2026-03-10" {
					t.Error("wrong headers")
				}
				switch r.URL.Path {
				case path:
					state, sha := "open", testSHA
					if tc.scenario == "closed" {
						state = "closed"
					}
					if tc.scenario == "stale" || tc.scenario == "race" && r.Header.Get("X-Test-Step") == "4" {
						sha = "other"
					}
					if tc.scenario == "large" {
						fmt.Fprint(w, strings.Repeat(" ", 1<<20), `{"state":"open"}`)
						return
					}
					if head != "" {
						h, b := head, base
						if r.Header.Get("X-Test-Step") == "4" {
							switch tc.scenario {
							case "changed repo":
								h = `{"id":99,"full_name":"owner/repo"}`
								b = h
							case "late fork":
								h = fork
							}
						}
						fmt.Fprintf(w, `{"state":%q,"head":{"sha":%q,"repo":%s},"base":{"repo":%s}}`, state, sha, h, b)
						return
					}
					fmt.Fprintf(w, `{"state":%q,"head":{"sha":%q}}`, state, sha)
				case path + "/artifacts/" + name:
					var got map[string]string
					if json.NewDecoder(r.Body).Decode(&got) != nil || len(got) != 3 || r.Header.Get("Content-Type") != "application/json" {
						t.Error("wrong PUT format")
					}
					for k, v := range want {
						if got[k] != v {
							t.Errorf("wrong %s", k)
						}
					}
					switch tc.scenario {
					case "redirect":
						w.Header().Set("Location", "https://example.invalid/secret-token")
						w.WriteHeader(307)
						return
					case "denied":
						http.Error(w, token+testHTML, 403)
						return
					case "no number":
						fmt.Fprint(w, `{"id":7}`)
						return
					case "created":
						w.WriteHeader(201)
					}
					fmt.Fprint(w, `{"number":7}`)
				default:
					if tc.scenario == "bad JSON" {
						fmt.Fprint(w, token+testHTML)
						return
					}
					if tc.scenario == "read failure" {
						http.Error(w, token+testHTML, 404)
						return
					}
					data := map[string]any{"name": name, "number": 7}
					for k, v := range want {
						data[k] = v
					}
					if _, ok := data[tc.scenario]; ok {
						data[tc.scenario] = "tampered"
					}
					if tc.scenario == "created" {
						data = map[string]any{"artifact": data}
					}
					json.NewEncoder(w).Encode(data)
				}
			}))
			defer server.Close()
			target, err := url.Parse(server.URL)
			check(t, err)
			transport := publishTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls > len(steps) || r.URL.Scheme != "https" || r.URL.Host != "api.github.com" || r.Method+" "+r.URL.RequestURI() != steps[calls-1] {
					t.Fatal("unexpected request")
				}
				local := r.Clone(r.Context())
				local.URL.Scheme, local.URL.Host = target.Scheme, target.Host
				local.Header.Set("X-Test-Step", fmt.Sprint(calls))
				return server.Client().Transport.RoundTrip(local)
			})
			var out bytes.Buffer
			err = publish(flags, transport, &out)
			if calls != tc.calls {
				t.Fatalf("got %d calls", calls)
			}
			if tc.failure == "" {
				check(t, err)
				if out.String() != "https://github.com/owner/repo/pull/12/artifacts/7\n" {
					t.Error("wrong link")
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.failure) || out.Len() != 0 || strings.Contains(err.Error(), token) || strings.Contains(err.Error(), "private-report") {
				t.Error("expected sanitized failure")
			}
		})
	}
}
