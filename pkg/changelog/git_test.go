package changelog

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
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

func TestGitRepositoryListTags(t *testing.T) {
	repo := NewGitRepository(newTestRepo(t))
	tags, err := repo.ListTags()
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 1 || tags[0] != "v1.2.2" {
		t.Fatalf("ListTags() = %v", tags)
	}
}

func TestGitRepositoryListTagsEmpty(t *testing.T) {
	dir := t.TempDir()
	runGitCmd(t, "", "init", "-q", "--initial-branch=main", dir)
	repo := NewGitRepository(dir)
	tags, err := repo.ListTags()
	if err != nil || tags != nil {
		t.Fatalf("ListTags() = %v, %v", tags, err)
	}
}

func TestGitRepositoryHeadCommit(t *testing.T) {
	dir := newTestRepo(t)
	repo := NewGitRepository(dir)
	head, err := repo.HeadCommit()
	if err != nil {
		t.Fatal(err)
	}
	expected := strings.TrimSpace(runGitCmd(t, dir, "rev-parse", "HEAD"))
	if head != expected || len(head) != 40 {
		t.Fatalf("HeadCommit() = %q, want %q", head, expected)
	}
}

func TestGitRepositoryLog(t *testing.T) {
	dir := newTestRepo(t)
	repo := NewGitRepository(dir)
	commits, err := repo.Log("v1.2.2", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(commits) != 1 {
		t.Fatalf("len(commits) = %d, want 1", len(commits))
	}
	record := commits[0]
	if len(record.SHA) != 40 || record.Short == "" || record.Subject != "feat: add demo" || record.Author != "tester" {
		t.Fatalf("commit = %+v", record)
	}
}

func TestGitRepositoryLogMissingBase(t *testing.T) {
	repo := NewGitRepository(newTestRepo(t))
	if _, err := repo.Log("v9.9.9", true); err == nil || !strings.Contains(err.Error(), "git log 失败") {
		t.Fatalf("err = %v", err)
	}
}

func TestGitRepositoryFetchTagsWithInvalidRemote(t *testing.T) {
	dir := newTestRepo(t)
	runGitCmd(t, dir, "remote", "add", "origin", "/nonexistent/repo.git")
	repo := NewGitRepository(dir)
	if err := repo.FetchTags(); err == nil || !strings.Contains(err.Error(), "git fetch 失败") {
		t.Fatalf("err = %v", err)
	}
}

func TestGitRepositoryFetchHistoryNonShallow(t *testing.T) {
	repo := NewGitRepository(newTestRepo(t))
	var stderr bytes.Buffer
	repo.FetchHistory(&stderr) // 非浅克隆：不应输出任何提示
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestGitRepositoryFetchHistoryShallowClone(t *testing.T) {
	dir := newTestRepo(t)
	shallow := filepath.Join(t.TempDir(), "shallow")
	runGitCmd(t, "", "clone", "-q", "--depth", "1", "file://"+dir, shallow)
	repo := NewGitRepository(shallow)
	tags, err := repo.ListTags()
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 0 { // 浅克隆不带 Tag
		t.Fatalf("ListTags() = %v", tags)
	}
	var stderr bytes.Buffer
	repo.FetchHistory(&stderr) // 成功 unshallow：不输出提示
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q", stderr.String())
	}
	tags, err = repo.ListTags() // 补全历史后 Tag 恢复
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 1 || tags[0] != "v1.2.2" {
		t.Fatalf("ListTags() = %v", tags)
	}
}

func TestGitRepositoryInvalidWorkspace(t *testing.T) {
	repo := NewGitRepository(t.TempDir() + "/missing")
	if _, err := repo.ListTags(); err == nil || !strings.Contains(err.Error(), "git tag 失败") {
		t.Fatalf("err = %v", err)
	}
}

func TestGitRepositoryRunTimeoutKeepsArgs(t *testing.T) {
	// run 失败信息包含首个子命令名，覆盖错误路径的格式化逻辑。
	repo := NewGitRepository(t.TempDir())
	_, err := repo.run("rev-parse", "--verify", "HEAD^{commit}")
	if err == nil {
		t.Fatal("run() should fail in empty repo")
	}
	if matched, _ := regexp.MatchString(`^git rev-parse 失败`, err.Error()); !matched {
		t.Fatalf("err = %v", err)
	}
}
