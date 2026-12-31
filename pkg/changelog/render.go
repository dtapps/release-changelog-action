package changelog

import (
	"fmt"
	"net/url"
	"os"
	"slices"
	"strings"
	"time"
)

// BuildRelease 生成 Release 正文所需的信息，包括更新内容与产物列表。
func BuildRelease(repo Repository, version Version, options Options) (Result, error) {
	result := Result{
		Version: version,
		RepoURL: options.RepoURL, CommitURL: options.CommitURL, DownloadBase: options.DownloadBase,
		StableURL: options.StableURL, ArtifactDir: options.ArtifactDir, ArtifactLayout: options.ArtifactLayout,
		GitHubRepository: options.GitHubRepository,
	}
	var err error
	result.Changelog, result.PreviousTag, result.CommitCount, err = buildChangelog(repo, version, options.RepoURL, options.CommitURL, options.ChangelogLimit, options.FirstRelease)
	if err != nil {
		return result, err
	}
	icons, err := ValidateDownloadIcons(options.DownloadIcons)
	if err != nil {
		return result, err
	}
	result.DownloadIcons = icons
	if len(icons) > 0 {
		result.Checksums = parseChecksums(options.ArtifactDir + "/SHA256SUMS")
	}
	result.Artifacts, err = listArtifacts(options.ArtifactDir, options.ArtifactLayout, ArtifactFilter{
		Exclude:       options.ArtifactExclude,
		ExcludePrefix: options.ArtifactExcludePrefix,
	})
	if err != nil {
		return result, err
	}
	result.ArtifactCount = len(result.Artifacts)
	_, statErr := os.Stat(options.ArtifactDir + "/SHA256SUMS")
	result.HasChecksums = statErr == nil
	if err := fillCommitAndBuildTime(&result, repo, options); err != nil {
		return result, err
	}
	return result, nil
}

// BuildIssue 生成 issue 正文所需的信息：更新内容与发布信息，不要求发布产物。
func BuildIssue(repo Repository, version Version, options Options) (Result, error) {
	result := Result{
		Version: version,
		RepoURL: options.RepoURL, CommitURL: options.CommitURL, StableURL: options.StableURL,
		GitHubRepository: options.GitHubRepository,
	}
	var err error
	result.Changelog, result.PreviousTag, result.CommitCount, err = buildChangelog(repo, version, options.RepoURL, options.CommitURL, options.ChangelogLimit, options.FirstRelease)
	if err != nil {
		return result, err
	}
	// issue / discussions 的发布信息表同样会渲染下载统计，这里一并校验图标配置。
	icons, err := ValidateDownloadIcons(options.DownloadIcons)
	if err != nil {
		return result, err
	}
	result.DownloadIcons = icons
	if err := fillCommitAndBuildTime(&result, repo, options); err != nil {
		return result, err
	}
	return result, nil
}

// fillCommitAndBuildTime 填充提交与构建时间，供 Release / issue 模式共用。
func fillCommitAndBuildTime(result *Result, repo Repository, options Options) error {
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
		return fmt.Errorf("构建时间无法解析，当前值: %q", options.BuildTime)
	}
	return nil
}

// RenderRelease 把生成结果渲染为完整的 Release 正文。
func RenderRelease(result Result) (string, error) {
	if result.Changelog == "" {
		return "", fmt.Errorf("正文缺少更新内容")
	}
	var body strings.Builder
	writePrereleaseWarning(&body, result)
	writeReleaseInfoTable(&body, result)
	body.WriteString("## 下载\n\n")
	writeDownloadTable(&body, result)
	if result.HasChecksums {
		writeChecksumSection(&body, result.Artifacts)
	}
	body.WriteString("## 更新内容\n\n")
	body.WriteString(strings.TrimRight(result.Changelog, "\n"))
	body.WriteString("\n")
	return body.String(), nil
}

// RenderIssue 把生成结果渲染为 issue 正文：发布信息 + 更新内容。
func RenderIssue(result Result) (string, error) {
	if result.Changelog == "" {
		return "", fmt.Errorf("正文缺少更新内容")
	}
	var body strings.Builder
	writeReleaseInfoTable(&body, result)
	body.WriteString(strings.TrimRight(result.Changelog, "\n"))
	body.WriteString("\n")
	return body.String(), nil
}

// writePrereleaseWarning 渲染预发布提示，仅 Release 模式使用。
func writePrereleaseWarning(body *strings.Builder, result Result) {
	if !result.Version.Prerelease {
		return
	}
	body.WriteString("## ⚠️ 预发布版本\n\n> 这是预发布版本，可能包含未充分测试的功能，不建议用于生产环境。\n")
	if result.StableURL != "" {
		fmt.Fprintf(body, "> 如需稳定版本，请使用 [最新正式版](%s)。\n", result.StableURL)
	}
	body.WriteString("\n")
}

// writeReleaseInfoTable 渲染发布信息表，Release / issue 模式共用。
func writeReleaseInfoTable(body *strings.Builder, result Result) {
	version := result.Version
	releaseType := "✅ 正式发布版本 (Stable)"
	if version.Prerelease {
		releaseType = "🚧 预发布版本 (Pre-release)"
	}
	body.WriteString("## 发布信息\n\n| 项目 | 内容 |\n| --- | --- |\n")
	fmt.Fprintf(body, "| 版本号 | %s |\n| 发布类型 | %s |\n", version.Tag, releaseType)
	if result.Commit != "" && result.CommitURL != "" {
		fmt.Fprintf(body, "| 提交 | [%s](%s/%s) |\n", result.Commit[:7], result.CommitURL, result.Commit)
	}
	fmt.Fprintf(body, "| 构建时间 | %s |\n", result.BuildTime)
	// 启用下载统计且能解析出 GitHub 仓库时，展示当前版本全部附件的下载量。
	if hasDownloadIcon(result.DownloadIcons) {
		if badge := downloadBadge(result.GitHubRepository, version.Tag, ""); badge != "" {
			fmt.Fprintf(body, "| 下载量 | %s |\n", badge)
		}
	}
	body.WriteString("\n")
}

// downloadIcon 描述下载表格中的一个可选图标列；新增图标只需在此注册表登记。
type downloadIcon struct {
	Header string
	Render func(item Artifact, result Result) string
}

var downloadIconRegistry = map[string]downloadIcon{
	"downloads": {
		Header: "下载",
		Render: func(item Artifact, result Result) string {
			return downloadBadge(result.GitHubRepository, result.Version.Tag, item.Name)
		},
	},
	"virustotal": {
		Header: "安全扫描",
		Render: func(item Artifact, result Result) string {
			sum := result.Checksums[item.Name]
			if sum == "" {
				return ""
			}
			return fmt.Sprintf("[![VirusTotal](https://img.shields.io/endpoint?url=https%%3A%%2F%%2Fstats.dtapp.net%%2Fvt%%2F%s.json&style=flat-square&logo=virustotal&label=)](https://www.virustotal.com/gui/file/%s)", sum, sum)
		},
	},
}

// downloadBadge 生成 shields.io 的实时下载量徽章；asset 为空时统计当前版本的全部附件。
// 页面打开时才请求 shields.io，正文生成顺序不影响统计结果。
// 单文件徽章默认会带上文件名后缀，用 displayAssetName=false 只显示数量，与「发布信息」的下载量保持一致。
func downloadBadge(repository, tag, asset string) string {
	if repository == "" {
		return ""
	}
	path := repository + "/" + url.PathEscape(tag)
	query := "?style=flat-square&label="
	if asset == "" {
		path += "/total"
	} else {
		path += "/" + url.PathEscape(asset)
		query += "&displayAssetName=false"
	}
	return "![下载量](https://img.shields.io/github/downloads/" + path + query + ")"
}

// hasDownloadIcon 判断是否启用了下载统计列。
func hasDownloadIcon(names []string) bool {
	return slices.Contains(names, "downloads")
}

// ValidateDownloadIcons 校验 download_icons 中的图标名，并去重保序返回。
func ValidateDownloadIcons(names []string) ([]string, error) {
	seen := make(map[string]bool, len(names))
	enabled := make([]string, 0, len(names))
	for _, name := range names {
		if _, ok := downloadIconRegistry[name]; !ok {
			return nil, fmt.Errorf("download_icons 不支持图标 %q，可选值: downloads, virustotal", name)
		}
		if !seen[name] {
			seen[name] = true
			enabled = append(enabled, name)
		}
	}
	return enabled, nil
}

// parseChecksums 从 sha256sum 格式的 SHA256SUMS 中提取「文件名 -> SHA-256」映射。
// 文件不存在或格式无法识别时返回空映射，不影响正文生成。
func parseChecksums(path string) map[string]string {
	result := make(map[string]string)
	data, err := os.ReadFile(path) // #nosec G304 -- 路径由 Action 的 artifact_dir 拼接，读取校验和文件是预期行为。
	if err != nil {
		return result
	}
	for line := range strings.SplitSeq(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		sum := strings.ToLower(fields[0])
		if len(sum) != 64 {
			continue
		}
		valid := true
		for _, ch := range sum {
			if !strings.ContainsRune("0123456789abcdef", ch) {
				valid = false
				break
			}
		}
		if !valid {
			continue
		}
		name := strings.TrimPrefix(fields[1], "*")
		result[name] = sum
	}
	return result
}

func writeDownloadTable(body *strings.Builder, result Result) {
	if result.ArtifactCount == 0 {
		body.WriteString("> 本次未产出可下载的附件。\n\n")
		return
	}
	var iconHeaders, iconSeparators string
	for _, name := range result.DownloadIcons {
		iconHeaders += " " + downloadIconRegistry[name].Header + " |"
		iconSeparators += " --- |"
	}
	var header, separator string
	if result.ArtifactLayout == "triplet" {
		header = "| 组件 | 平台 | 架构 | 文件 | 大小 |" + iconHeaders + " 说明 |"
		separator = "| --- | --- | --- | --- | --- |" + iconSeparators + " --- |"
	} else {
		header = "| 平台 | 架构 | 文件 | 大小 |" + iconHeaders + " 说明 |"
		separator = "| --- | --- | --- | --- |" + iconSeparators + " --- |"
	}
	body.WriteString(header)
	body.WriteString("\n")
	body.WriteString(separator)
	body.WriteString("\n")
	for _, item := range result.Artifacts {
		var row string
		if result.ArtifactLayout == "triplet" {
			row = fmt.Sprintf("| %s | %s | %s | [%s](%s/%s) | %s |", item.Component, cell(item.Platform), cell(item.Arch), item.Name, result.DownloadBase, item.Name, formatSize(item.Size))
		} else {
			row = fmt.Sprintf("| %s | %s | [%s](%s/%s) | %s |", cell(item.Platform), cell(item.Arch), item.Name, result.DownloadBase, item.Name, formatSize(item.Size))
		}
		for _, name := range result.DownloadIcons {
			row += " " + downloadIconRegistry[name].Render(item, result) + " |"
		}
		row += " " + describeArtifact(item) + " |"
		body.WriteString(row)
		body.WriteString("\n")
	}
	body.WriteString("\n")
}

// cell 在平台或架构无法从文件名识别时显示 -，避免出现空单元格。
func cell(value string) string {
	if value == "" {
		return "-"
	}
	return value
}

// writeChecksumSection 按实际存在的平台写入校验命令，避免出现没有对应制品的系统。
func writeChecksumSection(body *strings.Builder, artifacts []Artifact) {
	var (
		hasLinux bool
		hasMacOS bool
		windows  []string
	)
	for _, item := range artifacts {
		switch item.Platform {
		case "Linux", "fnOS":
			// fnOS 基于 Debian，同样使用 sha256sum。
			hasLinux = true
		case "macOS":
			hasMacOS = true
		case "Windows":
			windows = append(windows, item.Name)
		}
	}
	body.WriteString("## 校验\n\n附件含 `SHA256SUMS`（`sha256sum` 标准格式，每行「哈希 + 两个空格 + 文件名」）。\n\n")
	body.WriteString("把 `SHA256SUMS` 和压缩包下载到同一目录，然后按平台执行：\n\n")
	if hasLinux {
		body.WriteString("- **Linux**：`sha256sum -c SHA256SUMS`\n")
	}
	if hasMacOS {
		body.WriteString("- **macOS**：`shasum -a 256 -c SHA256SUMS`\n")
	}
	for _, name := range windows {
		fmt.Fprintf(body, "- **Windows（PowerShell）**：`Get-FileHash .\\%s -Algorithm SHA256`\n", name)
	}
	if !hasLinux && !hasMacOS && len(windows) == 0 {
		body.WriteString("- **通用（Linux / Unix）**：`sha256sum -c SHA256SUMS`\n")
	}
	body.WriteString("\n")
}

// ValidHTTPURL 判断字符串是否为合法的 http(s) URL。
func ValidHTTPURL(value string) bool {
	parsed, err := url.Parse(value)
	return err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
