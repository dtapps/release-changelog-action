package changelog

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

// Version 表示解析后的版本号。
type Version struct {
	Tag        string
	Core       [3]*big.Int
	Channel    string
	Prerelease bool
	PreNumber  *big.Int
}

var (
	versionPattern          = regexp.MustCompile(`^[vV]?([0-9]+)\.([0-9]+)\.([0-9]+)(?:-(rc|beta|alpha|nightly)(?:\.([0-9]+))?)?$`)
	tagPattern              = regexp.MustCompile(`^v([0-9]+)\.([0-9]+)\.([0-9]+)(?:-(rc|beta|alpha|nightly)(?:\.([0-9]+))?)?$`)
	timestampVersionPattern = regexp.MustCompile(`^[vV]?([0-9]{14})$`)
	timestampTagPattern     = regexp.MustCompile(`^v([0-9]{14})$`)
	commitPattern           = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// ValidCommit 判断字符串是否为 40 位小写十六进制提交 SHA。
func ValidCommit(value string) bool {
	return commitPattern.MatchString(value)
}

// channelRanks 定义预发布渠道的成熟度顺序，数值越大越接近正式版。
var channelRanks = map[string]int{"alpha": 1, "beta": 2, "rc": 3, "nightly": 4}

// channelLadder 按成熟度从低到高排列预发布渠道，用于跨渠道回退。
var channelLadder = []string{"alpha", "beta", "rc", "nightly"}

// timestampVersion 将 vYYYYMMDDHHmmss 按正式版处理，并按 14 位时间戳数值参与排序。
func timestampVersion(tag, digits string) Version {
	value, _ := new(big.Int).SetString(digits, 10)
	return Version{
		Tag:       tag,
		Core:      [3]*big.Int{value, new(big.Int), new(big.Int)},
		Channel:   "stable",
		PreNumber: new(big.Int),
	}
}

// ParseVersion 解析版本号，支持 vX.Y.Z、vX.Y.Z-rc.N / -beta.N / -alpha.N / -nightly.N 以及 vYYYYMMDDHHmmss。
func ParseVersion(input string) (Version, error) {
	trimmed := strings.TrimSpace(input)
	match := versionPattern.FindStringSubmatch(trimmed)
	if match == nil {
		if timestamp := timestampVersionPattern.FindStringSubmatch(trimmed); timestamp != nil {
			return timestampVersion("v"+timestamp[1], timestamp[1]), nil
		}
		return Version{}, fmt.Errorf("版本号必须是 vX.Y.Z / vX.Y.Z-rc.N / -beta.N / -alpha.N / -nightly.YYYYMMDD / vYYYYMMDDHHmmss，当前值: %q", input)
	}
	version := Version{Tag: "v" + strings.TrimPrefix(strings.TrimPrefix(trimmed, "v"), "V"), Channel: "stable", PreNumber: new(big.Int)}
	for i := range version.Core {
		version.Core[i], _ = new(big.Int).SetString(match[i+1], 10)
	}
	if match[4] != "" {
		version.Channel = match[4]
		version.Prerelease = true
		if match[5] != "" {
			version.PreNumber, _ = new(big.Int).SetString(match[5], 10)
		}
	}
	return version, nil
}

// ParseTag 解析 Git Tag；无法识别时第二个返回值为 false。
func ParseTag(tag string) (Version, bool) {
	match := tagPattern.FindStringSubmatch(tag)
	if match == nil {
		if timestamp := timestampTagPattern.FindStringSubmatch(tag); timestamp != nil {
			return timestampVersion(tag, timestamp[1]), true
		}
		return Version{}, false
	}
	version := Version{Tag: tag, Channel: "stable", PreNumber: new(big.Int)}
	for i := range version.Core {
		version.Core[i], _ = new(big.Int).SetString(match[i+1], 10)
	}
	if match[4] != "" {
		version.Channel = match[4]
		version.Prerelease = true
		if match[5] != "" {
			version.PreNumber, _ = new(big.Int).SetString(match[5], 10)
		}
	}
	return version, true
}

// CompareVersions 比较两个版本，a 小于 b 返回负数，相等返回 0，大于返回正数。
func CompareVersions(a, b Version) int {
	for i := range a.Core {
		if cmp := a.Core[i].Cmp(b.Core[i]); cmp != 0 {
			return cmp
		}
	}
	if a.Prerelease != b.Prerelease {
		if a.Prerelease {
			return -1
		}
		return 1
	}
	if !a.Prerelease {
		return 0
	}
	if a.Channel != b.Channel {
		if channelRanks[a.Channel] < channelRanks[b.Channel] {
			return -1
		}
		return 1
	}
	return a.PreNumber.Cmp(b.PreNumber)
}

// fallbackChannels 返回当前渠道找不到同渠道基准时依次尝试的更低渠道和 nightly，最后回退正式版。
func fallbackChannels(channel string) []string {
	if channel == "stable" {
		return []string{"nightly"}
	}
	rank := channelRanks[channel]
	channels := make([]string, 0, rank+2)
	for i := rank - 2; i >= 0; i-- {
		channels = append(channels, channelLadder[i])
	}
	if channel != "nightly" {
		channels = append(channels, "nightly")
	}
	return append(channels, "stable")
}

// latestTagOfChannel 返回候选里指定渠道版本最大的 Tag；没有时返回空字符串。
func latestTagOfChannel(candidates []Version, channel string) string {
	tag := ""
	var latest Version
	for _, candidate := range candidates {
		if candidate.Channel != channel {
			continue
		}
		if tag == "" || CompareVersions(candidate, latest) > 0 {
			tag, latest = candidate.Tag, candidate
		}
	}
	return tag
}

// PreviousTag 返回早于当前版本的上一个基准 Tag；没有更早版本时返回空字符串。
func PreviousTag(current Version, tags []string) (string, error) {
	var earlier []Version
	others := 0
	for _, tag := range tags {
		candidate, ok := ParseTag(tag)
		if !ok || candidate.Tag == current.Tag {
			continue
		}
		others++
		if CompareVersions(candidate, current) >= 0 {
			continue
		}
		earlier = append(earlier, candidate)
	}
	if latest := latestTagOfChannel(earlier, current.Channel); latest != "" {
		return latest, nil
	}
	for _, channel := range fallbackChannels(current.Channel) {
		if latest := latestTagOfChannel(earlier, channel); latest != "" {
			return latest, nil
		}
	}
	if others > 0 {
		return "", fmt.Errorf("仓库里有 %d 个其它版本 Tag，但没有任何早于 %s 的可用基准；请检查 Tag 是否完整", others, current.Tag)
	}
	return "", nil
}
