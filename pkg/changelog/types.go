package changelog

// Options 是生成更新内容与 Release 正文所需的参数。
// 这里只保留核心逻辑需要的字段，GitHub Actions 相关的输入解析由调用方完成。
type Options struct {
	// RepoURL 仓库地址，用于生成提交、issue、@ 提及等链接。
	RepoURL string
	// CommitURL 提交链接前缀；为空时不渲染提交链接。
	CommitURL string
	// DownloadBase 发布附件下载地址前缀。
	DownloadBase string
	// StableURL 稳定版页面地址，预发布正文会引用它。
	StableURL string
	// ArtifactDir 发布产物目录。
	ArtifactDir string
	// ArtifactLayout 产物布局，single 或 triplet。
	ArtifactLayout string
	// ArtifactExclude 不进下载表格的完整文件名列表，精确匹配。
	ArtifactExclude []string
	// ArtifactExcludePrefix 不进下载表格的文件名前缀列表。
	ArtifactExcludePrefix []string
	// DownloadIcons 下载表格启用的图标列，如 downloads、virustotal。
	DownloadIcons []string
	// GitHubRepository GitHub 仓库（owner/repo），用于渲染下载统计徽章；为空时不渲染统计。
	GitHubRepository string
	// ChangelogLimit 每个分组最多列出的提交条数。
	ChangelogLimit int
	// FirstRelease 首次发布（无更早基准 Tag）时的自定义正文。
	FirstRelease string
	// BuildTime 构建时间；为空时使用当前时间。
	BuildTime string
	// Commit 指定的提交 SHA；为空时取 HEAD。
	Commit string
}

// Result 是生成结果，包含更新内容、发布信息和产物列表。
type Result struct {
	Version        Version
	Changelog      string
	PreviousTag    string
	Commit         string
	CommitURL      string
	RepoURL        string
	DownloadBase   string
	StableURL      string
	BuildTime      string
	ArtifactDir    string
	ArtifactLayout string
	Artifacts      []Artifact
	ArtifactCount  int
	CommitCount    int
	HasChecksums   bool
	DownloadIcons  []string
	// GitHubRepository GitHub 仓库（owner/repo），无法解析时为空，下载统计单元格留空。
	GitHubRepository string
	Checksums        map[string]string
}
