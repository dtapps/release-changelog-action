package main

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestLocalLocationUsesTimezoneOrFallsBackToUTC(t *testing.T) {
	t.Setenv("TZ", "Asia/Shanghai")
	if got := localLocation().String(); got != "Asia/Shanghai" {
		t.Fatalf("localLocation() = %q", got)
	}

	t.Setenv("TZ", "UTC")
	if got := localLocation(); got != time.UTC {
		t.Fatalf("localLocation() = %q, want UTC", got)
	}

	t.Setenv("TZ", "Invalid/Timezone")
	if got := localLocation(); got != time.UTC {
		t.Fatalf("localLocation() = %q, want UTC", got)
	}
}

func TestFormatBuildTimeIncludesTimezone(t *testing.T) {
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	value := time.Date(2026, time.November, 28, 5, 11, 46, 0, time.UTC)

	if got, want := formatBuildTime(value, location), "2026-11-28 13:11:46 +08:00 (Asia/Shanghai)"; got != want {
		t.Fatalf("formatBuildTime() = %q, want %q", got, want)
	}
	if got, want := formatBuildTime(value, time.UTC), "2026-11-28 05:11:46 +00:00 (UTC)"; got != want {
		t.Fatalf("formatBuildTime() = %q, want %q", got, want)
	}
}

func TestDisplayTimeUsesLocalTimezone(t *testing.T) {
	location, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	if got := displayTime("2024-01-01T20:00:00Z", location); got != "2024-01-02" {
		t.Fatalf("displayTime() = %q, want 2024-01-02", got)
	}
	if got := displayTime("2024-01-01", location); got != "2024-01-01" {
		t.Fatalf("displayTime() = %q, want 2024-01-01", got)
	}
	if got := displayTime("2026-11-28 13:11:46 +08:00 (Asia/Shanghai)", time.UTC); got != "2026-11-28" {
		t.Fatalf("displayTime() = %q, want 2026-11-28", got)
	}
}

func TestPrintTimeInfo(t *testing.T) {
	t.Setenv("TZ", "Asia/Shanghai")
	var output bytes.Buffer
	printTimeInfo(&output)

	const prefix = "当前时间: "
	const suffix = "，时区: Asia/Shanghai (+08:00)"
	line := strings.TrimSuffix(output.String(), "\n")
	if !strings.HasPrefix(line, prefix) || !strings.HasSuffix(line, suffix) {
		t.Fatalf("output = %q, want prefix %q and suffix %q", line, prefix, suffix)
	}
	value := strings.TrimSuffix(strings.TrimPrefix(line, prefix), suffix)
	if _, err := time.ParseInLocation(time.DateTime, value, localLocation()); err != nil {
		t.Fatalf("parse current time %q: %v", value, err)
	}
}
