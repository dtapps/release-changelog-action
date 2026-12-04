package main

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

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

func parseVersion(input string) (Version, error) {
	trimmed := strings.TrimSpace(input)
	match := versionPattern.FindStringSubmatch(trimmed)
	if match == nil {
		if timestamp := timestampVersionPattern.FindStringSubmatch(trimmed); timestamp != nil {
			return timestampVersion("v"+timestamp[1], timestamp[1]), nil
		}
		return Version{}, fmt.Errorf("INPUT_VERSION 必须是 vX.Y.Z / vX.Y.Z-rc.N / -beta.N / -alpha.N / -nightly.YYYYMMDD / vYYYYMMDDHHmmss，当前值: %q", input)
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

func parseTag(tag string) (Version, bool) {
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

func compareVersions(a, b Version) int {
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
		if tag == "" || compareVersions(candidate, latest) > 0 {
			tag, latest = candidate.Tag, candidate
		}
	}
	return tag
}

func previousTag(current Version, tags []string) (string, error) {
	var earlier []Version
	others := 0
	for _, tag := range tags {
		candidate, ok := parseTag(tag)
		if !ok || candidate.Tag == current.Tag {
			continue
		}
		others++
		if compareVersions(candidate, current) >= 0 {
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
