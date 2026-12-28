package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dtapps/release-changelog-action/pkg/changelog"
)

// runGitCmd 在指定目录执行 git 命令，用于搭建临时测试仓库。
func runGitCmd(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.CommandContext(context.Background(), "git", args...) // #nosec G204 -- 测试辅助固定执行 git 子命令，参数由测试代码构造。
	command.Dir = dir
	command.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=tester", "GIT_AUTHOR_EMAIL=tester@example.com",
		"GIT_COMMITTER_NAME=tester", "GIT_COMMITTER_EMAIL=tester@example.com",
		"GIT_TERMINAL_PROMPT=0")
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		t.Fatalf("git %s: %v: %s", strings.Join(args, " "), err, stderr.String())
	}
	return stdout.String()
}

// newTestRepo 创建一个带 v1.2.2 Tag 和一个 feat 提交的临时 Git 仓库。
func newTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGitCmd(t, "", "init", "-q", "--initial-branch=main", dir)
	runGitCmd(t, dir, "commit", "-q", "--allow-empty", "-m", "chore: init")
	runGitCmd(t, dir, "tag", "v1.2.2")
	runGitCmd(t, dir, "commit", "-q", "--allow-empty", "-m", "feat: add demo")
	return dir
}

func clearInputEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{
		"INPUT_MODE", "INPUT_VERSION", "INPUT_WORKSPACE", "INPUT_OUT_FILE",
		"INPUT_REPO_URL", "INPUT_DOWNLOAD_BASE", "INPUT_STABLE_URL",
		"INPUT_COMMIT_URL", "INPUT_COMMIT", "INPUT_BUILD_TIME", "INPUT_ARTIFACT_DIR",
		"INPUT_ARTIFACT_LAYOUT", "INPUT_ARTIFACT_EXCLUDE", "INPUT_ARTIFACT_EXCLUDE_PREFIX",
		"INPUT_DOWNLOAD_ICONS", "INPUT_CHANGELOG_LIMIT", "INPUT_FETCH_TAGS", "INPUT_FETCH_HISTORY",
		"INPUT_CONFIG_FILE", "INPUT_FIRST_RELEASE",
		"GITHUB_WORKSPACE", "GITHUB_SERVER_URL", "GITHUB_REPOSITORY", "GITHUB_SHA", "GITHUB_OUTPUT",
	} {
		t.Setenv(key, "")
	}
}

func TestRunPrintsTimeInfoToStderr(t *testing.T) {
	clearInputEnv(t)
	t.Setenv("TZ", "UTC")
	var stdout, stderr bytes.Buffer
	if err := run(&stdout, &stderr); err == nil {
		t.Fatal("run() should fail without required inputs")
	}
	if !strings.Contains(stderr.String(), "当前时间: ") || !strings.Contains(stderr.String(), "UTC (Z)") {
		t.Fatalf("stderr = %q, want timezone info", stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
}

func TestPrintSettings(t *testing.T) {
	cfg := settings{
		mode:                  modeChangelog,
		workspace:             "/workspace",
		outFile:               "/workspace/release_body.md",
		artifactLayout:        "single",
		artifactExclude:       []string{"App-linux-amd64.tar.gz"},
		artifactExcludePrefix: []string{"App-debug"},
		downloadIcons:         []string{"virustotal"},
		changelogLimit:        50,
		fetchTags:             true,
		fetchHistory:          true,
	}
	version, _ := changelog.ParseVersion("v1.2.3")
	var output bytes.Buffer
	printSettings(&output, cfg, version)
	for _, want := range []string{
		"输入参数:",
		"mode=changelog",
		"version=v1.2.3",
		"workspace=/workspace",
		"out_file=/workspace/release_body.md",
		"changelog_limit=50",
		"artifact_exclude=App-linux-amd64.tar.gz",
		"artifact_exclude_prefix=App-debug",
		"download_icons=virustotal",
		"fetch_tags=true",
		"fetch_history=true",
	} {
		if !strings.Contains(output.String(), want) {
			t.Errorf("printSettings() missing %q: %s", want, output.String())
		}
	}
}

func TestPrintSettingsEscapesMultilineFirstRelease(t *testing.T) {
	cfg := settings{
		mode:           modeChangelog,
		workspace:      "/workspace",
		outFile:        "/workspace/release_body.md",
		artifactLayout: "single",
		changelogLimit: 50,
		fetchTags:      true,
		fetchHistory:   true,
		firstRelease:   "第一行\n第二行",
	}
	version, _ := changelog.ParseVersion("v1.2.3")
	var output bytes.Buffer
	printSettings(&output, cfg, version)
	// 多行文案应以 %q 形式转义为单行日志，换行符显示为 \n 且不产生额外裸行。
	if !strings.Contains(output.String(), `first_release="第一行\n第二行"（首次发布正文）`) {
		t.Errorf("printSettings() should escape newlines: %q", output.String())
	}
	if strings.Count(output.String(), "\n") != strings.Count("输入参数:\nmode=\nversion=\nconfig_file=\nworkspace=\nout_file=\nrepo_url=\ndownload_base=\nstable_url=\ncommit_url=\ncommit=\nbuild_time=\nartifact_dir=\nartifact_layout=\nartifact_exclude=\nartifact_exclude_prefix=\ndownload_icons=\nchangelog_limit=\nfetch_tags=\nfetch_history=\nfirst_release=\n", "\n") {
		t.Errorf("printSettings() should print exactly one line per setting: %q", output.String())
	}
}

func TestRunChangelogEndToEnd(t *testing.T) {
	clearInputEnv(t)
	t.Setenv("TZ", "UTC")
	workspace := newTestRepo(t)
	t.Setenv("INPUT_MODE", "changelog")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	t.Setenv("INPUT_WORKSPACE", workspace)
	t.Setenv("INPUT_OUT_FILE", filepath.Join(workspace, "body.md")) // 绝对路径分支
	t.Setenv("INPUT_FETCH_TAGS", "false")
	t.Setenv("INPUT_FETCH_HISTORY", "false")
	outputPath := filepath.Join(t.TempDir(), "gh_output")
	t.Setenv("GITHUB_OUTPUT", outputPath)

	var stdout, stderr bytes.Buffer
	if err := run(&stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "### Features") || !strings.Contains(stdout.String(), "**-** add demo (tester)") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "输入参数:") {
		t.Fatalf("stderr = %q", stderr.String())
	}
	outputs, err := os.ReadFile(outputPath) // #nosec G304 -- outputPath 来自 t.TempDir()，由测试代码构造。
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"version=v1.2.3", "previous_tag=v1.2.2", "commit_count=1"} {
		if !strings.Contains(string(outputs), want) {
			t.Errorf("outputs missing %q:\n%s", want, outputs)
		}
	}
}

func TestRunReleaseEndToEnd(t *testing.T) {
	clearInputEnv(t)
	t.Setenv("TZ", "UTC")
	workspace := newTestRepo(t)
	artifactDir := filepath.Join(workspace, "dist")
	if err := os.MkdirAll(artifactDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(artifactDir, "App-linux-amd64.tar.gz"), []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("INPUT_MODE", "release")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	t.Setenv("INPUT_WORKSPACE", workspace)
	t.Setenv("INPUT_REPO_URL", "https://github.com/dtapps/app")
	t.Setenv("INPUT_ARTIFACT_DIR", "dist")
	t.Setenv("INPUT_FETCH_TAGS", "false")
	t.Setenv("INPUT_FETCH_HISTORY", "false")
	outputPath := filepath.Join(t.TempDir(), "gh_output")
	t.Setenv("GITHUB_OUTPUT", outputPath)

	var stdout, stderr bytes.Buffer
	if err := run(&stdout, &stderr); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout.String(), "App-linux-amd64.tar.gz") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	outputs, err := os.ReadFile(outputPath) // #nosec G304 -- outputPath 来自 t.TempDir()，由测试代码构造。
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(outputs), "artifact_count=1") {
		t.Fatalf("outputs = %s", outputs)
	}
}

func TestRunIssueAndDiscussionsEndToEnd(t *testing.T) {
	for _, mode := range []string{"issue", "discussions"} {
		t.Run(mode, func(t *testing.T) {
			clearInputEnv(t)
			t.Setenv("TZ", "UTC")
			workspace := newTestRepo(t)
			t.Setenv("INPUT_MODE", mode)
			t.Setenv("INPUT_VERSION", "v1.2.3")
			t.Setenv("INPUT_WORKSPACE", workspace)
			t.Setenv("INPUT_REPO_URL", "https://github.com/dtapps/app")
			t.Setenv("INPUT_FETCH_TAGS", "false")
			t.Setenv("INPUT_FETCH_HISTORY", "false")
			outputPath := filepath.Join(t.TempDir(), "gh_output")
			t.Setenv("GITHUB_OUTPUT", outputPath)

			var stdout, stderr bytes.Buffer
			if err := run(&stdout, &stderr); err != nil {
				t.Fatal(err)
			}
			out := stdout.String()
			infoIndex := strings.Index(out, "## 发布信息")
			contentIndex := strings.Index(out, "### Features")
			if infoIndex < 0 || contentIndex < 0 || infoIndex > contentIndex {
				t.Fatalf("stdout = %q", out)
			}
			if strings.Contains(out, "## 下载") || strings.Contains(out, "## 校验") {
				t.Fatalf("%s 模式不应包含下载/校验: %q", mode, out)
			}
			outputs, err := os.ReadFile(outputPath) // #nosec G304 -- outputPath 来自 t.TempDir()，由测试代码构造。
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(outputs), "artifact_count=0") || !strings.Contains(string(outputs), "build_time=") || !strings.Contains(string(outputs), "version=v1.2.3") {
				t.Fatalf("outputs = %s", outputs)
			}
		})
	}
}

func TestReadSettingsDefaults(t *testing.T) {
	clearInputEnv(t)
	workspace := t.TempDir()
	t.Setenv("INPUT_MODE", "changelog")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	t.Setenv("GITHUB_WORKSPACE", workspace)
	t.Setenv("GITHUB_SHA", strings.Repeat("a", 40))
	cfg, version, err := readSettings()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.changelogLimit != 50 || !cfg.fetchTags || !cfg.fetchHistory || cfg.artifactLayout != "single" {
		t.Fatalf("defaults = %+v", cfg)
	}
	if strings.Join(cfg.artifactExclude, ",") != "SHA256SUMS,BUILD_TIME,GIT_COMMIT" || strings.Join(cfg.artifactExcludePrefix, ",") != "updater-" {
		t.Fatalf("artifact exclude defaults = %+v", cfg)
	}
	if cfg.workspace != workspace || cfg.commit != strings.Repeat("a", 40) {
		t.Fatalf("GitHub defaults = %+v", cfg)
	}
	if version.Tag != "v1.2.3" || version.Prerelease {
		t.Fatalf("version = %+v", version)
	}
}

func TestReadSettingsArtifactExclude(t *testing.T) {
	clearInputEnv(t)
	workspace := t.TempDir()
	t.Setenv("INPUT_MODE", "changelog")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	t.Setenv("GITHUB_WORKSPACE", workspace)
	configPath := filepath.Join(workspace, ".github")
	if err := os.MkdirAll(configPath, 0o750); err != nil {
		t.Fatal(err)
	}
	content := "artifact_exclude: App-linux-amd64.tar.gz, app-debug\nartifact_exclude_prefix: App-windows-\n"
	if err := os.WriteFile(filepath.Join(configPath, "release-changelog.yml"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, _, err := readSettings()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(cfg.artifactExclude, ",") != "App-linux-amd64.tar.gz,app-debug" || strings.Join(cfg.artifactExcludePrefix, ",") != "App-windows-" {
		t.Fatalf("cfg = %+v", cfg)
	}

	// with 参数整体覆盖配置文件
	t.Setenv("INPUT_ARTIFACT_EXCLUDE", " only-this.zip , ,")
	t.Setenv("INPUT_ARTIFACT_EXCLUDE_PREFIX", "tmp-, debug-")
	cfg, _, err = readSettings()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(cfg.artifactExclude, ",") != "only-this.zip" || strings.Join(cfg.artifactExcludePrefix, ",") != "tmp-,debug-" {
		t.Fatalf("cfg = %+v", cfg)
	}

	// 配置为空字符串时回退默认排除规则
	t.Setenv("INPUT_ARTIFACT_EXCLUDE", "")
	t.Setenv("INPUT_ARTIFACT_EXCLUDE_PREFIX", "")
	if err := os.WriteFile(filepath.Join(configPath, "release-changelog.yml"), []byte("artifact_exclude: \"\"\nartifact_exclude_prefix: \"\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, _, err = readSettings()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(cfg.artifactExclude, ",") != "SHA256SUMS,BUILD_TIME,GIT_COMMIT" || strings.Join(cfg.artifactExcludePrefix, ",") != "updater-" {
		t.Fatalf("cfg = %+v, want default excludes", cfg)
	}
}

func TestReadSettingsRejectsInvalidValues(t *testing.T) {
	clearInputEnv(t)
	t.Setenv("INPUT_MODE", "parse")
	t.Setenv("INPUT_VERSION", "nightly")
	t.Setenv("INPUT_CHANGELOG_LIMIT", "-1")
	t.Setenv("INPUT_ARTIFACT_LAYOUT", "grid")
	t.Setenv("INPUT_FETCH_TAGS", "maybe")
	_, _, err := readSettings()
	if err == nil {
		t.Fatal("readSettings() should fail")
	}
	for _, want := range []string{"INPUT_MODE", "INPUT_VERSION", "INPUT_CHANGELOG_LIMIT", "INPUT_ARTIFACT_LAYOUT", "INPUT_FETCH_TAGS"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error missing %q: %v", want, err)
		}
	}
}

func TestReadSettingsReleaseURLs(t *testing.T) {
	clearInputEnv(t)
	t.Setenv("INPUT_MODE", "release")
	t.Setenv("INPUT_VERSION", "1.2.3-rc.1")
	t.Setenv("GITHUB_SERVER_URL", "https://github.com/")
	t.Setenv("GITHUB_REPOSITORY", "dtapps/release-changelog-action")
	cfg, version, err := readSettings()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"https://github.com/dtapps/release-changelog-action/releases/download/v1.2.3-rc.1",
		"https://github.com/dtapps/release-changelog-action/releases",
		"https://github.com/dtapps/release-changelog-action/commit",
	} {
		found := false
		for _, got := range []string{cfg.downloadBase, cfg.stableURL, cfg.commitURL} {
			found = found || got == want
		}
		if !found {
			t.Errorf("missing URL %q in %+v", want, cfg)
		}
	}
	if !version.Prerelease || version.Channel != "rc" {
		t.Fatalf("version = %+v", version)
	}
}

func TestReadSettingsChangelogCommitURL(t *testing.T) {
	clearInputEnv(t)
	t.Setenv("INPUT_MODE", "changelog")
	t.Setenv("INPUT_VERSION", "1.2.3")
	t.Setenv("GITHUB_SERVER_URL", "https://github.com")
	t.Setenv("GITHUB_REPOSITORY", "o/r")
	cfg, _, err := readSettings()
	if err != nil {
		t.Fatal(err)
	}
	// changelog 模式同样需要提交链接，由 repo_url 自动推导
	if cfg.commitURL != "https://github.com/o/r/commit" {
		t.Fatalf("commitURL = %q", cfg.commitURL)
	}
	if cfg.downloadBase != "" || cfg.stableURL != "" {
		t.Fatalf("changelog 模式不应生成下载/稳定版地址: %+v", cfg)
	}

	// 显式指定的 commit_url 优先，不做覆盖
	t.Setenv("INPUT_COMMIT_URL", "https://commit.example.com/")
	cfg, _, err = readSettings()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.commitURL != "https://commit.example.com" {
		t.Fatalf("commitURL = %q", cfg.commitURL)
	}
}

func TestReadSettingsInputsOverrideGitHubDefaults(t *testing.T) {
	clearInputEnv(t)
	workspace := t.TempDir()
	t.Setenv("INPUT_MODE", "release")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	t.Setenv("INPUT_WORKSPACE", workspace)
	t.Setenv("INPUT_REPO_URL", "https://example.com/repo/")
	t.Setenv("INPUT_COMMIT", strings.Repeat("b", 40))
	t.Setenv("GITHUB_WORKSPACE", t.TempDir())
	t.Setenv("GITHUB_SERVER_URL", "https://github.com")
	t.Setenv("GITHUB_REPOSITORY", "dtapps/app")
	t.Setenv("GITHUB_SHA", strings.Repeat("a", 40))
	cfg, _, err := readSettings()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.workspace != workspace || cfg.repoURL != "https://example.com/repo" || cfg.commit != strings.Repeat("b", 40) {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestReadSettingsAllowsOfflineReleaseURLs(t *testing.T) {
	clearInputEnv(t)
	t.Setenv("INPUT_MODE", "release")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	t.Setenv("INPUT_DOWNLOAD_BASE", "https://example.com/dl")
	t.Setenv("INPUT_COMMIT_URL", "https://example.com/commit")
	cfg, _, err := readSettings()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.repoURL != "" || cfg.stableURL != "" {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestReadSettingsRejectsUnsafeURLs(t *testing.T) {
	clearInputEnv(t)
	t.Setenv("INPUT_MODE", "release")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	t.Setenv("INPUT_REPO_URL", "file:///tmp/repo")
	if _, _, err := readSettings(); err == nil {
		t.Fatal("readSettings() should reject file URL")
	}
}

func TestWriteResultAndOutputs(t *testing.T) {
	clearInputEnv(t)
	dir := t.TempDir()
	outFile := filepath.Join(dir, "body.md")
	if err := os.WriteFile(outFile, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stdout bytes.Buffer
	if err := writeResult(outFile, "首次发布", &stdout); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(outFile) // #nosec G304 -- 路径来自 t.TempDir()。
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "首次发布\n" || !strings.HasPrefix(stdout.String(), "首次发布\n") {
		t.Fatalf("body = %q, stdout = %q", body, stdout.String())
	}
	info, err := os.Stat(outFile)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o044 != 0o044 {
		t.Fatalf("body file mode = %o, want group/other readable", info.Mode().Perm())
	}
	outputPath := filepath.Join(dir, "github-output")
	t.Setenv("GITHUB_OUTPUT", outputPath)
	if err := writeOutputs(map[string]string{"tag": "v1.2.3"}); err != nil {
		t.Fatal(err)
	}
	output, err := os.ReadFile(outputPath) // #nosec G304 -- 路径来自 t.TempDir()。
	if err != nil {
		t.Fatal(err)
	}
	if string(output) != "tag=v1.2.3\n" {
		t.Fatalf("output = %q", output)
	}
}

func TestBodyFileOutputUsesWorkspaceRelativePath(t *testing.T) {
	workspace := filepath.Join(string(filepath.Separator), "github", "workspace")
	for _, tc := range []struct {
		name    string
		outFile string
		want    string
	}{
		{name: "default", outFile: filepath.Join(workspace, "release_body.md"), want: "release_body.md"},
		{name: "nested", outFile: filepath.Join(workspace, "dist", "release_body.md"), want: "dist/release_body.md"},
		{name: "outside workspace", outFile: filepath.Join(string(filepath.Separator), "tmp", "release_body.md"), want: filepath.Join(string(filepath.Separator), "tmp", "release_body.md")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := bodyFileOutput(workspace, tc.outFile); got != tc.want {
				t.Fatalf("bodyFileOutput() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestWriteOutputsRejectsNewline(t *testing.T) {
	clearInputEnv(t)
	t.Setenv("GITHUB_OUTPUT", filepath.Join(t.TempDir(), "github-output"))
	if err := writeOutputs(map[string]string{"tag": "v1.2.3\nvalid=true"}); err == nil {
		t.Fatal("writeOutputs() should reject newline")
	}
}

func TestWriteOutputsOpenFailure(t *testing.T) {
	t.Setenv("GITHUB_OUTPUT", filepath.Join(t.TempDir(), "missing-dir", "github-output"))
	if err := writeOutputs(map[string]string{"tag": "v1.2.3"}); err == nil || !strings.Contains(err.Error(), "打开 GITHUB_OUTPUT 失败") {
		t.Fatalf("err = %v", err)
	}
}

func TestWriteOutputsRequiresGitHubOutput(t *testing.T) {
	clearInputEnv(t)
	if err := writeOutputs(map[string]string{"tag": "v1.2.3"}); err == nil {
		t.Fatal("writeOutputs() should require GITHUB_OUTPUT")
	}
}

func TestReadSettingsDownloadIcons(t *testing.T) {
	clearInputEnv(t)
	t.Setenv("INPUT_MODE", "release")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	t.Setenv("INPUT_REPO_URL", "https://github.com/o/r")
	t.Setenv("INPUT_DOWNLOAD_ICONS", "virustotal, virustotal")
	cfg, _, err := readSettings()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.downloadIcons) != 1 || cfg.downloadIcons[0] != "virustotal" {
		t.Fatalf("downloadIcons = %v", cfg.downloadIcons)
	}
	t.Setenv("INPUT_DOWNLOAD_ICONS", "unknown")
	if _, _, err := readSettings(); err == nil || !strings.Contains(err.Error(), "download_icons") {
		t.Fatalf("expected download_icons validation error, got %v", err)
	}
}

func TestReadSettingsGitHubRepository(t *testing.T) {
	clearInputEnv(t)
	t.Setenv("INPUT_MODE", "release")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	t.Setenv("INPUT_REPO_URL", "https://github.com/o/r")
	cfg, _, err := readSettings()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.githubRepository != "o/r" {
		t.Fatalf("githubRepository = %q", cfg.githubRepository)
	}
	// 解析不出 GitHub 仓库时不报错，下载统计留空。
	clearInputEnv(t)
	t.Setenv("INPUT_MODE", "release")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	t.Setenv("INPUT_REPO_URL", "https://gitlab.com/o/r")
	t.Setenv("INPUT_DOWNLOAD_BASE", "https://example.com/download/v1.2.3")
	t.Setenv("INPUT_COMMIT_URL", "https://example.com/commit")
	cfg, _, err = readSettings()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.githubRepository != "" {
		t.Fatalf("githubRepository = %q", cfg.githubRepository)
	}
}

func TestParseGitHubRepository(t *testing.T) {
	for _, tc := range []struct{ value, want string }{
		{"dtapps/app", "dtapps/app"},
		{"dtapps/app/", "dtapps/app"},
		{"https://github.com/dtapps/app", "dtapps/app"},
		{"https://github.com/dtapps/app.git", "dtapps/app"},
		{"https://github.com/dtapps/app/releases/download/v1.0.0", "dtapps/app"},
		{"https://gitlab.com/dtapps/app", ""},
		{"", ""},
	} {
		if got := parseGitHubRepository(tc.value); got != tc.want {
			t.Fatalf("parseGitHubRepository(%q) = %q, want %q", tc.value, got, tc.want)
		}
	}
	if got := parseGitHubRepository("", "https://github.com/dtapps/app", "https://example.com/x"); got != "dtapps/app" {
		t.Fatalf("parseGitHubRepository should fall back to later values, got %q", got)
	}
}
