package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestReadSettingsConfigFilePriority(t *testing.T) {
	clearInputEnv(t)
	workspace := t.TempDir()
	t.Setenv("INPUT_WORKSPACE", workspace)
	t.Setenv("INPUT_MODE", "changelog")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	configDir := filepath.Join(workspace, ".github")
	if err := os.MkdirAll(configDir, 0o750); err != nil {
		t.Fatal(err)
	}
	content := "out_file: from_global.md\nchangelog_limit: 20\nfirst_release: 自定义首次发布文案\nchangelog:\n  out_file: from_mode.md\n"
	if err := os.WriteFile(filepath.Join(configDir, "release-changelog.yml"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	// mode 细分 > 全局
	cfg, _, err := readSettings()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.outFile != filepath.Join(workspace, "from_mode.md") || cfg.changelogLimit != 20 || cfg.firstRelease != "自定义首次发布文案" || cfg.configFile == "" {
		t.Fatalf("cfg = %+v", cfg)
	}

	// with 参数（INPUT_*）> 配置文件
	t.Setenv("INPUT_OUT_FILE", "from_env.md")
	t.Setenv("INPUT_CHANGELOG_LIMIT", "10")
	t.Setenv("INPUT_FIRST_RELEASE", "  来自 with 参数的首次发布文案  ")
	cfg, _, err = readSettings()
	if err != nil {
		t.Fatal(err)
	}
	// 环境变量读取后统一 TrimSpace，与配置文件路径的处理一致
	if cfg.outFile != filepath.Join(workspace, "from_env.md") || cfg.changelogLimit != 10 || cfg.firstRelease != "来自 with 参数的首次发布文案" {
		t.Fatalf("cfg = %+v", cfg)
	}
}

func TestReadSettingsConfigFileMissing(t *testing.T) {
	clearInputEnv(t)
	t.Setenv("INPUT_MODE", "changelog")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	t.Setenv("INPUT_WORKSPACE", t.TempDir())

	// 默认路径不存在：静默跳过，使用默认值
	cfg, _, err := readSettings()
	if err != nil || cfg.configFile != "" || cfg.changelogLimit != 50 {
		t.Fatalf("cfg = %+v, err = %v", cfg, err)
	}

	// 显式指定但不存在：报错
	t.Setenv("INPUT_CONFIG_FILE", "missing.yml")
	if _, _, err := readSettings(); err == nil || !strings.Contains(err.Error(), "配置文件不存在") {
		t.Fatalf("err = %v", err)
	}
}

func TestReadSettingsConfigFileInvalid(t *testing.T) {
	clearInputEnv(t)
	workspace := t.TempDir()
	t.Setenv("INPUT_WORKSPACE", workspace)
	t.Setenv("INPUT_MODE", "changelog")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	if err := os.MkdirAll(filepath.Join(workspace, ".github"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(workspace, defaultConfigFile), []byte("unknown_key: x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := readSettings(); err == nil || !strings.Contains(err.Error(), "解析配置文件") {
		t.Fatalf("err = %v", err)
	}
}

func TestReadSettingsConfigFileReleaseSection(t *testing.T) {
	clearInputEnv(t)
	workspace := t.TempDir()
	t.Setenv("INPUT_WORKSPACE", workspace)
	t.Setenv("INPUT_MODE", "release")
	t.Setenv("INPUT_VERSION", "v1.2.3")
	dir := filepath.Join(workspace, ".github")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	content := `out_file: global.md
repo_url: https://example.com/repo/
download_base: https://example.com/dl/
stable_url: https://example.com/stable
commit_url: https://example.com/commit
commit: ` + strings.Repeat("b", 40) + `
build_time: 2026-12-04 10:00:00
artifact_dir: out
artifact_layout: triplet
changelog_limit: 10
fetch_tags: false
fetch_history: false
release:
  changelog_limit: 5
  artifact_layout: single
`
	if err := os.WriteFile(filepath.Join(dir, "release-changelog.yml"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, _, err := readSettings()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.outFile != filepath.Join(workspace, "global.md") {
		t.Errorf("outFile = %q", cfg.outFile)
	}
	if cfg.repoURL != "https://example.com/repo" {
		t.Errorf("repoURL = %q", cfg.repoURL)
	}
	if cfg.downloadBase != "https://example.com/dl" || cfg.stableURL != "https://example.com/stable" || cfg.commitURL != "https://example.com/commit" {
		t.Errorf("URLs = %+v", cfg)
	}
	if cfg.commit != strings.Repeat("b", 40) || cfg.buildTime != "2026-12-04 10:00:00" {
		t.Errorf("commit/build_time = %q/%q", cfg.commit, cfg.buildTime)
	}
	if cfg.artifactDir != filepath.Join(workspace, "out") || cfg.artifactLayout != "single" {
		t.Errorf("artifact = %q/%q", cfg.artifactDir, cfg.artifactLayout)
	}
	if cfg.changelogLimit != 5 {
		t.Errorf("changelogLimit = %d, want 5（release 细分覆盖全局）", cfg.changelogLimit)
	}
	if cfg.fetchTags || cfg.fetchHistory {
		t.Errorf("fetch flags = %+v", cfg)
	}
}

func TestExampleConfigFilesParse(t *testing.T) {
	for _, name := range []string{
		"release-changelog.example.yml",
		"release-changelog.changelog.example.yml",
		"release-changelog.release.example.yml",
		"release-changelog.issue.example.yml",
	} {
		data, err := os.ReadFile(name) // #nosec G304 -- 读取仓库内固定的示例配置文件，文件名不含用户输入。
		if err != nil {
			t.Fatal(err)
		}
		var file configFile
		decoder := yaml.NewDecoder(bytes.NewReader(data))
		decoder.KnownFields(true)
		if err := decoder.Decode(&file); err != nil {
			t.Errorf("解析示例配置 %s 失败: %v", name, err)
		}
	}
}
