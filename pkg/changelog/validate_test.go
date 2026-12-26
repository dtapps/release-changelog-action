package changelog

import (
	"errors"
	"io"
	"strings"
	"testing"
)

type fakeRepository struct {
	tags       []string
	commits    []Commit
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
func (f *fakeRepository) Log(base string, noMerges bool) ([]Commit, error) {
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
	version, _ := ParseVersion("v1.0.0")
	body, base, count, err := buildChangelog(repo, version, "", "", 50, "")
	if err != nil || body != "首次发布" || base != "" || count != 0 || repo.logCalls != 0 {
		t.Fatalf("buildChangelog() = %q, %q, %d, %v", body, base, count, err)
	}
}

func TestBuildChangelogFirstReleaseCustomText(t *testing.T) {
	repo := &fakeRepository{}
	version, _ := ParseVersion("v1.0.0")
	body, _, _, err := buildChangelog(repo, version, "", "", 50, "🎉 这是第一个版本，感谢支持！")
	if err != nil || body != "🎉 这是第一个版本，感谢支持！" {
		t.Fatalf("buildChangelog() = %q, %v", body, err)
	}
}

func TestBuildChangelogFallsBackToMergeCommits(t *testing.T) {
	repo := &fakeRepository{tags: []string{"v1.0.0"}}
	version, _ := ParseVersion("v1.0.1")
	body, base, count, err := buildChangelog(repo, version, "", "", 50, "")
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
		commits: []Commit{{SHA: strings.Repeat("b", 40), Short: "bbbbbbb", Subject: "fix(core): 修复问题", Author: "dtapps"}},
	}
	version, _ := ParseVersion("v1.1.0-rc.2")
	body, base, count, err := buildChangelog(repo, version, "https://github.com/dtapps/app", "https://github.com/dtapps/app/commit", 50, "")
	if err != nil || base != "v1.1.0-rc.1" || count != 1 || repo.logBase != base {
		t.Fatalf("buildChangelog() = %q, %q, %d, %v", body, base, count, err)
	}
	if !strings.Contains(body, "[[`bbbbbbb`](https://github.com/dtapps/app/commit/"+strings.Repeat("b", 40)+")]") {
		t.Fatalf("body = %q", body)
	}
}

func TestBuildChangelogPropagatesFailures(t *testing.T) {
	version, _ := ParseVersion("v1.0.1")
	if _, _, _, err := buildChangelog(&fakeRepository{listErr: errors.New("tags failed")}, version, "", "", 50, ""); err == nil {
		t.Fatal("expected list error")
	}
	if _, _, _, err := buildChangelog(&fakeRepository{tags: []string{"v1.0.0"}, logErr: errors.New("log failed")}, version, "", "", 50, ""); err == nil {
		t.Fatal("expected log error")
	}
}

func TestRenderChangelogSortsGroupsAndLimitsPerGroup(t *testing.T) {
	commits := []Commit{
		{SHA: "1", Short: "1111111", Subject: "test: z", Author: "a"},
		{SHA: "2", Short: "2222222", Subject: "feat(api): z", Author: "b"},
		{SHA: "3", Short: "3333333", Subject: "feat(api): a", Author: "c"},
		{SHA: "4", Short: "4444444", Subject: "feat(ui): b", Author: "d"},
		{SHA: "5", Short: "5555555", Subject: "普通提交", Author: "e"},
	}
	body, err := renderChangelog(commits, "v1.0.0", "v1.0.1", "https://github.com/dtapps/app", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []string{"### Features", "api:** a", "### Others", "普通提交", "### Tests", "z (a)", "另有 2 条提交未列出"}
	last := -1
	for _, want := range wantOrder {
		index := strings.Index(body, want)
		if index <= last {
			t.Fatalf("missing or out of order %q:\n%s", want, body)
		}
		last = index
	}
	if strings.Contains(body, "ui:** b") || !strings.Contains(body, "，完整记录见 [提交历史](https://github.com/dtapps/app/compare/v1.0.0...v1.0.1)。") {
		t.Fatalf("body = %q", body)
	}
	if strings.Contains(body, "/commits/") {
		t.Fatalf("不应生成 /commits/ 范围链接: %q", body)
	}
}

func TestRenderChangelogCompareLinkFallsBackToHEAD(t *testing.T) {
	commits := []Commit{
		{SHA: "1", Short: "1111111", Subject: "feat: a", Author: "a"},
		{SHA: "2", Short: "2222222", Subject: "feat: b", Author: "b"},
	}
	body, err := renderChangelog(commits, "v1.0.0", "", "https://github.com/dtapps/app", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "[提交历史](https://github.com/dtapps/app/compare/v1.0.0...HEAD)") {
		t.Fatalf("body = %q", body)
	}
}

func TestBuildChangelogUsesCurrentTagInCompareLink(t *testing.T) {
	repo := &fakeRepository{
		tags:    []string{"v1.0.0"},
		commits: []Commit{{SHA: "1", Short: "1111111", Subject: "feat: a", Author: "a"}, {SHA: "2", Short: "2222222", Subject: "feat: b", Author: "b"}},
	}
	version, _ := ParseVersion("v1.1.0-rc.2")
	body, _, _, err := buildChangelog(repo, version, "https://github.com/dtapps/app", "", 1, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "[提交历史](https://github.com/dtapps/app/compare/v1.0.0...v1.1.0-rc.2)") {
		t.Fatalf("body = %q", body)
	}
}

func TestRenderChangelogFormatMatchesAngularPreset(t *testing.T) {
	commits := []Commit{
		{SHA: "a1", Short: "a1a1a1a", Subject: "feat(api): 添加登录页", Author: "张三"},
		{SHA: "b2", Short: "b2b2b2b", Subject: "fix: 修复启动崩溃", Author: "李四", Body: "Closes #456"},
		{SHA: "c3", Short: "c3c3c3c", Subject: "fix: 修复导出失败", Author: "王五", Body: "PR-URL: #789"},
		{SHA: "d4", Short: "d4d4d4d", Subject: "feat: 支持批量导入 (#999)", Author: "赵六"},
		{SHA: "e5", Short: "e5e5e5e", Subject: "feat!: 重构配置格式", Author: "钱七", Body: "BREAKING CHANGE: 配置文件改为 TOML\n多行说明"},
		{SHA: "f6", Short: "f6f6f6f", Subject: "chore: 更新依赖", Author: "孙八"},
	}
	body, err := renderChangelog(commits, "v1.0.0", "v1.0.1", "https://github.com/o/r", "https://github.com/o/r/commit", 50)
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []string{
		"### Bug Fixes",
		"- [[`b2b2b2b`](https://github.com/o/r/commit/b2)] **-** 修复启动崩溃 (李四) [#456](https://github.com/o/r/issues/456)",
		"- [[`c3c3c3c`](https://github.com/o/r/commit/c3)] **-** 修复导出失败 (王五) [#789](https://github.com/o/r/pull/789)",
		"### chore",
		"### Features",
		"- [[`d4d4d4d`](https://github.com/o/r/commit/d4)] **-** 支持批量导入 (#999) (赵六) [#999](https://github.com/o/r/issues/999)",
		"- [[`a1a1a1a`](https://github.com/o/r/commit/a1)] **- api:** 添加登录页 (张三)",
		"### Others",
		"- [[`e5e5e5e`](https://github.com/o/r/commit/e5)] **-** feat!: 重构配置格式 (钱七)",
		"### BREAKING CHANGES",
		"* 配置文件改为 TOML\n多行说明",
	}
	last := -1
	for _, want := range wantOrder {
		index := strings.Index(body, want)
		if index <= last {
			t.Fatalf("missing or out of order %q:\n%s", want, body)
		}
		last = index
	}
	if !strings.Contains(body, "- [[`e5e5e5e`](https://github.com/o/r/commit/e5)] **-** feat!: 重构配置格式 (钱七)") {
		t.Fatalf("feat!: 应作为无类型提交出现在 Others 分组并带完整标题：\n%s", body)
	}
}

func TestParseCommitsHandlesPipesAndUnicode(t *testing.T) {
	commits := parseCommits("\n" + strings.Repeat("a", 40) + "\x00aaaaaaa\x00fix: a|b 中文\x00作者\x00提交说明\x00")
	if len(commits) != 1 || commits[0].Subject != "fix: a|b 中文" || commits[0].Author != "作者" || commits[0].Body != "提交说明" {
		t.Fatalf("commits = %+v", commits)
	}
}

func TestParseCommitSubject(t *testing.T) {
	for _, tc := range []struct {
		subject, typ, scope, body string
	}{
		{"feat(api): add x", "feat", "api", "add x"},
		{"fix: repair", "fix", "", "repair"},
		// angular preset 不识别带感叹号的 feat!:，整行作为无类型提交的描述
		{"feat(api)!: add x", "", "", "feat(api)!: add x"},
		{"http://example.com", "", "", "http://example.com"},
		{"not a type: still subject", "", "", "not a type: still subject"},
	} {
		typ, scope, body := parseCommitSubject(tc.subject)
		if typ != tc.typ || scope != tc.scope || body != tc.body {
			t.Errorf("parseCommitSubject(%q) = %q, %q, %q", tc.subject, typ, scope, body)
		}
	}
}
