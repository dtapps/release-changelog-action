package main

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const defaultConfigFile = ".github/release-changelog.yml"

// fileConfig 是配置文件中可配置的参数，指针类型用于区分“未配置”和“配置为空”。
type fileConfig struct {
	OutFile        *string `yaml:"out_file"`
	RepoURL        *string `yaml:"repo_url"`
	DownloadBase   *string `yaml:"download_base"`
	StableURL      *string `yaml:"stable_url"`
	CommitURL      *string `yaml:"commit_url"`
	Commit         *string `yaml:"commit"`
	BuildTime      *string `yaml:"build_time"`
	ArtifactDir    *string `yaml:"artifact_dir"`
	ArtifactLayout *string `yaml:"artifact_layout"`
	ChangelogLimit *int    `yaml:"changelog_limit"`
	FetchTags      *bool   `yaml:"fetch_tags"`
	FetchHistory   *bool   `yaml:"fetch_history"`
	FirstRelease   *string `yaml:"first_release"`
}

// configFile 是配置文件的顶层结构：全局配置内联，模式细分配置按 mode 选择。
type configFile struct {
	fileConfig  `yaml:",inline"`
	Changelog   *fileConfig `yaml:"changelog"`
	Release     *fileConfig `yaml:"release"`
	Issue       *fileConfig `yaml:"issue"`
	Discussions *fileConfig `yaml:"discussions"`
}

// mergeConfigFile 读取配置文件并把全局配置和当前模式的细分配置合并进 cfg。
// 未显式指定且默认路径不存在时跳过；显式指定的路径必须存在。
func mergeConfigFile(workspace, configValue string, explicit bool, mode string, cfg *settings) error {
	path := configValue
	if path == "" {
		path = defaultConfigFile
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(workspace, path)
	}
	data, err := os.ReadFile(path) // #nosec G304,G703 -- 路径来自 config_file 参数，读取用户指定的配置文件是 Action 预期行为。
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) && !explicit {
			return nil
		}
		if errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("配置文件不存在: %s", path)
		}
		return fmt.Errorf("读取配置文件失败: %w", err)
	}
	var file configFile
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&file); err != nil {
		return fmt.Errorf("解析配置文件 %s 失败: %w", path, err)
	}
	applyFileConfig(cfg, &file.fileConfig)
	switch mode {
	case modeChangelog:
		if file.Changelog != nil {
			applyFileConfig(cfg, file.Changelog)
		}
	case modeRelease:
		if file.Release != nil {
			applyFileConfig(cfg, file.Release)
		}
	case modeIssue:
		if file.Issue != nil {
			applyFileConfig(cfg, file.Issue)
		}
	case modeDiscussions:
		if file.Discussions != nil {
			applyFileConfig(cfg, file.Discussions)
		}
	}
	cfg.configFile = path
	return nil
}

func applyFileConfig(cfg *settings, fc *fileConfig) {
	if fc.OutFile != nil {
		cfg.outFile = *fc.OutFile
	}
	if fc.RepoURL != nil {
		cfg.repoURL = strings.TrimRight(*fc.RepoURL, "/")
	}
	if fc.DownloadBase != nil {
		cfg.downloadBase = *fc.DownloadBase
	}
	if fc.StableURL != nil {
		cfg.stableURL = *fc.StableURL
	}
	if fc.CommitURL != nil {
		cfg.commitURL = *fc.CommitURL
	}
	if fc.Commit != nil {
		cfg.commit = *fc.Commit
	}
	if fc.BuildTime != nil {
		cfg.buildTime = *fc.BuildTime
	}
	if fc.ArtifactDir != nil {
		cfg.artifactDir = *fc.ArtifactDir
	}
	if fc.ArtifactLayout != nil {
		cfg.artifactLayout = *fc.ArtifactLayout
	}
	if fc.ChangelogLimit != nil {
		cfg.changelogLimit = *fc.ChangelogLimit
	}
	if fc.FetchTags != nil {
		cfg.fetchTags = *fc.FetchTags
	}
	if fc.FetchHistory != nil {
		cfg.fetchHistory = *fc.FetchHistory
	}
	if fc.FirstRelease != nil {
		cfg.firstRelease = strings.TrimSpace(*fc.FirstRelease)
	}
}
