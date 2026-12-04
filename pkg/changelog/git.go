package changelog

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Repository 抽象读取 Git 仓库信息所需的能力，便于替换实现与测试。
type Repository interface {
	ListTags() ([]string, error)
	HeadCommit() (string, error)
	Log(base string, noMerges bool) ([]Commit, error)
	FetchTags() error
	FetchHistory(io.Writer)
}

// GitRepository 通过调用 git 命令读取本地仓库。
type GitRepository struct {
	workspace string
}

// NewGitRepository 创建基于指定工作区的 Git 仓库读取器。
func NewGitRepository(workspace string) *GitRepository {
	return &GitRepository{workspace: workspace}
}

// ListTags 列出所有 v 开头的 Tag。
func (r *GitRepository) ListTags() ([]string, error) {
	output, err := r.run("tag", "--list", "v*")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(output) == "" {
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(output, "\n"), "\n"), nil
}

// HeadCommit 返回 HEAD 指向的提交 SHA。
func (r *GitRepository) HeadCommit() (string, error) {
	output, err := r.run("rev-parse", "--verify", "HEAD^{commit}")
	return strings.TrimSpace(output), err
}

// FetchTags 拉取远端 Tag。
func (r *GitRepository) FetchTags() error {
	_, err := r.run("fetch", "--tags", "--quiet", "--force")
	return err
}

// FetchHistory 在浅克隆时尝试补全历史，失败仅输出提示。
func (r *GitRepository) FetchHistory(stderr io.Writer) {
	shallow, err := r.run("rev-parse", "--is-shallow-repository")
	if err != nil || strings.TrimSpace(shallow) != "true" {
		return
	}
	if _, err = r.run("fetch", "--unshallow", "--quiet"); err == nil {
		return
	}
	if _, err = r.run("fetch", "--depth", "1000", "--quiet"); err == nil {
		return
	}
	_, _ = fmt.Fprintln(stderr, "提示：无法补全浅克隆历史，更新内容可能不完整；可设置 fetch_history=false 跳过")
}

// Log 返回 base..HEAD 范围内的提交。
func (r *GitRepository) Log(base string, noMerges bool) ([]Commit, error) {
	args := []string{"log", "--no-show-signature", "--format=%H%x00%h%x00%s%x00%an%x00%b%x00", base + "..HEAD"}
	if noMerges {
		args = append(args, "--no-merges")
	}
	output, err := r.run(args...)
	if err != nil {
		return nil, err
	}
	return parseCommits(output), nil
}

func (r *GitRepository) run(args ...string) (string, error) {
	workspace, err := filepath.Abs(r.workspace)
	if err != nil {
		return "", fmt.Errorf("工作区路径无效: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	gitArgs := []string{"-c", "safe.directory=" + workspace, "-C", workspace}
	gitArgs = append(gitArgs, args...)
	command := exec.CommandContext(ctx, "git", gitArgs...) // #nosec G204 -- 固定子命令与参数数组，不经过 shell。
	command.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return "", fmt.Errorf("git %s 超时", args[0])
		}
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return "", fmt.Errorf("git %s 失败: %s", args[0], message)
	}
	return stdout.String(), nil
}
