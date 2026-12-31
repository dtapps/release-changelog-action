package changelog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeArtifact(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestParseArtifact(t *testing.T) {
	for _, tc := range []struct {
		name, platform, arch, ext, app, kind string
	}{
		{"App-1.2.3-nightly.20261128-linux-amd64.tar.gz", "Linux", "x86_64", ".tar.gz", "App", ""},
		{"App_amd64.deb", "Linux", "x86_64", ".deb", "App", ""},
		{"App_x86_64.ipk", "Linux", "x86_64", ".ipk", "App", ""},
		{"App-arm64.fpk", "fnOS", "ARM64", ".fpk", "App", ""},
		{"FnMusicSync-0.1.34-linux-amd64.fpk", "fnOS", "x86_64", ".fpk", "FnMusicSync", ""},
		{"App-windows-amd64-install.exe", "Windows", "x86_64", ".exe", "App", "installer"},
		{"Kai-1.0.0-beta.1-windows-amd64-installer.exe", "Windows", "x86_64", ".exe", "Kai", "installer"},
		{"Kai-0.2.11-nightly.20261208-windows-amd64-install.exe", "Windows", "x86_64", ".exe", "Kai", "installer"},
		{"App-darwin-arm64.zip", "macOS", "ARM64", ".zip", "App", ""},
		{"CertFlow-1.0.0-rc.6-darwin-amd64.app.zip", "macOS", "x86_64", ".app.zip", "CertFlow", ""},
		{"CertFlow-1.0.0-rc.6-darwin-arm64.app.zip", "macOS", "ARM64", ".app.zip", "CertFlow", ""},
		{"App-darwin-arm64.app.zip", "macOS", "ARM64", ".app.zip", "App", ""},
		{"Kai-1.0.0-beta.1-darwin-arm64.dmg", "macOS", "ARM64", ".dmg", "Kai", ""},
		{"Kai-1.0.0-beta.1-darwin-amd64.dmg", "macOS", "x86_64", ".dmg", "Kai", ""},
		{"backend-linux-amd64.pkg.tar.zst", "Linux", "x86_64", ".pkg.tar.zst", "backend", ""},
		{"App-arm64.xbps", "Linux", "ARM64", ".xbps", "App", ""},
		{"App-windows-amd64.msix", "Windows", "x86_64", ".msix", "App", ""},
		{"wake-demo.dmg", "macOS", "", ".dmg", "wake", ""},
		{"wake-demo.msix", "Windows", "", ".msix", "wake", ""},
		// GoReleaser / nfpm 常见格式与架构名。
		{"App-1.2.3-linux-amd64.tar.xz", "Linux", "x86_64", ".tar.xz", "App", ""},
		{"App-1.2.3-linux-amd64.tgz", "Linux", "x86_64", ".tgz", "App", ""},
		{"App-1.2.3-linux-amd64.tzst", "Linux", "x86_64", ".tzst", "App", ""},
		{"App-1.2.3-linux-386.tar.gz", "Linux", "x86", ".tar.gz", "App", ""},
		{"App-1.2.3-linux-armv7.tar.gz", "Linux", "ARMv7", ".tar.gz", "App", ""},
		{"App-1.2.3-linux-ppc64le.rpm", "Linux", "PPC64LE", ".rpm", "App", ""},
		{"App-1.2.3-linux-riscv64.deb", "Linux", "RISCV64", ".deb", "App", ""},
		{"App-1.2.3-linux-amd64.snap", "Linux", "x86_64", ".snap", "App", ""},
		{"App-1.2.3-windows-amd64.msi", "Windows", "x86_64", ".msi", "App", ""},
		{"App-1.2.3-windows-amd64.nupkg", "Windows", "x86_64", ".nupkg", "App", ""},
		{"App-1.2.3-darwin-arm64.pkg", "macOS", "ARM64", ".pkg", "App", ""},
		{"App-1.2.3-darwin-amd64.tar.zst", "macOS", "x86_64", ".tar.zst", "App", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			item := Artifact{Name: tc.name}
			if !parseArtifact(&item) {
				t.Fatal("parseArtifact() rejected file")
			}
			if item.Platform != tc.platform || item.Arch != tc.arch || item.Ext != tc.ext || item.App != tc.app || item.Kind != tc.kind {
				t.Fatalf("artifact = %+v", item)
			}
		})
	}
	for _, name := range []string{"SHA256SUMS", "notes.md", "metadata.json", "binary"} {
		if parseArtifact(&Artifact{Name: name}) {
			t.Errorf("parseArtifact(%q) should reject file", name)
		}
	}
}

func TestListArtifactsSortsAndFilters(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{
		"App-darwin-arm64.tar.gz", "App-windows-amd64.exe.zip", "App-linux-amd64.tar.gz",
		"App-linux-arm64.tar.gz", "SHA256SUMS", "notes.md",
	} {
		writeArtifact(t, dir, name, "x")
	}
	items, err := listArtifacts(dir, "single", ArtifactFilter{})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, item := range items {
		names = append(names, item.Name)
	}
	want := []string{"App-linux-amd64.tar.gz", "App-linux-arm64.tar.gz", "App-windows-amd64.exe.zip", "App-darwin-arm64.tar.gz"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("names = %v, want %v", names, want)
	}
}

func TestListArtifactsRejectsEmpty(t *testing.T) {
	dir := t.TempDir()
	writeArtifact(t, dir, "SHA256SUMS", "x")
	if _, err := listArtifacts(dir, "single", ArtifactFilter{}); err == nil {
		t.Fatal("expected empty artifact error")
	}
}

func TestListArtifactsExcludesExactNameAndPrefix(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{
		"App-linux-amd64.tar.gz", "App-linux-arm64.tar.gz", "App-windows-amd64.exe.zip",
		"App-darwin-arm64.zip", "App-debug-linux-amd64.tar.gz",
	} {
		writeArtifact(t, dir, name, "x")
	}
	items, err := listArtifacts(dir, "single", ArtifactFilter{
		Exclude:       []string{"App-linux-amd64.tar.gz"},
		ExcludePrefix: []string{"App-debug", "App-windows"},
	})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, item := range items {
		names = append(names, item.Name)
	}
	want := []string{"App-linux-arm64.tar.gz", "App-darwin-arm64.zip"}
	if strings.Join(names, ",") != strings.Join(want, ",") {
		t.Fatalf("names = %v, want %v", names, want)
	}
}

func TestListArtifactsReportsFullyExcluded(t *testing.T) {
	dir := t.TempDir()
	writeArtifact(t, dir, "App-linux-amd64.tar.gz", "x")
	writeArtifact(t, dir, "App-windows-amd64.exe.zip", "x")
	_, err := listArtifacts(dir, "single", ArtifactFilter{ExcludePrefix: []string{"App-"}})
	if err == nil || !strings.Contains(err.Error(), "全部排除") {
		t.Fatalf("err = %v, want fully excluded error", err)
	}
}

func TestListArtifactsTripletSortsByComponent(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"reporter-linux-amd64.tar.gz", "backend-darwin-arm64.tar.gz", "backend-linux-amd64.tar.gz"} {
		writeArtifact(t, dir, name, "x")
	}
	items, err := listArtifacts(dir, "triplet", ArtifactFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if items[0].Component != "backend" || items[0].Platform != "Linux" || items[1].Component != "backend" || items[2].Component != "reporter" {
		t.Fatalf("items = %+v", items)
	}
}

func TestDescribeArtifact(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"App-darwin-arm64.zip", "macOS 应用包（zip，解压得到 App.app）"},
		{"CertFlow-1.0.0-rc.6-darwin-amd64.app.zip", "macOS 应用包（zip，解压得到 CertFlow.app）"},
		{"Kai-1.0.0-beta.1-darwin-arm64.dmg", "macOS 安装镜像（dmg，拖入 Applications）"},
		{"App_amd64.deb", "Debian/Ubuntu 安装包（dpkg -i）"},
		{"App-arm64.fpk", "飞牛 fnOS 应用包（应用中心 → 手动安装）"},
		{"FnMusicSync-0.1.34-linux-amd64.fpk", "飞牛 fnOS 应用包（应用中心 → 手动安装）"},
		{"App-windows-amd64-install.exe", "Windows 安装程序（exe，双击安装）"},
		{"Kai-1.0.0-beta.1-windows-amd64-installer.exe", "Windows 安装程序（exe，双击安装）"},
		{"App-windows-amd64.exe", "Windows 可执行程序（exe，下载后直接运行）"},
		{"App-linux-amd64.tar.gz", "Linux 通用包（tar.gz，解压即用）"},
		{"App-linux-amd64.zip", "App 安装包（.zip）"},
		{"wake-demo.dmg", "macOS 安装镜像（dmg，拖入 Applications）"},
		{"App-arm64.xbps", "Void Linux 安装包（xbps-install）"},
		{"App-windows-amd64.msix", "Windows 应用包（msix，双击安装）"},
		{"App-1.2.3-windows-amd64.msi", "Windows 安装程序（msi，双击安装）"},
		{"App-1.2.3-windows-amd64.nupkg", "Chocolatey 安装包（choco install）"},
		{"App-1.2.3-linux-amd64.snap", "Snap 安装包（snap install --dangerous）"},
		{"App-1.2.3-darwin-arm64.pkg", "macOS 安装包（pkg，双击安装）"},
		{"App-1.2.3-linux-amd64.tgz", "App 安装包（.tgz）"},
	} {
		item := Artifact{Name: tc.name}
		parseArtifact(&item)
		if got := describeArtifact(item); got != tc.want {
			t.Errorf("describeArtifact(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
	t.Setenv("DESC_LINUX_DEB", "自定义 deb")
	item := Artifact{Name: "App_amd64.deb"}
	parseArtifact(&item)
	if got := describeArtifact(item); got != "自定义 deb" {
		t.Fatalf("override = %q", got)
	}
}

func TestFormatSize(t *testing.T) {
	for _, tc := range []struct {
		size int64
		want string
	}{{0, "0B"}, {1023, "1023B"}, {1024, "1K"}, {1024 * 1024, "1M"}} {
		if got := formatSize(tc.size); got != tc.want {
			t.Errorf("formatSize(%d) = %q, want %q", tc.size, got, tc.want)
		}
	}
}

func TestBuildRelease(t *testing.T) {
	t.Setenv("TZ", "UTC")
	dir := t.TempDir()
	writeArtifact(t, dir, "App-linux-amd64.tar.gz", strings.Repeat("x", 2048))
	writeArtifact(t, dir, "App-windows-amd64.exe.zip", "x")
	writeArtifact(t, dir, "SHA256SUMS", "sum")
	repo := &fakeRepository{tags: []string{"v1.0.0"}, commits: []Commit{{SHA: strings.Repeat("a", 40), Short: "aaaaaaa", Subject: "feat: 新功能", Author: "dtapps"}}}
	version, _ := ParseVersion("v1.1.0-rc.1")
	options := Options{
		ArtifactDir: dir,
		RepoURL:     "https://github.com/dtapps/app", CommitURL: "https://github.com/dtapps/app/commit",
		DownloadBase: "https://github.com/dtapps/app/releases/download/v1.1.0-rc.1",
		StableURL:    "https://github.com/dtapps/app/releases", ArtifactLayout: "single", ChangelogLimit: 50,
		BuildTime: "2026-11-28T00:00:00Z",
	}
	result, err := BuildRelease(repo, version, options)
	if err != nil {
		t.Fatal(err)
	}
	if result.ArtifactCount != 2 || result.CommitCount != 1 || !result.HasChecksums || result.PreviousTag != "v1.0.0" {
		t.Fatalf("result = %+v", result)
	}
	body, err := RenderRelease(result)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"## ⚠️ 预发布版本", "| 版本号 | v1.1.0-rc.1 |", "| 提交 | [aaaaaaa](",
		"| 构建时间 | 2026-11-28 00:00:00 +00:00 (UTC) |", "| Linux | x86_64 | [App-linux-amd64.tar.gz]", "2K", "Windows（PowerShell）",
		"Get-FileHash .\\App-windows-amd64.exe.zip -Algorithm SHA256", "## 校验", "## 更新内容",
		"- [[`aaaaaaa`](https://github.com/dtapps/app/commit/" + strings.Repeat("a", 40) + ")] **-** 新功能 (dtapps)",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "SHA256SUMS |") {
		t.Fatalf("checksum file should not appear in download table:\n%s", body)
	}
	if strings.Contains(body, "**macOS**") {
		t.Fatalf("没有 macOS 制品时不应出现 macOS 校验命令:\n%s", body)
	}
}

func TestRenderReleaseChecksumCommandsFollowPlatforms(t *testing.T) {
	version, _ := ParseVersion("v1.0.0")
	for _, tc := range []struct {
		name      string
		artifacts []Artifact
		want      []string
		notWant   []string
	}{
		{"仅 Linux", []Artifact{{Name: "App-linux-amd64.tar.gz", Platform: "Linux"}}, []string{"**Linux**"}, []string{"**macOS**", "**Windows"}},
		{"仅 macOS", []Artifact{{Name: "App-darwin-arm64.zip", Platform: "macOS"}}, []string{"**macOS**"}, []string{"**Linux**", "**Windows"}},
		{"fnOS 归入 sha256sum", []Artifact{{Name: "App-arm64.fpk", Platform: "fnOS"}}, []string{"**Linux**"}, []string{"**macOS**", "**Windows"}},
		{"Windows 逐文件列出", []Artifact{
			{Name: "App-windows-amd64.exe.zip", Platform: "Windows"},
			{Name: "App-windows-arm64.exe.zip", Platform: "Windows"},
		}, []string{"App-windows-amd64.exe.zip", "App-windows-arm64.exe.zip"}, []string{"**Linux**", "**macOS**"}},
		{"未知平台回退通用命令", []Artifact{{Name: "App-freebsd-amd64.tar.gz", Platform: "freebsd"}}, []string{"**通用（Linux / Unix）**"}, []string{"**Linux**", "**macOS**", "**Windows"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := Result{
				Version: version, Changelog: "首次发布", BuildTime: "2026-11-28 00:00:00 +00:00 (UTC)",
				ArtifactLayout: "single", Artifacts: tc.artifacts, ArtifactCount: len(tc.artifacts), HasChecksums: true,
			}
			body, err := RenderRelease(result)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tc.want {
				if !strings.Contains(body, want) {
					t.Errorf("body missing %q:\n%s", want, body)
				}
			}
			for _, notWant := range tc.notWant {
				if strings.Contains(body, notWant) {
					t.Errorf("body should not contain %q:\n%s", notWant, body)
				}
			}
		})
	}
}

func TestBuildReleaseFormatsProvidedBuildTime(t *testing.T) {
	for _, tc := range []struct {
		name     string
		timezone string
		input    string
		want     string
		wantErr  bool
	}{
		{name: "RFC3339 UTC", timezone: "UTC", input: "2026-11-28T05:11:46Z", want: "2026-11-28 05:11:46 +00:00 (UTC)"},
		{name: "RFC3339 to local", timezone: "Asia/Shanghai", input: "2026-11-28T05:11:46Z", want: "2026-11-28 13:11:46 +08:00 (Asia/Shanghai)"},
		{name: "date time", timezone: "Asia/Shanghai", input: "2026-11-28 05:11:46", want: "2026-11-28 05:11:46 +08:00 (Asia/Shanghai)"},
		{name: "date only", timezone: "UTC", input: "2026-11-28", want: "2026-11-28 00:00:00 +00:00 (UTC)"},
		{name: "invalid", timezone: "UTC", input: "not-a-time", wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TZ", tc.timezone)
			dir := t.TempDir()
			writeArtifact(t, dir, "App-linux-amd64.tar.gz", "x")
			version, _ := ParseVersion("v1.0.0")
			options := Options{
				ArtifactDir:    dir,
				ArtifactLayout: "single", ChangelogLimit: 50, BuildTime: tc.input,
			}
			repo := &fakeRepository{commits: []Commit{{SHA: strings.Repeat("a", 40), Short: "aaaaaaa", Subject: "feat: test", Author: "dtapps"}}}
			result, err := BuildRelease(repo, version, options)
			if tc.wantErr {
				if err == nil {
					t.Fatal("BuildRelease() should reject invalid build time")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if result.BuildTime != tc.want {
				t.Fatalf("BuildTime = %q, want %q", result.BuildTime, tc.want)
			}
			body, err := RenderRelease(result)
			if err != nil {
				t.Fatal(err)
			}
			if want := "| 构建时间 | " + tc.want + " |"; !strings.Contains(body, want) {
				t.Fatalf("body missing %q:\n%s", want, body)
			}
		})
	}
}

func TestBuildReleaseDefaultBuildTimeUsesLocalTimezone(t *testing.T) {
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name     string
		timezone string
		location *time.Location
	}{
		{name: "local timezone", timezone: "Asia/Shanghai", location: location},
		{name: "UTC fallback", timezone: "Invalid/Timezone", location: time.UTC},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TZ", tc.timezone)
			dir := t.TempDir()
			writeArtifact(t, dir, "App-linux-amd64.tar.gz", "x")
			version, _ := ParseVersion("v1.0.0")
			options := Options{
				ArtifactDir:    dir,
				ArtifactLayout: "single", ChangelogLimit: 50,
			}
			before := time.Now().In(tc.location)
			result, err := BuildRelease(&fakeRepository{}, version, options)
			if err != nil {
				t.Fatal(err)
			}
			after := time.Now().In(tc.location)
			value, zone, found := strings.Cut(result.BuildTime, " (")
			if !found || !strings.HasSuffix(zone, ")") {
				t.Fatalf("BuildTime = %q, want timezone suffix", result.BuildTime)
			}
			if got, want := strings.TrimSuffix(zone, ")"), tc.location.String(); got != want {
				t.Fatalf("BuildTime zone = %q, want %q", got, want)
			}
			parsed, err := time.Parse(buildTimeLayout, value)
			if err != nil {
				t.Fatalf("BuildTime = %q, want %s format: %v", result.BuildTime, buildTimeLayout, err)
			}
			if parsed.Before(before.Add(-time.Second)) || parsed.After(after.Add(time.Second)) {
				t.Fatalf("BuildTime = %q, want current time in %s", result.BuildTime, tc.location)
			}
		})
	}
}

func TestRenderReleaseTripletAndNoChecksums(t *testing.T) {
	version, _ := ParseVersion("v1.0.0")
	result := Result{
		Version: version, Changelog: "首次发布", BuildTime: "2026-11-28 00:00:00 +00:00 (UTC)",
		ArtifactLayout: "triplet", DownloadBase: "https://example.com/dl", ArtifactCount: 1,
		Artifacts: []Artifact{{Name: "backend-linux-amd64.tar.gz", Platform: "Linux", Arch: "x86_64", Component: "backend", Ext: ".tar.gz", App: "backend"}},
	}
	body, err := RenderRelease(result)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "| 组件 | 平台 | 架构 | 文件 | 大小 | 说明 |") || !strings.Contains(body, "| backend | Linux | x86_64 |") {
		t.Fatalf("body = %q", body)
	}
	if strings.Contains(body, "## 校验") || strings.Contains(body, "预发布版本") {
		t.Fatalf("body = %q", body)
	}
}

func TestBuildIssueAndRender(t *testing.T) {
	t.Setenv("TZ", "UTC")
	version, _ := ParseVersion("v1.1.0")
	repo := &fakeRepository{
		tags:    []string{"v1.0.0"},
		commits: []Commit{{SHA: strings.Repeat("a", 40), Short: "aaaaaaa", Subject: "feat: 新功能", Author: "dtapps"}},
	}
	options := Options{
		RepoURL: "https://github.com/dtapps/app", CommitURL: "https://github.com/dtapps/app/commit",
		StableURL: "https://github.com/dtapps/app/releases", ChangelogLimit: 50, BuildTime: "2026-11-28T00:00:00Z",
	}
	result, err := BuildIssue(repo, version, options)
	if err != nil {
		t.Fatal(err)
	}
	if result.ArtifactCount != 0 || result.CommitCount != 1 || result.PreviousTag != "v1.0.0" {
		t.Fatalf("result = %+v", result)
	}
	body, err := RenderIssue(result)
	if err != nil {
		t.Fatal(err)
	}
	infoIndex := strings.Index(body, "## 发布信息")
	contentIndex := strings.Index(body, "### Features")
	if infoIndex < 0 || contentIndex < 0 || infoIndex > contentIndex {
		t.Fatalf("发布信息应在更新内容之前:\n%s", body)
	}
	if !strings.Contains(body, "| 版本号 | v1.1.0 |") || !strings.Contains(body, "- [[`aaaaaaa`]") {
		t.Fatalf("body = %q", body)
	}
	if strings.Contains(body, "## 下载") || strings.Contains(body, "## 校验") {
		t.Fatalf("issue 模式不应包含下载或校验部分:\n%s", body)
	}
}

func TestBuildReleaseDownloadStats(t *testing.T) {
	dir := t.TempDir()
	writeArtifact(t, dir, "App-linux-amd64.tar.gz", "x")
	current, _ := ParseVersion("v1.1.0")
	opts := Options{
		ArtifactDir: dir, DownloadBase: "https://github.com/dtapps/app/releases/download/v1.1.0",
		ArtifactLayout: "single", ChangelogLimit: 50, DownloadIcons: []string{"downloads"},
		GitHubRepository: "dtapps/app",
	}
	result, err := BuildRelease(&fakeRepository{}, current, opts)
	if err != nil {
		t.Fatal(err)
	}
	body, err := RenderRelease(result)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "| 平台 | 架构 | 文件 | 大小 | 下载 | 说明 |") {
		t.Fatalf("missing downloads column:\n%s", body)
	}
	wantAsset := "![下载量](https://img.shields.io/github/downloads/dtapps/app/v1.1.0/App-linux-amd64.tar.gz?style=flat-square&label=&displayAssetName=false)"
	if !strings.Contains(body, wantAsset+" | Linux 通用包（tar.gz，解压即用） |") {
		t.Fatalf("missing per-asset download badge:\n%s", body)
	}
	wantTotal := "| 下载量 | ![下载量](https://img.shields.io/github/downloads/dtapps/app/v1.1.0/total?style=flat-square&label=) |"
	if !strings.Contains(body, wantTotal) {
		t.Fatalf("missing total download badge:\n%s", body)
	}
	// 无法解析出 GitHub 仓库时留空，不影响正文生成。
	opts.GitHubRepository = ""
	result, err = BuildRelease(&fakeRepository{}, current, opts)
	if err != nil {
		t.Fatal(err)
	}
	body, err = RenderRelease(result)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "| 平台 | 架构 | 文件 | 大小 | 下载 | 说明 |") || strings.Contains(body, "img.shields.io") || strings.Contains(body, "| 下载量 |") {
		t.Fatalf("unknown repository should render an empty column:\n%s", body)
	}
}

func TestBuildIssueDownloadStats(t *testing.T) {
	repo := &fakeRepository{tags: []string{"v1.0.0"}, commits: []Commit{{SHA: strings.Repeat("a", 40), Short: "aaaaaaa", Subject: "feat: 新功能", Author: "dtapps"}}}
	current, _ := ParseVersion("v1.1.0")
	result, err := BuildIssue(repo, current, Options{
		RepoURL: "https://github.com/dtapps/app", CommitURL: "https://github.com/dtapps/app/commit",
		StableURL: "https://github.com/dtapps/app/releases", ChangelogLimit: 50, BuildTime: "2026-11-28T00:00:00Z",
		DownloadIcons: []string{"downloads"}, GitHubRepository: "dtapps/app",
	})
	if err != nil {
		t.Fatal(err)
	}
	body, err := RenderIssue(result)
	if err != nil {
		t.Fatal(err)
	}
	wantTotal := "| 下载量 | ![下载量](https://img.shields.io/github/downloads/dtapps/app/v1.1.0/total?style=flat-square&label=) |"
	if !strings.Contains(body, wantTotal) {
		t.Fatalf("issue 模式发布信息应包含下载量:\n%s", body)
	}
}

func TestValidateDownloadIcons(t *testing.T) {
	icons, err := ValidateDownloadIcons([]string{"virustotal", "virustotal"})
	if err != nil || len(icons) != 1 || icons[0] != "virustotal" {
		t.Fatalf("ValidateDownloadIcons() = %v, %v", icons, err)
	}
	if _, err := ValidateDownloadIcons([]string{"unknown"}); err == nil || !strings.Contains(err.Error(), "virustotal") {
		t.Fatalf("expected unknown icon error listing allowed values, got %v", err)
	}
}

func TestBuildReleaseDownloadIcons(t *testing.T) {
	dir := t.TempDir()
	writeArtifact(t, dir, "App-linux-amd64.tar.gz", "x")
	writeArtifact(t, dir, "App-windows-amd64.exe.zip", "x")
	hash := strings.Repeat("a", 64)
	writeArtifact(t, dir, "SHA256SUMS", hash+"  App-linux-amd64.tar.gz\nbad  App-windows-amd64.exe.zip\n")
	repo := &fakeRepository{tags: []string{"v1.0.0"}, commits: []Commit{{SHA: strings.Repeat("a", 40), Short: "aaaaaaa", Subject: "feat: 新功能", Author: "dtapps"}}}
	current, _ := ParseVersion("v1.1.0")
	opts := Options{
		ArtifactDir: dir, DownloadBase: "https://github.com/dtapps/app/releases/download/v1.1.0",
		ArtifactLayout: "single", ChangelogLimit: 50, DownloadIcons: []string{"virustotal"},
	}
	result, err := BuildRelease(repo, current, opts)
	if err != nil {
		t.Fatal(err)
	}
	body, err := RenderRelease(result)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "| 平台 | 架构 | 文件 | 大小 | 安全扫描 | 说明 |") {
		t.Fatalf("missing VirusTotal column:\n%s", body)
	}
	wantIcon := "[![VirusTotal](https://img.shields.io/endpoint?url=https%3A%2F%2Fstats.dtapp.net%2Fvt%2F" + hash + ".json&style=flat-square&logo=virustotal&label=)](https://www.virustotal.com/gui/file/" + hash + ")"
	if !strings.Contains(body, wantIcon+" | Linux 通用包（tar.gz，解压即用） |") {
		t.Fatalf("missing VirusTotal icon for hashed artifact:\n%s", body)
	}
	if !strings.Contains(body, "|  | Windows 可执行程序包（zip，解压运行 .exe） |") {
		t.Fatalf("artifact without valid hash should have an empty cell:\n%s", body)
	}
	// 未开启时表格保持原样
	opts.DownloadIcons = nil
	result, err = BuildRelease(repo, current, opts)
	if err != nil {
		t.Fatal(err)
	}
	body, err = RenderRelease(result)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(body, "VirusTotal") || strings.Contains(body, "virustotal.com") {
		t.Fatalf("download_icons 未开启时不应渲染图标:\n%s", body)
	}
}

func TestBuildReleaseDownloadIconsWithoutChecksums(t *testing.T) {
	dir := t.TempDir()
	writeArtifact(t, dir, "App-linux-amd64.tar.gz", "x")
	current, _ := ParseVersion("v1.1.0")
	result, err := BuildRelease(&fakeRepository{}, current, Options{
		ArtifactDir: dir, ArtifactLayout: "single", ChangelogLimit: 50, DownloadIcons: []string{"virustotal"},
	})
	if err != nil {
		t.Fatal(err)
	}
	body, err := RenderRelease(result)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "| 平台 | 架构 | 文件 | 大小 | 安全扫描 | 说明 |") || !strings.Contains(body, "|  | Linux 通用包（tar.gz，解压即用） |") {
		t.Fatalf("no SHA256SUMS should still render an empty icon column:\n%s", body)
	}
	if strings.Contains(body, "virustotal.com/gui/file/") {
		t.Fatalf("no SHA256SUMS should not produce icon links:\n%s", body)
	}
}
