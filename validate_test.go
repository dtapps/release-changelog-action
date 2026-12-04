package main

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type fakeRepository struct {
	tags       []string
	commits    []commit
	logBase    string
	noMerges   bool
	logCalls   int
	listErr    error
	logErr     error
	fetchErr   error
	fetchCalls int
}

func (f *fakeRepository) ListTags() ([]string, error) { return f.tags, f.listErr }
func (f *fakeRepository) HeadCommit() (string, error) { return strings.Repeat("a", 40), nil }
func (f *fakeRepository) FetchTags() error {
	f.fetchCalls++
	return f.fetchErr
}
func (f *fakeRepository) FetchHistory(io.Writer) {}
func (f *fakeRepository) Log(base string, noMerges bool) ([]commit, error) {
	f.logBase = base
	f.noMerges = noMerges
	f.logCalls++
	return f.commits, f.logErr
}

func TestGroupNamePassesThroughUnknownType(t *testing.T) {
	if got := groupName("wip"); got != "wip" {
		t.Fatalf("groupName() = %q", got)
	}
}

func TestBuildChangelogFirstRelease(t *testing.T) {
	repo := &fakeRepository{}
	version, _ := parseVersion("v1.0.0")
	body, base, count, err := buildChangelog(repo, version, "", "", 50)
	if err != nil || body != "首次发布" || base != "" || count != 0 || repo.logCalls != 0 {
		t.Fatalf("buildChangelog() = %q, %q, %d, %v", body, base, count, err)
	}
}

func TestBuildChangelogFallsBackToMergeCommits(t *testing.T) {
	repo := &fakeRepository{tags: []string{"v1.0.0"}}
	version, _ := parseVersion("v1.0.1")
	body, base, count, err := buildChangelog(repo, version, "", "", 50)
	if err != nil || base != "v1.0.0" || count != 0 || repo.logCalls != 2 {
		t.Fatalf("buildChangelog() = %q, %q, %d, %v; repo=%+v", body, base, count, err, repo)
	}
	if !strings.Contains(body, "没有新提交") {
		t.Fatalf("body = %q", body)
	}
}

func TestBuildChangelogUsesSelectedBase(t *testing.T) {
	repo := &fakeRepository{
		tags:    []string{"v1.0.0", "v1.1.0-rc.1", "v1.1.0-beta.9"},
		commits: []commit{{SHA: strings.Repeat("b", 40), Short: "bbbbbbb", Subject: "fix(core): 修复问题", Author: "dtapps"}},
	}
	version, _ := parseVersion("v1.1.0-rc.2")
	body, base, count, err := buildChangelog(repo, version, "https://github.com/dtapps/app", "https://github.com/dtapps/app/commit", 50)
	if err != nil || base != "v1.1.0-rc.1" || count != 1 || repo.logBase != base {
		t.Fatalf("buildChangelog() = %q, %q, %d, %v", body, base, count, err)
	}
	if !strings.Contains(body, "[bbbbbbb](https://github.com/dtapps/app/commit/"+strings.Repeat("b", 40)+")") {
		t.Fatalf("body = %q", body)
	}
}

func TestBuildChangelogPropagatesFailures(t *testing.T) {
	version, _ := parseVersion("v1.0.1")
	if _, _, _, err := buildChangelog(&fakeRepository{listErr: errors.New("tags failed")}, version, "", "", 50); err == nil {
		t.Fatal("expected list error")
	}
	if _, _, _, err := buildChangelog(&fakeRepository{tags: []string{"v1.0.0"}, logErr: errors.New("log failed")}, version, "", "", 50); err == nil {
		t.Fatal("expected log error")
	}
}

func TestRenderChangelogSortsGroupsAndLimitsPerGroup(t *testing.T) {
	commits := []commit{
		{SHA: "1", Short: "1111111", Subject: "test: z", Author: "a"},
		{SHA: "2", Short: "2222222", Subject: "feat(api): z", Author: "b"},
		{SHA: "3", Short: "3333333", Subject: "feat(api): a", Author: "c"},
		{SHA: "4", Short: "4444444", Subject: "feat(ui): b", Author: "d"},
		{SHA: "5", Short: "5555555", Subject: "普通提交", Author: "e"},
	}
	body, err := renderChangelog(commits, "v1.0.0", "https://github.com/dtapps/app", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []string{"### Features", "api: a", "### Other", "普通提交", "### Tests", "test: z", "另有 2 条提交未列出"}
	last := -1
	for _, want := range wantOrder {
		index := strings.Index(body, want)
		if index <= last {
			t.Fatalf("missing or out of order %q:\n%s", want, body)
		}
		last = index
	}
	if strings.Contains(body, "ui: b") || !strings.Contains(body, "https://github.com/dtapps/app/commits/v1.0.0..HEAD") {
		t.Fatalf("body = %q", body)
	}
}

func TestParseCommitsHandlesPipesAndUnicode(t *testing.T) {
	commits := parseCommits("\n" + strings.Repeat("a", 40) + "\x00aaaaaaa\x00fix: a|b 中文\x00作者\x00")
	if len(commits) != 1 || commits[0].Subject != "fix: a|b 中文" || commits[0].Author != "作者" {
		t.Fatalf("commits = %+v", commits)
	}
}

func TestParseCommitSubject(t *testing.T) {
	for _, tc := range []struct {
		subject, typ, scope, body string
	}{
		{"feat(api)!: add x", "feat", "api", "add x"},
		{"fix: repair", "fix", "", "repair"},
		{"http://example.com", "other", "", "http://example.com"},
		{"not a type: still subject", "other", "", "not a type: still subject"},
	} {
		typ, scope, body := parseCommitSubject(tc.subject)
		if typ != tc.typ || scope != tc.scope || body != tc.body {
			t.Errorf("parseCommitSubject(%q) = %q, %q, %q", tc.subject, typ, scope, body)
		}
	}
}
