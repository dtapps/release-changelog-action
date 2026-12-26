package changelog

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// Commit 表示一条 Git 提交记录。
type Commit struct {
	SHA     string
	Short   string
	Subject string
	Author  string
	Body    string
}

// changelogEntry 对齐 cnbcool/changelog（angular preset）的渲染结果，链接结构为 GitHub 地址。
type changelogEntry struct {
	Group   string
	Scope   string
	Subject string
	Line    string
}

// breakingNote 记录提交 footer 中的 BREAKING CHANGE 说明。
type breakingNote struct {
	Scope string
	Text  string
}

// angular preset 的标题行模式：^(\w*)(?:\((.*)\))?: (.*)$
// 无法匹配时（包括 feat!: 这类带感叹号的写法）视为无类型提交。
var headerPattern = regexp.MustCompile(`^(\w*)(?:\((.*)\))?: (.*)$`)

// angular preset 的 revert 识别模式，作用于完整提交信息。
var revertPattern = regexp.MustCompile(`(?i)^(?:Revert|revert:)\s"?([\s\S]+?)"?\s*This reverts commit \w+\.`)

// BREAKING CHANGE 说明的起始行（angular preset 只识别 `BREAKING CHANGE`，不识别 `BREAKING-CHANGE`）。
var notesPattern = regexp.MustCompile(`^[\s|*]*(BREAKING CHANGE)[:\s]+(.*)`)

// issue/PR 引用：#数字，允许前面带 owner/repo 之类的路径前缀。
var referencePattern = regexp.MustCompile(`([\w\-./]*)#(\d+)`)

// 主题中的 @ 用户名链接化（仅小写用户名，与 cnbcool/changelog 行为一致）。
var mentionPattern = regexp.MustCompile(`\B@([a-z0-9](?:-?[a-z0-9/]){0,38})`)

// BuildChangelog 生成从上一个基准 Tag 到当前版本的更新内容。
func BuildChangelog(repo Repository, version Version, options Options) (Result, error) {
	body, base, count, err := buildChangelog(repo, version, options.RepoURL, options.CommitURL, options.ChangelogLimit, options.FirstRelease)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Version:     version,
		Changelog:   body,
		PreviousTag: base,
		CommitCount: count,
		RepoURL:     options.RepoURL,
		CommitURL:   options.CommitURL,
	}, nil
}

func parseCommits(output string) []Commit {
	fields := strings.Split(output, "\x00")
	var commits []Commit
	for i := 0; i+4 < len(fields); i += 5 {
		record := Commit{
			SHA:     strings.TrimSpace(fields[i]),
			Short:   strings.TrimSpace(fields[i+1]),
			Subject: fields[i+2],
			Author:  strings.TrimSpace(fields[i+3]),
			Body:    strings.TrimSpace(fields[i+4]),
		}
		if record.SHA != "" {
			commits = append(commits, record)
		}
	}
	return commits
}

func buildChangelog(repo Repository, version Version, repoURL, commitURL string, limit int, firstRelease string) (string, string, int, error) {
	tags, err := repo.ListTags()
	if err != nil {
		return "", "", 0, fmt.Errorf("读取 Git Tag 失败: %w", err)
	}
	base, err := PreviousTag(version, tags)
	if err != nil {
		return "", "", 0, err
	}
	if base == "" {
		return firstReleaseBody(firstRelease), "", 0, nil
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
	body, err := renderChangelog(commits, base, version.Tag, repoURL, commitURL, limit)
	return body, base, len(commits), err
}

// firstReleaseBody 返回首次发布（无更早基准 Tag）时的正文；
// first_release 配置非空时使用自定义文案，否则使用内置默认值。
func firstReleaseBody(firstRelease string) string {
	if firstRelease != "" {
		return firstRelease
	}
	return "首次发布"
}

func renderChangelog(commits []Commit, base, currentTag, repoURL, commitURL string, limit int) (string, error) {
	entries := make([]changelogEntry, 0, len(commits))
	notes := make([]breakingNote, 0)
	for _, item := range commits {
		entries = append(entries, makeChangelogEntry(item, repoURL, commitURL))
		notes = append(notes, collectBreakingNotes(item)...)
	}
	// cnbcool/changelog 使用 localeCompare 排序（对 ASCII 大小写不敏感），
	// 这里用小写比较模拟；中文条目按 Unicode 码点排序。
	sort.SliceStable(entries, func(i, j int) bool {
		if gi, gj := strings.ToLower(entries[i].Group), strings.ToLower(entries[j].Group); gi != gj {
			return gi < gj
		}
		if si, sj := strings.ToLower(entries[i].Scope), strings.ToLower(entries[j].Scope); si != sj {
			return si < sj
		}
		return entries[i].Subject < entries[j].Subject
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
				body.WriteString("\n\n")
			}
			fmt.Fprintf(&body, "### %s\n\n", entry.Group)
			lastGroup = entry.Group
		}
		body.WriteString(entry.Line)
		body.WriteString("\n")
	}
	// BREAKING CHANGES 与 cnbcool/changelog 一致，放在所有分组之后。
	if len(notes) > 0 {
		if lastGroup != "" {
			body.WriteString("\n\n")
		}
		body.WriteString("### BREAKING CHANGES\n\n")
		for _, note := range notes {
			text := note.Text
			if note.Scope != "" {
				text = fmt.Sprintf("**%s:** %s", note.Scope, text)
			}
			body.WriteString("* ")
			body.WriteString(text)
			body.WriteString("\n")
		}
	}
	if omitted > 0 {
		target := currentTag
		if target == "" {
			target = "HEAD"
		}
		fmt.Fprintf(&body, "\n> 另有 %d 条提交未列出", omitted)
		if repoURL != "" {
			// GitHub 的比较页面路径为 /compare/<base>...<target>，三点表示与 merge-base 比较，
			// 固定对比「基准 Tag..当前版本 Tag」，避免 HEAD 前进后与本次发布范围不一致。
			fmt.Fprintf(&body, "，完整记录见 [提交历史](%s/compare/%s...%s)", repoURL, base, target)
		}
		body.WriteString("。\n")
	}
	return body.String(), nil
}

func makeChangelogEntry(item Commit, repoURL, commitURL string) changelogEntry {
	typeName, scope, description := parseCommitSubject(item.Subject)
	group := groupName(typeName)
	if revertPattern.MatchString(item.Subject + "\n" + item.Body) {
		group = "Reverts"
	}
	hash := "`" + item.Short + "`"
	if commitURL != "" {
		hash = "[`" + item.Short + "`](" + commitURL + "/" + item.SHA + ")"
	}
	// 与 cnbcool/changelog 模板一致：链接外面再包一层方括号。
	hash = "[" + hash + "]"
	scopePart := "**-**"
	if scope != "" {
		scopePart = "**- " + scope + ":**"
	}
	if host := repoHost(repoURL); host != "" {
		description = linkifyMentions(description, host)
	}
	return changelogEntry{
		Group:   group,
		Scope:   scope,
		Subject: description,
		Line: fmt.Sprintf("- %s %s %s (%s)%s",
			hash, scopePart, description, item.Author, renderReferences(item, repoURL)),
	}
}

// parseCommitSubject 按 angular preset 的标题行模式解析类型、scope 和描述。
func parseCommitSubject(subject string) (typeName, scope, description string) {
	match := headerPattern.FindStringSubmatch(subject)
	if match == nil {
		return "", "", subject
	}
	return match[1], match[2], match[3]
}

// groupName 与 cnbcool/changelog 的 transform 一致；
// 未映射的类型直接作为分组名（例如 chore 保持小写）。
func groupName(typeName string) string {
	switch typeName {
	case "feat", "feature":
		return "Features"
	case "fix", "fixed":
		return "Bug Fixes"
	case "perf":
		return "Performance Improvements"
	case "revert":
		return "Reverts"
	case "docs":
		return "Documentation"
	case "style":
		return "Styles"
	case "refactor":
		return "Code Refactoring"
	case "test":
		return "Tests"
	case "build":
		return "Build System"
	case "ci":
		return "Continuous Integration"
	case "":
		return "Others"
	default:
		return typeName
	}
}

// collectBreakingNotes 扫描提交正文里的 BREAKING CHANGE 说明。
// 起始行之后、直到出现新的说明行或 #数字 引用前的行，都追加到同一条说明里。
func collectBreakingNotes(item Commit) []breakingNote {
	var notes []breakingNote
	_, scope, _ := parseCommitSubject(item.Subject)
	for line := range strings.SplitSeq(item.Body, "\n") {
		if match := notesPattern.FindStringSubmatch(line); match != nil {
			notes = append(notes, breakingNote{Scope: scope, Text: match[2]})
			continue
		}
		if len(notes) > 0 && referencePattern.FindStringIndex(line) == nil {
			notes[len(notes)-1].Text += "\n" + line
		}
	}
	return notes
}

// commitReference 记录一条 #数字 引用及其类型。
type commitReference struct {
	Issue  string
	Prefix string
	IsPR   bool
}

// collectReferences 提取提交里的 #数字 引用。
// PR-URL: 开头的行指向 pull，其余指向 issues；PR 引用排在 issue 引用前面。
func collectReferences(item Commit) []commitReference {
	var prs, issues []commitReference
	for line := range strings.SplitSeq(item.Subject+"\n"+item.Body, "\n") {
		isPR := strings.HasPrefix(strings.TrimSpace(line), "PR-URL:")
		for _, match := range referencePattern.FindAllStringSubmatch(line, -1) {
			reference := commitReference{Issue: match[2], Prefix: match[1], IsPR: isPR}
			if isPR {
				prs = append(prs, reference)
			} else {
				issues = append(issues, reference)
			}
		}
	}
	return append(prs, issues...)
}

// renderReferences 渲染提交行尾的引用链接，链接结构为 GitHub 地址。
func renderReferences(item Commit, repoURL string) string {
	references := collectReferences(item)
	if len(references) == 0 {
		return ""
	}
	links := make([]string, 0, len(references))
	for _, reference := range references {
		if repoURL == "" {
			links = append(links, referenceText(reference))
			continue
		}
		target := "issues"
		if reference.IsPR {
			target = "pull"
		}
		links = append(links, fmt.Sprintf("[%s](%s/%s/%s)",
			referenceText(reference), repoURL, target, reference.Issue))
	}
	return " " + strings.Join(links, " ")
}

// referenceText 渲染引用文本；带 owner/repo 前缀时一并显示。
func referenceText(reference commitReference) string {
	if reference.Prefix != "" {
		return reference.Prefix + "#" + reference.Issue
	}
	return "#" + reference.Issue
}

// repoHost 从仓库地址中提取 scheme://host 部分，用于 @ 用户名链接。
func repoHost(repoURL string) string {
	if repoURL == "" {
		return ""
	}
	parts := strings.SplitN(repoURL, "/", 4)
	if len(parts) < 3 || (parts[0] != "http:" && parts[0] != "https:") {
		return ""
	}
	return strings.Join(parts[:3], "/")
}

// linkifyMentions 把主题中的小写 @ 用户名替换为 GitHub 用户页链接。
func linkifyMentions(subject, host string) string {
	return mentionPattern.ReplaceAllStringFunc(subject, func(match string) string {
		username := match[1:]
		if strings.Contains(username, "/") {
			return match
		}
		return "[@" + username + "](" + host + "/" + username + ")"
	})
}
