package main

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/dtapps/release-changelog-action/pkg/changelog"
)

const (
	modeChangelog   = "changelog"
	modeRelease     = "release"
	modeIssue       = "issue"
	modeDiscussions = "discussions"
)

// 未配置排除规则时使用的默认值。
var (
	defaultArtifactExclude       = []string{"SHA256SUMS", "BUILD_TIME", "GIT_COMMIT"}
	defaultArtifactExcludePrefix = []string{"updater-"}
)

// settings 是 Action 的输入配置，字段为解析后的最终值。
type settings struct {
	mode                  string
	version               string
	workspace             string
	outFile               string
	repoURL               string
	downloadBase          string
	stableURL             string
	commitURL             string
	commit                string
	buildTime             string
	artifactDir           string
	artifactLayout        string
	artifactExclude       []string
	artifactExcludePrefix []string
	downloadIcons         []string
	githubRepository      string
	changelogLimit        int
	fetchTags             bool
	fetchHistory          bool
	firstRelease          string
	configFile            string
}

// version 版本号，打包时通过 ldflags 注入（RawVersion）。
var version = "dev"

func main() {
	// 打包时由 goreleaser 注入版本号，启动时打印便于核对实际使用的 CLI 版本。
	fmt.Fprintf(os.Stderr, "版本: %s\n", version)
	if err := run(os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(1)
	}
}

// run 是程序入口流程：准备入参 -> 调用 pkg 核心代码 -> 输出结果。
func run(stdout, stderr io.Writer) error {
	changelog.PrintTimeInfo(stderr)
	cfg, version, err := readSettings()
	if err != nil {
		return err
	}
	printSettings(stderr, cfg, version)
	repo := changelog.NewGitRepository(cfg.workspace)
	if cfg.fetchTags {
		if err := repo.FetchTags(); err != nil {
			_, _ = fmt.Fprintln(stderr, "提示：拉取远端 Tag 失败，继续使用本地 Tag")
		}
	}
	if cfg.fetchHistory {
		repo.FetchHistory(stderr)
	}

	options := cfg.options()
	var result changelog.Result
	switch cfg.mode {
	case modeChangelog:
		result, err = changelog.BuildChangelog(repo, version, options)
	case modeIssue, modeDiscussions:
		result, err = changelog.BuildIssue(repo, version, options)
	case modeRelease:
		result, err = changelog.BuildRelease(repo, version, options)
	}
	if err != nil {
		return err
	}
	body, err := renderBody(cfg.mode, result)
	if err != nil {
		return err
	}
	if err := writeResult(cfg.outFile, body, stdout); err != nil {
		return err
	}
	return writeStepOutputs(cfg, result)
}

// renderBody 根据模式把生成结果渲染为最终正文。
func renderBody(mode string, result changelog.Result) (string, error) {
	switch mode {
	case modeChangelog:
		return result.Changelog, nil
	case modeIssue, modeDiscussions:
		return changelog.RenderIssue(result)
	default:
		return changelog.RenderRelease(result)
	}
}

// isIssueLike 判断是否为 issue / discussions 这类"发布信息 + 更新内容"模式。
func isIssueLike(mode string) bool {
	return mode == modeIssue || mode == modeDiscussions
}

// options 把配置层参数转换为库需要的生成参数。
func (cfg settings) options() changelog.Options {
	return changelog.Options{
		RepoURL:               cfg.repoURL,
		CommitURL:             cfg.commitURL,
		DownloadBase:          cfg.downloadBase,
		StableURL:             cfg.stableURL,
		ArtifactDir:           cfg.artifactDir,
		ArtifactLayout:        cfg.artifactLayout,
		ArtifactExclude:       cfg.artifactExclude,
		ArtifactExcludePrefix: cfg.artifactExcludePrefix,
		DownloadIcons:         cfg.downloadIcons,
		GitHubRepository:      cfg.githubRepository,
		ChangelogLimit:        cfg.changelogLimit,
		FirstRelease:          cfg.firstRelease,
		BuildTime:             cfg.buildTime,
		Commit:                cfg.commit,
	}
}

// printSettings 在开始执行前打印解析后的输入参数，便于排查流水线配置。
func printSettings(w io.Writer, cfg settings, version changelog.Version) {
	_, _ = fmt.Fprintln(w, "输入参数:")
	_, _ = fmt.Fprintf(w, "  mode=%s（运行模式）\n", cfg.mode)
	_, _ = fmt.Fprintf(w, "  version=%s（版本号）\n", version.Tag)
	_, _ = fmt.Fprintf(w, "  config_file=%s（配置文件）\n", cfg.configFile)
	_, _ = fmt.Fprintf(w, "  workspace=%s（工作区）\n", cfg.workspace)
	_, _ = fmt.Fprintf(w, "  out_file=%s（正文输出文件）\n", cfg.outFile)
	_, _ = fmt.Fprintf(w, "  repo_url=%s（仓库地址）\n", cfg.repoURL)
	_, _ = fmt.Fprintf(w, "  download_base=%s（下载地址前缀）\n", cfg.downloadBase)
	_, _ = fmt.Fprintf(w, "  stable_url=%s（稳定版页面）\n", cfg.stableURL)
	_, _ = fmt.Fprintf(w, "  commit_url=%s（提交链接前缀）\n", cfg.commitURL)
	_, _ = fmt.Fprintf(w, "  commit=%s（指定提交）\n", cfg.commit)
	_, _ = fmt.Fprintf(w, "  build_time=%s（构建时间）\n", cfg.buildTime)
	_, _ = fmt.Fprintf(w, "  artifact_dir=%s（制品目录）\n", cfg.artifactDir)
	_, _ = fmt.Fprintf(w, "  artifact_layout=%s（制品布局）\n", cfg.artifactLayout)
	_, _ = fmt.Fprintf(w, "  artifact_exclude=%s（精确排除的制品文件名）\n", strings.Join(cfg.artifactExclude, ","))
	_, _ = fmt.Fprintf(w, "  artifact_exclude_prefix=%s（按前缀排除的制品文件名）\n", strings.Join(cfg.artifactExcludePrefix, ","))
	_, _ = fmt.Fprintf(w, "  download_icons=%s（启用的下载表格图标）\n", strings.Join(cfg.downloadIcons, ","))
	_, _ = fmt.Fprintf(w, "  changelog_limit=%d（变更日志条数上限）\n", cfg.changelogLimit)
	_, _ = fmt.Fprintf(w, "  fetch_tags=%t（是否拉取 Tag）\n", cfg.fetchTags)
	_, _ = fmt.Fprintf(w, "  fetch_history=%t（是否补全历史）\n", cfg.fetchHistory)
	if cfg.firstRelease != "" {
		// %q 转义换行等控制字符，避免多行文案打乱参数日志格式；中文等可打印字符原样保留。
		_, _ = fmt.Fprintf(w, "  first_release=%q（首次发布正文）\n", cfg.firstRelease)
	}
}

func readSettings() (settings, changelog.Version, error) {
	cfg := settings{
		mode:           strings.TrimSpace(os.Getenv("INPUT_MODE")),
		version:        strings.TrimSpace(os.Getenv("INPUT_VERSION")),
		workspace:      getEnv("INPUT_WORKSPACE", getEnv("GITHUB_WORKSPACE", ".")),
		outFile:        "release_body.md",
		artifactDir:    "dist",
		artifactLayout: "single",
		changelogLimit: 50,
		fetchTags:      true,
		fetchHistory:   true,
	}
	var errs []string
	if cfg.mode != modeChangelog && cfg.mode != modeRelease && cfg.mode != modeIssue && cfg.mode != modeDiscussions {
		errs = append(errs, fmt.Sprintf("INPUT_MODE 必须是 changelog / release / issue / discussions，当前值: %q", cfg.mode))
	}
	version, err := changelog.ParseVersion(cfg.version)
	if err != nil {
		errs = append(errs, "INPUT_VERSION "+err.Error())
	}
	workspace, err := filepath.Abs(cfg.workspace)
	if err != nil {
		return settings{}, changelog.Version{}, fmt.Errorf("工作区路径无效: %w", err)
	}
	cfg.workspace = workspace

	// 优先级：with 参数（INPUT_* 环境变量）> 配置文件 mode 细分 > 配置文件全局 > 内置默认值。
	// 这里先合并配置文件，后面再用非空环境变量覆盖。
	configFileValue := strings.TrimSpace(os.Getenv("INPUT_CONFIG_FILE"))
	if err := mergeConfigFile(workspace, configFileValue, cfg.mode, &cfg); err != nil {
		return settings{}, changelog.Version{}, err
	}

	if value := strings.TrimSpace(os.Getenv("INPUT_OUT_FILE")); value != "" {
		cfg.outFile = value
	}
	if value := firstEnv("INPUT_REPO_URL"); value != "" {
		cfg.repoURL = value
	}
	if value := strings.TrimSpace(os.Getenv("INPUT_DOWNLOAD_BASE")); value != "" {
		cfg.downloadBase = value
	}
	if value := strings.TrimSpace(os.Getenv("INPUT_STABLE_URL")); value != "" {
		cfg.stableURL = value
	}
	if value := strings.TrimSpace(os.Getenv("INPUT_COMMIT_URL")); value != "" {
		cfg.commitURL = value
	}
	if value := strings.TrimSpace(os.Getenv("INPUT_COMMIT")); value != "" {
		cfg.commit = value
	}
	if cfg.commit == "" {
		cfg.commit = strings.TrimSpace(os.Getenv("GITHUB_SHA"))
	}
	if value := strings.TrimSpace(os.Getenv("INPUT_BUILD_TIME")); value != "" {
		cfg.buildTime = value
	}
	if value := strings.TrimSpace(os.Getenv("INPUT_ARTIFACT_DIR")); value != "" {
		cfg.artifactDir = value
	}
	if value := strings.TrimSpace(os.Getenv("INPUT_ARTIFACT_LAYOUT")); value != "" {
		cfg.artifactLayout = value
	}
	if value := strings.TrimSpace(os.Getenv("INPUT_ARTIFACT_EXCLUDE")); value != "" {
		cfg.artifactExclude = splitList(value)
	}
	if value := strings.TrimSpace(os.Getenv("INPUT_ARTIFACT_EXCLUDE_PREFIX")); value != "" {
		cfg.artifactExcludePrefix = splitList(value)
	}
	if value := strings.TrimSpace(os.Getenv("INPUT_DOWNLOAD_ICONS")); value != "" {
		cfg.downloadIcons = splitList(value)
	}
	// 未配置或配置为空时回退到默认排除规则。
	if len(cfg.artifactExclude) == 0 {
		cfg.artifactExclude = defaultArtifactExclude
	}
	if len(cfg.artifactExcludePrefix) == 0 {
		cfg.artifactExcludePrefix = defaultArtifactExcludePrefix
	}
	if cfg.repoURL == "" {
		cfg.repoURL = githubRepositoryURL()
	}
	if value := strings.TrimSpace(os.Getenv("INPUT_CHANGELOG_LIMIT")); value != "" {
		cfg.changelogLimit, err = strconv.Atoi(value)
		if err != nil || cfg.changelogLimit < 0 {
			errs = append(errs, fmt.Sprintf("INPUT_CHANGELOG_LIMIT 必须是非负整数，当前值: %q", value))
		}
	}
	if cfg.changelogLimit < 0 {
		errs = append(errs, fmt.Sprintf("changelog_limit 必须是非负整数，当前值: %d", cfg.changelogLimit))
	}
	if value := strings.TrimSpace(os.Getenv("INPUT_FIRST_RELEASE")); value != "" {
		cfg.firstRelease = value
	}
	if icons, err := changelog.ValidateDownloadIcons(cfg.downloadIcons); err != nil {
		errs = append(errs, err.Error())
	} else {
		cfg.downloadIcons = icons
	}
	if cfg.artifactLayout != "single" && cfg.artifactLayout != "triplet" {
		errs = append(errs, fmt.Sprintf("INPUT_ARTIFACT_LAYOUT 必须是 single / triplet，当前值: %q", cfg.artifactLayout))
	}
	if cfg.commit != "" && !changelog.ValidCommit(cfg.commit) {
		errs = append(errs, "INPUT_COMMIT 必须是 40 位小写十六进制 SHA")
	}
	if strings.ContainsAny(cfg.buildTime, "\r\n") {
		errs = append(errs, "INPUT_BUILD_TIME 不能包含换行")
	}
	var boolErr error
	cfg.fetchTags, boolErr = parseBoolEnv("INPUT_FETCH_TAGS", cfg.fetchTags)
	if boolErr != nil {
		errs = append(errs, boolErr.Error())
	}
	cfg.fetchHistory, boolErr = parseBoolEnv("INPUT_FETCH_HISTORY", cfg.fetchHistory)
	if boolErr != nil {
		errs = append(errs, boolErr.Error())
	}
	if cfg.mode == modeRelease || isIssueLike(cfg.mode) {
		if cfg.mode == modeRelease && cfg.repoURL == "" && (cfg.downloadBase == "" || cfg.commitURL == "") {
			errs = append(errs, "release 模式需要 GitHub 仓库信息或 INPUT_REPO_URL；离线渲染时请同时提供 INPUT_DOWNLOAD_BASE 与 INPUT_COMMIT_URL")
		}
		if cfg.repoURL != "" && !changelog.ValidHTTPURL(cfg.repoURL) {
			errs = append(errs, "INPUT_REPO_URL 必须是 http(s) URL")
		}
		for name, value := range map[string]string{"INPUT_DOWNLOAD_BASE": cfg.downloadBase, "INPUT_STABLE_URL": cfg.stableURL, "INPUT_COMMIT_URL": cfg.commitURL} {
			if value != "" && !changelog.ValidHTTPURL(value) {
				errs = append(errs, name+" 必须是 http(s) URL")
			}
		}
	}
	if len(errs) > 0 {
		return settings{}, changelog.Version{}, fmt.Errorf("参数校验失败:\n  - %s", strings.Join(errs, "\n  - "))
	}
	cfg.outFile = resolveWorkspacePath(workspace, cfg.outFile)
	cfg.artifactDir = resolveWorkspacePath(workspace, cfg.artifactDir)
	cfg.repoURL = strings.TrimRight(cfg.repoURL, "/")
	// changelog / release 两种模式都要渲染提交链接；未显式指定时由 repo_url 推导。
	if cfg.commitURL == "" && cfg.repoURL != "" {
		cfg.commitURL = cfg.repoURL + "/commit"
	}
	if cfg.mode == modeRelease || isIssueLike(cfg.mode) {
		if cfg.mode == modeRelease && cfg.downloadBase == "" {
			cfg.downloadBase = cfg.repoURL + "/releases/download/" + version.Tag
		}
		if cfg.stableURL == "" && cfg.repoURL != "" {
			cfg.stableURL = cfg.repoURL + "/releases"
		}
		cfg.downloadBase = strings.TrimRight(cfg.downloadBase, "/")
	}
	cfg.commitURL = strings.TrimRight(cfg.commitURL, "/")
	// 下载统计依赖 shields.io 的 GitHub Releases 徽章，需要 owner/repo 形式的仓库标识。
	cfg.githubRepository = parseGitHubRepository(os.Getenv("GITHUB_REPOSITORY"), cfg.repoURL, cfg.downloadBase)
	return cfg, version, nil
}

// writeResult 把正文写入文件并输出到 stdout。
func writeResult(outFile, body string, stdout io.Writer) error {
	if !strings.HasSuffix(body, "\n") {
		body += "\n"
	}
	if err := os.WriteFile(outFile, []byte(body), 0o644); err != nil { // #nosec G306 -- 正文需供后续 GitHub Actions 步骤读取。
		return fmt.Errorf("写入正文失败: %w", err)
	}
	if err := os.Chmod(outFile, 0o644); err != nil { // #nosec G302 -- 正文需供后续 GitHub Actions 步骤读取。
		return fmt.Errorf("调整正文文件权限失败: %w", err)
	}
	if _, err := io.WriteString(stdout, body); err != nil {
		return fmt.Errorf("输出正文失败: %w", err)
	}
	return nil
}

// writeStepOutputs 把生成结果写入 GITHUB_OUTPUT 供后续步骤读取。
func writeStepOutputs(cfg settings, result changelog.Result) error {
	outputWorkspace := getEnv("GITHUB_WORKSPACE", cfg.workspace)
	outputs := map[string]string{
		"body_file":      bodyFileOutput(outputWorkspace, cfg.outFile),
		"version":        result.Version.Tag,
		"previous_tag":   result.PreviousTag,
		"commit_count":   strconv.Itoa(result.CommitCount),
		"artifact_count": strconv.Itoa(result.ArtifactCount),
	}
	if cfg.mode == modeRelease || isIssueLike(cfg.mode) {
		outputs["build_time"] = result.BuildTime
		outputs["build_date"] = changelog.DisplayTime(result.BuildTime, changelog.LocalLocation())
	}
	return writeOutputs(outputs)
}

func writeOutputs(outputs map[string]string) error {
	path := strings.TrimSpace(os.Getenv("GITHUB_OUTPUT"))
	if path == "" {
		return fmt.Errorf("缺少 GITHUB_OUTPUT，无法写入步骤输出")
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600) // #nosec G304,G703 -- GITHUB_OUTPUT 由 GitHub Runner 提供。
	if err != nil {
		return fmt.Errorf("打开 GITHUB_OUTPUT 失败: %w", err)
	}
	keys := make([]string, 0, len(outputs))
	for key := range outputs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		value := outputs[key]
		if strings.ContainsAny(value, "\r\n") {
			_ = file.Close()
			return fmt.Errorf("输出 %s 包含换行，无法通过 GITHUB_OUTPUT 传递", key)
		}
		if _, err := fmt.Fprintf(file, "%s=%s\n", key, value); err != nil {
			_ = file.Close()
			return fmt.Errorf("写入输出 %s 失败: %w", key, err)
		}
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("关闭 GITHUB_OUTPUT 失败: %w", err)
	}
	return nil
}

func bodyFileOutput(workspace, outFile string) string {
	relative, err := filepath.Rel(workspace, outFile)
	if err != nil || !filepath.IsLocal(relative) || relative == "." {
		return outFile
	}
	return filepath.ToSlash(relative)
}

func resolveWorkspacePath(workspace, value string) string {
	if filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	return filepath.Join(workspace, value)
}

func githubRepositoryURL() string {
	server := strings.TrimRight(strings.TrimSpace(os.Getenv("GITHUB_SERVER_URL")), "/")
	repository := strings.Trim(strings.TrimSpace(os.Getenv("GITHUB_REPOSITORY")), "/")
	if server == "" || repository == "" {
		return ""
	}
	return server + "/" + repository
}

// parseGitHubRepository 依次解析入参中的仓库标识，返回 owner/repo；无法解析时返回空串。
// 支持 owner/repo 形式与 github.com 的仓库地址，其它站点（如 GitHub Enterprise）无公开统计接口，直接跳过。
func parseGitHubRepository(values ...string) string {
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if !strings.Contains(value, "://") {
			if repository, ok := trimRepositoryPath(value); ok {
				return repository
			}
			continue
		}
		parsed, err := url.Parse(value)
		if err != nil || !strings.EqualFold(parsed.Host, "github.com") {
			continue
		}
		if repository, ok := trimRepositoryPath(parsed.Path); ok {
			return repository
		}
	}
	return ""
}

// trimRepositoryPath 从 owner/repo/... 形式的路径中取出 owner/repo。
func trimRepositoryPath(path string) (string, bool) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return "", false
	}
	return parts[0] + "/" + strings.TrimSuffix(parts[1], ".git"), true
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// splitList 按逗号拆分多值参数，去掉前后空格和空项。
func splitList(value string) []string {
	var items []string
	for item := range strings.SplitSeq(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			items = append(items, item)
		}
	}
	return items
}

func firstEnv(keys ...string) string {
	for _, key := range keys {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return strings.TrimRight(value, "/")
		}
	}
	return ""
}

func parseBoolEnv(key string, fallback bool) (bool, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s 必须是布尔值，当前值: %q", key, value)
	}
	return parsed, nil
}
