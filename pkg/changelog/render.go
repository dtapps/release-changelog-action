package changelog

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"
)

// BuildRelease 生成 Release 正文所需的信息，包括更新内容与产物列表。
func BuildRelease(repo Repository, version Version, options Options) (Result, error) {
	result := Result{
		Version: version,
		RepoURL: options.RepoURL, CommitURL: options.CommitURL, DownloadBase: options.DownloadBase,
		StableURL: options.StableURL, ArtifactDir: options.ArtifactDir, ArtifactLayout: options.ArtifactLayout,
	}
	var err error
	result.Changelog, result.PreviousTag, result.CommitCount, err = buildChangelog(repo, version, options.RepoURL, options.CommitURL, options.ChangelogLimit, options.FirstRelease)
	if err != nil {
		return result, err
	}
	result.Artifacts, err = listArtifacts(options.ArtifactDir, options.ArtifactLayout)
	if err != nil {
		return result, err
	}
	result.ArtifactCount = len(result.Artifacts)
	_, statErr := os.Stat(options.ArtifactDir + "/SHA256SUMS")
	result.HasChecksums = statErr == nil
	result.Commit = options.Commit
	if result.Commit == "" {
		result.Commit, _ = repo.HeadCommit()
	}
	location := LocalLocation()
	if options.BuildTime == "" {
		result.BuildTime = FormatBuildTime(time.Now(), location)
	} else if parsed, ok := ParseCreatedAt(options.BuildTime, location); ok {
		result.BuildTime = FormatBuildTime(parsed, location)
	} else {
		return result, fmt.Errorf("构建时间无法解析，当前值: %q", options.BuildTime)
	}
	return result, nil
}

// RenderRelease 把生成结果渲染为完整的 Release 正文。
func RenderRelease(result Result) (string, error) {
	if result.Changelog == "" {
		return "", fmt.Errorf("正文缺少更新内容")
	}
	version := result.Version
	releaseType := "✅ 正式发布版本 (Stable)"
	if version.Prerelease {
		releaseType = "🚧 预发布版本 (Pre-release)"
	}
	var body strings.Builder
	if version.Prerelease {
		body.WriteString("## ⚠️ 预发布版本\n\n> 这是预发布版本，可能包含未充分测试的功能，不建议用于生产环境。\n")
		if result.StableURL != "" {
			fmt.Fprintf(&body, "> 如需稳定版本，请使用 [最新正式版](%s)。\n", result.StableURL)
		}
		body.WriteString("\n")
	}
	body.WriteString("## 发布信息\n\n| 项目 | 内容 |\n| --- | --- |\n")
	fmt.Fprintf(&body, "| 版本号 | %s |\n| 发布类型 | %s |\n", version.Tag, releaseType)
	if result.Commit != "" && result.CommitURL != "" {
		fmt.Fprintf(&body, "| 提交 | [%s](%s/%s) |\n", result.Commit[:7], result.CommitURL, result.Commit)
	}
	fmt.Fprintf(&body, "| 构建时间 | %s |\n\n## 下载\n\n", result.BuildTime)
	writeDownloadTable(&body, result)
	if result.HasChecksums {
		writeChecksumSection(&body, result.Artifacts)
	}
	body.WriteString("## 更新内容\n\n")
	body.WriteString(strings.TrimRight(result.Changelog, "\n"))
	body.WriteString("\n")
	return body.String(), nil
}

func writeDownloadTable(body *strings.Builder, result Result) {
	if result.ArtifactCount == 0 {
		body.WriteString("> 本次未产出可下载的附件。\n\n")
		return
	}
	if result.ArtifactLayout == "triplet" {
		body.WriteString("| 组件 | 平台 | 架构 | 文件 | 大小 | 说明 |\n| --- | --- | --- | --- | --- | --- |\n")
	} else {
		body.WriteString("| 平台 | 架构 | 文件 | 大小 | 说明 |\n| --- | --- | --- | --- | --- |\n")
	}
	for _, item := range result.Artifacts {
		if result.ArtifactLayout == "triplet" {
			fmt.Fprintf(body, "| %s | %s | %s | [%s](%s/%s) | %s | %s |\n", item.Component, item.Platform, item.Arch, item.Name, result.DownloadBase, item.Name, formatSize(item.Size), describeArtifact(item))
		} else {
			fmt.Fprintf(body, "| %s | %s | [%s](%s/%s) | %s | %s |\n", item.Platform, item.Arch, item.Name, result.DownloadBase, item.Name, formatSize(item.Size), describeArtifact(item))
		}
	}
	body.WriteString("\n")
}

func writeChecksumSection(body *strings.Builder, artifacts []Artifact) {
	body.WriteString("## 校验\n\n附件含 `SHA256SUMS`（`sha256sum` 标准格式，每行「哈希 + 两个空格 + 文件名」）。\n\n")
	body.WriteString("把 `SHA256SUMS` 和压缩包下载到同一目录，然后按平台执行：\n\n")
	body.WriteString("- **Linux**：`sha256sum -c SHA256SUMS`\n- **macOS**：`shasum -a 256 -c SHA256SUMS`\n")
	for _, item := range artifacts {
		if item.Platform == "Windows" {
			fmt.Fprintf(body, "- **Windows（PowerShell）**：`Get-FileHash .\\%s -Algorithm SHA256`\n", item.Name)
		}
	}
	body.WriteString("\n")
}

// ValidHTTPURL 判断字符串是否为合法的 http(s) URL。
func ValidHTTPURL(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
