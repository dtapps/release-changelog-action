package changelog

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestLocalLocationUsesTimezoneOrFallsBackToUTC(t *testing.T) {
	t.Setenv("TZ", "Asia/Shanghai")
	if got := LocalLocation().String(); got != "Asia/Shanghai" {
		t.Fatalf("LocalLocation() = %q", got)
	}

	t.Setenv("TZ", "UTC")
	if got := LocalLocation(); got != time.UTC {
		t.Fatalf("LocalLocation() = %q, want UTC", got)
	}

	t.Setenv("TZ", "Invalid/Timezone")
	if got := LocalLocation(); got != time.UTC {
		t.Fatalf("LocalLocation() = %q, want UTC", got)
	}
}

func TestFormatBuildTimeIncludesTimezone(t *testing.T) {
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	value := time.Date(2026, time.November, 28, 5, 11, 46, 0, time.UTC)

	if got, want := FormatBuildTime(value, location), "2026-11-28 13:11:46 +08:00 (Asia/Shanghai)"; got != want {
		t.Fatalf("FormatBuildTime() = %q, want %q", got, want)
	}
	if got, want := FormatBuildTime(value, time.UTC), "2026-11-28 05:11:46 +00:00 (UTC)"; got != want {
		t.Fatalf("FormatBuildTime() = %q, want %q", got, want)
	}
}

func TestDisplayTimeUsesLocalTimezone(t *testing.T) {
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	if got := DisplayTime("2024-01-01T20:00:00Z", location); got != "2024-01-02" {
		t.Fatalf("DisplayTime() = %q, want 2024-01-02", got)
	}
	if got := DisplayTime("2024-01-01", location); got != "2024-01-01" {
		t.Fatalf("DisplayTime() = %q, want 2024-01-01", got)
	}
	if got := DisplayTime("2026-11-28 13:11:46 +08:00 (Asia/Shanghai)", time.UTC); got != "2026-11-28" {
		t.Fatalf("DisplayTime() = %q, want 2026-11-28", got)
	}
}

func TestPrintTimeInfo(t *testing.T) {
	t.Setenv("TZ", "Asia/Shanghai")
	var output bytes.Buffer
	PrintTimeInfo(&output)

	const prefix = "当前时间: "
	const suffix = "，时区: Asia/Shanghai (+08:00)"
	line := strings.TrimSuffix(output.String(), "\n")
	if !strings.HasPrefix(line, prefix) || !strings.HasSuffix(line, suffix) {
		t.Fatalf("output = %q, want prefix %q and suffix %q", line, prefix, suffix)
	}
	value := strings.TrimSuffix(strings.TrimPrefix(line, prefix), suffix)
	if _, err := time.ParseInLocation(time.DateTime, value, LocalLocation()); err != nil {
		t.Fatalf("parse current time %q: %v", value, err)
	}
}
