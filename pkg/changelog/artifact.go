package changelog

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// Artifact 表示一个可发布的产物文件。
type Artifact struct {
	Name      string
	Path      string
	Size      int64
	Platform  string
	Arch      string
	Component string
	Ext       string
	Kind      string
	App       string
}

// ArtifactFilter 是下载表格的排除规则。
// Exclude 按完整文件名精确匹配，ExcludePrefix 按文件名前缀匹配，命中任意一条即排除。
type ArtifactFilter struct {
	Exclude       []string
	ExcludePrefix []string
}

// Excluded 判断文件名是否命中排除规则。
func (f ArtifactFilter) Excluded(name string) bool {
	if slices.Contains(f.Exclude, name) {
		return true
	}
	for _, prefix := range f.ExcludePrefix {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

// listArtifacts 读取目录下的可发布产物。
// layout 为 triplet 时把包名首段作为组件名，用于多组件仓库的产物表格；filter 命中的文件不进入结果。
func listArtifacts(dir, layout string, filter ArtifactFilter) ([]Artifact, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("读取产物目录失败: %w", err)
	}
	var artifacts []Artifact
	excluded := 0
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		item := Artifact{Name: entry.Name(), Path: filepath.Join(dir, entry.Name())}
		if !parseArtifact(&item) {
			continue
		}
		if filter.Excluded(item.Name) {
			excluded++
			continue
		}
		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("读取产物 %s 失败: %w", item.Name, err)
		}
		item.Size = info.Size()
		if layout == "triplet" {
			item.Component = item.App
		}
		artifacts = append(artifacts, item)
	}
	if len(artifacts) == 0 {
		if excluded > 0 {
			return nil, fmt.Errorf("产物目录 %s 的制品已被 artifact_exclude / artifact_exclude_prefix 全部排除", dir)
		}
		return nil, fmt.Errorf("产物目录 %s 没有可发布的压缩包或安装包", dir)
	}
	sort.Slice(artifacts, func(i, j int) bool {
		a, b := artifacts[i], artifacts[j]
		if a.Component != b.Component {
			return a.Component < b.Component
		}
		if platformOrder(a.Platform) != platformOrder(b.Platform) {
			return platformOrder(a.Platform) < platformOrder(b.Platform)
		}
		if a.Arch != b.Arch {
			return archOrder(a.Arch) < archOrder(b.Arch) || archOrder(a.Arch) == archOrder(b.Arch) && a.Arch < b.Arch
		}
		return a.Name < b.Name
	})
	return artifacts, nil
}

func parseArtifact(item *Artifact) bool {
	name := item.Name
	for _, ext := range []string{".pkg.tar.zst", ".exe.zip", ".tar.gz", ".AppImage", ".deb", ".rpm", ".apk", ".ipk", ".fpk", ".zip", ".exe"} {
		if strings.HasSuffix(name, ext) {
			item.Ext = ext
			break
		}
	}
	if item.Ext == "" {
		return false
	}
	stem := strings.TrimSuffix(name, item.Ext)
	// -install / -installer 后缀都按 Windows 安装程序处理。
	if item.Ext == ".exe" {
		for _, suffix := range []string{"-installer", "-install"} {
			if strings.HasSuffix(stem, suffix) {
				item.Kind = "installer"
				stem = strings.TrimSuffix(stem, suffix)
				break
			}
		}
	}
	normalized := strings.ReplaceAll(strings.ReplaceAll(stem, "_", "-"), "x86-64", "amd64")
	parts := strings.Split(normalized, "-")
	if len(parts) == 0 || parts[0] == "" {
		return false
	}
	item.App = parts[0]
	if len(parts) < 2 {
		return false
	}
	item.Arch = parts[len(parts)-1]
	item.Platform = ""
	// fpk 是飞牛 fnOS 专属包格式，文件名即使带 linux 段也按 fnOS 展示。
	if item.Ext == ".fpk" {
		item.Platform = "fnOS"
	}
	if item.Platform == "" && len(parts) >= 3 {
		item.Platform = platformName(parts[len(parts)-2])
	}
	if item.Platform == "" {
		switch item.Ext {
		case ".deb", ".rpm", ".apk", ".ipk", ".pkg.tar.zst", ".AppImage":
			item.Platform = "Linux"
		case ".fpk":
			item.Platform = "fnOS"
		case ".exe", ".exe.zip", ".zip":
			item.Platform = "Windows"
		default:
			item.Platform = parts[len(parts)-2]
		}
	}
	switch item.Arch {
	case "amd64", "x86_64":
		item.Arch = "x86_64"
	case "arm64", "aarch64":
		item.Arch = "ARM64"
	}
	return true
}

func platformName(value string) string {
	switch value {
	case "linux":
		return "Linux"
	case "windows":
		return "Windows"
	case "darwin":
		return "macOS"
	}
	return ""
}

func platformOrder(platform string) int {
	switch platform {
	case "Linux":
		return 1
	case "Windows":
		return 2
	case "macOS":
		return 3
	case "fnOS":
		return 4
	}
	return 9
}

func archOrder(arch string) int {
	switch arch {
	case "x86_64":
		return 1
	case "ARM64":
		return 2
	}
	return 9
}

func formatSize(size int64) string {
	switch {
	case size >= 1024*1024:
		return fmt.Sprintf("%dM", size/(1024*1024))
	case size >= 1024:
		return fmt.Sprintf("%dK", size/1024)
	default:
		return fmt.Sprintf("%dB", size)
	}
}

func describeArtifact(item Artifact) string {
	key := item.Platform + ":" + item.Kind + ":" + item.Ext
	defaults := map[string]string{
		"macOS::.zip":            "DESC_MACOS_ZIP",
		"macOS::.tar.gz":         "DESC_MACOS_TARGZ",
		"Linux::.AppImage":       "DESC_LINUX_APPIMAGE",
		"Linux::.deb":            "DESC_LINUX_DEB",
		"Linux::.rpm":            "DESC_LINUX_RPM",
		"Linux::.apk":            "DESC_LINUX_APK",
		"Linux::.ipk":            "DESC_LINUX_IPK",
		"Linux::.pkg.tar.zst":    "DESC_LINUX_PKG_TAR_ZST",
		"Linux::.tar.gz":         "DESC_LINUX_TARGZ",
		"Windows:installer:.exe": "DESC_WINDOWS_INSTALLER",
		"Windows::.exe":          "DESC_WINDOWS_EXE",
		"Windows::.exe.zip":      "DESC_WINDOWS_EXE_ZIP",
		"Windows::.zip":          "DESC_WINDOWS_ZIP",
		"fnOS::.fpk":             "DESC_FNOS_FPK",
	}
	fallbacks := map[string]string{
		"DESC_MACOS_ZIP":         "macOS 应用包（zip，解压得到 {APP}.app）",
		"DESC_MACOS_TARGZ":       "macOS 通用包（tar.gz，解压即用）",
		"DESC_LINUX_APPIMAGE":    "AppImage 便携版（chmod +x 后直接运行）",
		"DESC_LINUX_DEB":         "Debian/Ubuntu 安装包（dpkg -i）",
		"DESC_LINUX_RPM":         "Fedora/RHEL 安装包（rpm -i）",
		"DESC_LINUX_APK":         "Alpine Linux 安装包（apk add）",
		"DESC_LINUX_IPK":         "OpenWrt 安装包（opkg install）",
		"DESC_LINUX_PKG_TAR_ZST": "Arch Linux 安装包（pacman -U）",
		"DESC_LINUX_TARGZ":       "Linux 通用包（tar.gz，解压即用）",
		"DESC_WINDOWS_INSTALLER": "Windows 安装程序（exe，双击安装）",
		"DESC_WINDOWS_EXE":       "Windows 可执行程序（exe，下载后直接运行）",
		"DESC_WINDOWS_EXE_ZIP":   "Windows 可执行程序包（zip，解压运行 .exe）",
		"DESC_WINDOWS_ZIP":       "Windows 免安装包（zip，解压运行）",
		"DESC_FNOS_FPK":          "飞牛 fnOS 应用包（应用中心 → 手动安装）",
		"DESC_FALLBACK":          "{APP} 安装包（{EXT}）",
	}
	envKey, ok := defaults[key]
	if !ok {
		envKey = "DESC_FALLBACK"
	}
	template := fallbacks[envKey]
	if value, ok := os.LookupEnv(envKey); ok {
		template = value
	}
	return strings.NewReplacer("{APP}", item.App, "{EXT}", item.Ext).Replace(template)
}
