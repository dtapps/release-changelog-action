package main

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

type repository interface {
	ListTags() ([]string, error)
	HeadCommit() (string, error)
	Log(base string, noMerges bool) ([]commit, error)
	FetchTags() error
	FetchHistory(io.Writer)
}

type gitRepository struct {
	workspace string
}

func newGitRepository(workspace string) *gitRepository {
	return &gitRepository{workspace: workspace}
}

func (r *gitRepository) ListTags() ([]string, error) {
	output, err := r.run("tag", "--list", "v*")
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(output) == "" {
		return nil, nil
	}
	return strings.Split(strings.TrimSuffix(output, "\n"), "\n"), nil
}

func (r *gitRepository) HeadCommit() (string, error) {
	output, err := r.run("rev-parse", "--verify", "HEAD^{commit}")
	return strings.TrimSpace(output), err
}

func (r *gitRepository) FetchTags() error {
	_, err := r.run("fetch", "--tags", "--quiet", "--force")
	return err
}

func (r *gitRepository) FetchHistory(stderr io.Writer) {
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

func (r *gitRepository) Log(base string, noMerges bool) ([]commit, error) {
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

func (r *gitRepository) run(args ...string) (string, error) {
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
