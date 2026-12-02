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
	channelOrder := map[string]int{"alpha": 1, "beta": 2, "rc": 3, "nightly": 4}
	if a.Channel != b.Channel {
		if channelOrder[a.Channel] < channelOrder[b.Channel] {
			return -1
		}
		return 1
	}
	return a.PreNumber.Cmp(b.PreNumber)
}

func previousTag(current Version, tags []string) (string, error) {
	var sameChannel, stable []Version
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
		if candidate.Channel == current.Channel {
			sameChannel = append(sameChannel, candidate)
		}
		if !candidate.Prerelease {
			stable = append(stable, candidate)
		}
	}
	candidates := sameChannel
	if len(candidates) == 0 && current.Prerelease {
		candidates = stable
	}
	if len(candidates) > 0 {
		latest := candidates[0]
		for _, candidate := range candidates[1:] {
			if compareVersions(candidate, latest) > 0 {
				latest = candidate
			}
		}
		return latest.Tag, nil
	}
	if others > 0 {
		return "", fmt.Errorf("仓库里有 %d 个其它版本 Tag，但找不到 %s 渠道的更早基准；请检查 Tag 是否完整", others, current.Channel)
	}
	return "", nil
}
