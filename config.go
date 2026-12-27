package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const defaultConfigBase = ".github/release-changelog"

// configFileExts 是配置文件支持的扩展名，未显式指定 config_file 时按此顺序查找默认路径。
var configFileExts = []string{".yml", ".yaml"}

// fileConfig 是配置文件中可配置的参数，指针类型用于区分“未配置”和“配置为空”。
type fileConfig struct {
	OutFile               *string `yaml:"out_file"`
	RepoURL               *string `yaml:"repo_url"`
	DownloadBase          *string `yaml:"download_base"`
	StableURL             *string `yaml:"stable_url"`
	CommitURL             *string `yaml:"commit_url"`
	Commit                *string `yaml:"commit"`
	BuildTime             *string `yaml:"build_time"`
	ArtifactDir           *string `yaml:"artifact_dir"`
	ArtifactLayout        *string `yaml:"artifact_layout"`
	ArtifactExclude       *string `yaml:"artifact_exclude"`
	ArtifactExcludePrefix *string `yaml:"artifact_exclude_prefix"`
	DownloadIcons         *string `yaml:"download_icons"`
	ChangelogLimit        *int    `yaml:"changelog_limit"`
	FetchTags             *bool   `yaml:"fetch_tags"`
	FetchHistory          *bool   `yaml:"fetch_history"`
	FirstRelease          *string `yaml:"first_release"`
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
// config_file 未传值时依次尝试默认路径 .github/release-changelog.yml / .yaml，都不存在则跳过；
// 显式传值时文件必须存在，且扩展名只能是 .yml / .yaml。
func mergeConfigFile(workspace, configValue, mode string, cfg *settings) error {
	if configValue != "" && !hasConfigExt(configValue) {
		return fmt.Errorf("配置文件只支持 .yml / .yaml 扩展名: %s", configValue)
	}
	path, data, found, err := readConfigFile(workspace, configValue)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}
	var file configFile
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	// 空文件或只有注释时 Decode 返回 io.EOF，按“没有配置项”处理，不视为错误。
	if err := decoder.Decode(&file); err != nil && !errors.Is(err, io.EOF) {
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

// readConfigFile 读取第一个存在的配置文件：显式传值时只读该路径，未传值时按 .yml / .yaml 顺序查找默认路径。
func readConfigFile(workspace, configValue string) (string, []byte, bool, error) {
	candidates := []string{configValue}
	if configValue == "" {
		candidates = nil
		for _, ext := range configFileExts {
			candidates = append(candidates, defaultConfigBase+ext)
		}
	}
	for _, candidate := range candidates {
		path := candidate
		if !filepath.IsAbs(path) {
			path = filepath.Join(workspace, path)
		}
		data, err := os.ReadFile(path) // #nosec G304,G703 -- 读取用户指定或约定的配置文件是 Action 预期行为。
		switch {
		case err == nil:
			return path, data, true, nil
		case !errors.Is(err, fs.ErrNotExist):
			return "", nil, false, fmt.Errorf("读取配置文件失败: %w", err)
		case configValue != "":
			return "", nil, false, fmt.Errorf("配置文件不存在: %s", path)
		}
	}
	return "", nil, false, nil
}

// hasConfigExt 判断配置文件的扩展名是否是支持的 .yml / .yaml。
func hasConfigExt(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".yml", ".yaml":
		return true
	default:
		return false
	}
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
	if fc.ArtifactExclude != nil {
		cfg.artifactExclude = splitList(*fc.ArtifactExclude)
	}
	if fc.ArtifactExcludePrefix != nil {
		cfg.artifactExcludePrefix = splitList(*fc.ArtifactExcludePrefix)
	}
	if fc.DownloadIcons != nil {
		cfg.downloadIcons = splitList(*fc.DownloadIcons)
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
