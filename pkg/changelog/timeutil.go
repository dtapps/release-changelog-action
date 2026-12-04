package changelog

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// LocalLocation 优先使用 TZ，其次使用系统本地时区，均不可用时回退 UTC。
func LocalLocation() *time.Location {
	if name := strings.TrimSpace(os.Getenv("TZ")); name != "" {
		if location, err := time.LoadLocation(strings.TrimPrefix(name, ":")); err == nil {
			return location
		}
		return time.UTC
	}
	if time.Local != nil {
		return time.Local
	}
	return time.UTC
}

// PrintTimeInfo 打印当前时间和时区。
func PrintTimeInfo(w io.Writer) {
	location := LocalLocation()
	now := time.Now().In(location)
	_, _ = fmt.Fprintf(w, "当前时间: %s，时区: %s (%s)\n", now.Format(time.DateTime), location, now.Format("Z07:00"))
}

// ParseCreatedAt 按指定时区解析时间，无法解析时返回 false。
func ParseCreatedAt(value string, location *time.Location) (time.Time, bool) {
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if parsed, err := time.Parse(layout, value); err == nil {
			return parsed, true
		}
	}
	for _, layout := range []string{time.DateTime, time.DateOnly} {
		if parsed, err := time.ParseInLocation(layout, value, location); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

// buildTimeLayout 是 Release 正文内构建时间的固定格式，始终包含数值时区偏移。
const buildTimeLayout = "2006-01-02 15:04:05 -07:00"

// FormatBuildTime 将时间转换为指定时区，并输出数值偏移和时区名。
func FormatBuildTime(value time.Time, location *time.Location) string {
	return fmt.Sprintf("%s (%s)", value.In(location).Format(buildTimeLayout), location)
}

// DisplayTime 将时间转换为指定时区并格式化为日期。
func DisplayTime(value string, location *time.Location) string {
	if parsed, ok := ParseCreatedAt(value, location); ok {
		return parsed.In(location).Format(time.DateOnly)
	}
	if len(value) > 10 {
		return value[:10]
	}
	return value
}
