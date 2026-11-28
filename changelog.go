package main

import (
	"fmt"
	"sort"
	"strings"
)

type commit struct {
	SHA     string
	Short   string
	Subject string
	Author  string
}

type changelogEntry struct {
	Group     string
	SortGroup string
	Label     string
	Line      string
}

func parseCommits(output string) []commit {
	fields := strings.Split(output, "\x00")
	var commits []commit
	for i := 0; i+3 < len(fields); i += 4 {
		record := commit{
			SHA:     strings.TrimSpace(fields[i]),
			Short:   strings.TrimSpace(fields[i+1]),
			Subject: fields[i+2],
			Author:  strings.TrimSpace(fields[i+3]),
		}
		if record.SHA != "" {
			commits = append(commits, record)
		}
	}
	return commits
}

func buildChangelog(repo repository, version Version, repoURL, commitURL string, limit int) (string, string, int, error) {
	tags, err := repo.ListTags()
	if err != nil {
		return "", "", 0, fmt.Errorf("读取 Git Tag 失败: %w", err)
	}
	base, err := previousTag(version, tags)
	if err != nil {
		return "", "", 0, err
	}
	if base == "" {
		return "首次发布", "", 0, nil
	}
	commits, err := repo.Log(base, true)
	if err != nil {
		return "", "", 0, err
	}
	if len(commits) == 0 {
		commits, err = repo.Log(base, false)
		if err != nil {
			return "", "", 0, err
		}
	}
	if len(commits) == 0 {
		return fmt.Sprintf("与上一个版本（%s）相比没有新提交。", base), base, 0, nil
	}
	body, err := renderChangelog(commits, base, repoURL, commitURL, limit)
	return body, base, len(commits), err
}

func renderChangelog(commits []commit, base, repoURL, commitURL string, limit int) (string, error) {
	entries := make([]changelogEntry, 0, len(commits))
	for _, item := range commits {
		entry := makeChangelogEntry(item, commitURL)
		entries = append(entries, entry)
	}
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].SortGroup != entries[j].SortGroup {
			return entries[i].SortGroup < entries[j].SortGroup
		}
		return entries[i].Label < entries[j].Label
	})

	var body strings.Builder
	counts := make(map[string]int)
	omitted := 0
	lastGroup := ""
	for _, entry := range entries {
		counts[entry.Group]++
		if counts[entry.Group] > limit {
			omitted++
			continue
		}
		if entry.Group != lastGroup {
			if lastGroup != "" {
				body.WriteString("\n")
			}
			fmt.Fprintf(&body, "### %s\n\n", entry.Group)
			lastGroup = entry.Group
		}
		body.WriteString(entry.Line)
		body.WriteString("\n")
	}
	if omitted > 0 {
		fmt.Fprintf(&body, "\n> 另有 %d 条提交未列出", omitted)
		if repoURL != "" {
			fmt.Fprintf(&body, "，完整记录见 [提交历史](%s/commits/%s..HEAD)", repoURL, base)
		}
		body.WriteString("。\n")
	}
	return body.String(), nil
}

func makeChangelogEntry(item commit, commitURL string) changelogEntry {
	typeName, scope, description := parseCommitSubject(item.Subject)
	group := groupName(typeName)
	label := typeName + ": " + description
	if scope != "" {
		label = scope + ": " + description
	}
	hash := item.Short
	if commitURL != "" {
		hash = "[[" + item.Short + "](" + commitURL + "/" + item.SHA + ")]"
	}
	return changelogEntry{
		Group:     group,
		SortGroup: strings.ToLower(group),
		Label:     label,
		Line:      fmt.Sprintf("%s - %s (%s)", hash, label, item.Author),
	}
}

func parseCommitSubject(subject string) (typeName, scope, description string) {
	typeName = "other"
	description = subject
	prefix, rest, found := strings.Cut(subject, ":")
	if !found {
		return typeName, scope, description
	}
	candidate := strings.TrimSuffix(prefix, "!")
	if open := strings.IndexByte(candidate, '('); open >= 0 && strings.HasSuffix(candidate, ")") {
		scope = candidate[open+1 : len(candidate)-1]
		candidate = candidate[:open]
	}
	if candidate == "" || candidate == "http" || candidate == "https" || strings.IndexFunc(candidate, func(r rune) bool {
		return (r < 'a' || r > 'z') &&
			(r < 'A' || r > 'Z') &&
			(r < '0' || r > '9') &&
			r != '_' && r != '-'
	}) >= 0 {
		return typeName, "", subject
	}
	return candidate, scope, strings.TrimPrefix(rest, " ")
}

func groupName(typeName string) string {
	groups := map[string]string{
		"build":    "Build System",
		"chore":    "chore",
		"ci":       "CI",
		"docs":     "Documentation",
		"feat":     "Features",
		"fix":      "Bug Fixes",
		"other":    "Other",
		"perf":     "Performance",
		"refactor": "Refactor",
		"revert":   "Revert",
		"style":    "Style",
		"test":     "Tests",
	}
	if group, ok := groups[typeName]; ok {
		return group
	}
	return typeName
}
