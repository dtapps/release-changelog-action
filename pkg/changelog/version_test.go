package changelog

import "testing"

func TestParseVersion(t *testing.T) {
	for _, tc := range []struct {
		input   string
		tag     string
		channel string
		pre     bool
	}{
		{"1.2.3", "v1.2.3", "stable", false},
		{"V1.2.3", "v1.2.3", "stable", false},
		{"v1.2.3-rc.10", "v1.2.3-rc.10", "rc", true},
		{"v1.2.3-nightly.20261128", "v1.2.3-nightly.20261128", "nightly", true},
		{"20261202164234", "v20261202164234", "stable", false},
		{"V20261202164234", "v20261202164234", "stable", false},
	} {
		t.Run(tc.input, func(t *testing.T) {
			got, err := ParseVersion(tc.input)
			if err != nil {
				t.Fatal(err)
			}
			if got.Tag != tc.tag || got.Channel != tc.channel || got.Prerelease != tc.pre {
				t.Fatalf("ParseVersion() = %+v", got)
			}
		})
	}
	for _, input := range []string{"", "nightly", "v1.2", "v1.2.3-rc1", "v1.2.3;rm", "v2026120216423", "v202612021642345"} {
		if _, err := ParseVersion(input); err == nil {
			t.Errorf("ParseVersion(%q) should fail", input)
		}
	}
}

func TestPreviousTag(t *testing.T) {
	current, _ := ParseVersion("v1.2.3")
	for _, tc := range []struct {
		name string
		tags []string
		want string
	}{
		{"first release", nil, ""},
		{"ignores invalid tags", []string{"docker-v9.0.0", "v1.2.3.4", "1.2.2"}, ""},
		{"excludes newer despite numeric order", []string{"v1.2.2", "v1.10.0", "v1.9.9"}, "v1.2.2"},
		{"excludes newer", []string{"v1.2.2", "v2.0.0"}, "v1.2.2"},
		{"excludes prerelease", []string{"v1.2.2", "v1.2.3-rc.9"}, "v1.2.2"},
		{"current only", []string{"v1.2.3"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := PreviousTag(current, tc.tags)
			if err != nil || got != tc.want {
				t.Fatalf("PreviousTag() = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestPreviousTagUsesNumericStableOrder(t *testing.T) {
	current, _ := ParseVersion("v2.0.0")
	got, err := PreviousTag(current, []string{"v1.2.2", "v1.10.0", "v1.9.9"})
	if err != nil || got != "v1.10.0" {
		t.Fatalf("PreviousTag() = %q, %v", got, err)
	}
}

func TestPreviousTagChannels(t *testing.T) {
	for _, tc := range []struct {
		version string
		tags    []string
		want    string
	}{
		{"v1.2.3-rc.10", []string{"v1.2.3-rc.2", "v1.2.3-rc.9", "v1.2.3-beta.20", "v1.2.2"}, "v1.2.3-rc.9"},
		{"v1.2.3-rc.1", []string{"v1.2.3-rc.2", "v1.2.2"}, "v1.2.2"},
		{"v1.2.3-beta.2", []string{"v1.2.3-beta.1", "v1.2.3-alpha.9", "v1.2.2"}, "v1.2.3-beta.1"},
		{"v1.2.3-nightly.20261128", []string{"v1.2.3-nightly.20261127", "v1.2.3-nightly.20261129", "v1.2.2"}, "v1.2.3-nightly.20261127"},
		{"v2.0.0-rc.1", []string{"v2.0.0-beta.2", "v2.0.0-alpha.1"}, "v2.0.0-beta.2"},
		{"v2.0.0-rc.1", []string{"v2.0.0-alpha.1", "v1.9.0"}, "v2.0.0-alpha.1"},
		{"v2.0.0-beta.1", []string{"v2.0.0-alpha.3", "v1.9.0"}, "v2.0.0-alpha.3"},
		{"v1.3.0-rc.1", []string{"v1.2.10-nightly.20261120", "v1.2.10-nightly.20261201"}, "v1.2.10-nightly.20261201"},
		{"v1.3.0-rc.1", []string{"v1.2.10-nightly.20261120", "v1.2.9"}, "v1.2.10-nightly.20261120"},
		{"v1.0.8", []string{"v1.0.8-nightly.20261201"}, "v1.0.8-nightly.20261201"},
		{"v1.0.8", []string{"v1.0.8-nightly.20261201", "v1.0.7"}, "v1.0.7"},
	} {
		t.Run(tc.version, func(t *testing.T) {
			current, _ := ParseVersion(tc.version)
			got, err := PreviousTag(current, tc.tags)
			if err != nil || got != tc.want {
				t.Fatalf("PreviousTag() = %q, %v; want %q", got, err, tc.want)
			}
		})
	}
}

func TestPreviousTagTimestampVersion(t *testing.T) {
	current, _ := ParseVersion("v20261202164234")
	got, err := PreviousTag(current, []string{"v20261201120000", "v20261202100000", "v20261203000000"})
	if err != nil || got != "v20261202100000" {
		t.Fatalf("PreviousTag() = %q, %v; want v20261202100000", got, err)
	}
}

func TestPreviousTagTimestampFallsBackToStableSemver(t *testing.T) {
	current, _ := ParseVersion("v20261202164234")
	got, err := PreviousTag(current, []string{"v1.2.2", "v1.10.0", "v1.9.9"})
	if err != nil || got != "v1.10.0" {
		t.Fatalf("PreviousTag() = %q, %v; want v1.10.0", got, err)
	}
}

func TestPreviousTagErrorsWhenNoOlderBase(t *testing.T) {
	current, _ := ParseVersion("v2.0.0-rc.1")
	if _, err := PreviousTag(current, []string{"v2.0.0", "v3.0.0"}); err == nil {
		t.Fatal("expected error instead of reporting first release")
	}
}

func TestCompareVersions(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want int
	}{
		{"v1.2.3-rc.10", "v1.2.3-rc.2", 1},
		{"v1.2.3-rc", "v1.2.3-rc.1", -1},
		{"v1.2.3-rc", "v1.2.3-rc", 0},
		{"v1.2.3", "v1.2.3-rc.10", 1},
		{"v1.2.3-beta.1", "v1.2.3-rc.1", -1},
		{"v1.2.3-rc.1", "v1.2.3-beta.1", 1},
		{"v1.2.3-nightly.1", "v1.2.3-rc.1", 1},
		{"v1.10.0", "v1.9.9", 1},
		{"v20261202164234", "v20261202100000", 1},
		{"v20261202164234", "v1.2.3", 1},
	} {
		a, _ := ParseVersion(tc.a)
		b, _ := ParseVersion(tc.b)
		if got := CompareVersions(a, b); got != tc.want {
			t.Errorf("CompareVersions(%s, %s) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}
