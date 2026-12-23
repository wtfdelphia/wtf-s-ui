package service

import "testing"

func TestIsNewerVersion(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"1.6.12-qs1", "1.6.3-qs2", true},
		{"v1.6.12-qs1", "1.6.3-qs2", true},
		{"1.6.12-qs2", "1.6.12-qs1", true},
		{"1.6.12-qs1", "1.6.12-qs1", false},
		{"1.6.12-qs1", "1.6.12-qs2", false},
		{"1.6.12", "1.6.3-qs2", true},
		{"1.7.0-beta", "1.6.6", false},
		{"", "1.6.6", false},
		{"1.6.7", "dev", false},
	}
	for _, tc := range cases {
		if got := isNewerVersion(tc.latest, tc.current); got != tc.want {
			t.Errorf("isNewerVersion(%q, %q) = %v, want %v", tc.latest, tc.current, got, tc.want)
		}
	}
}

func TestReleaseTagPattern(t *testing.T) {
	for _, tag := range []string{"v1.6.12-qs1", "v1.6.3-qs2"} {
		if !releaseTagPattern.MatchString(tag) {
			t.Errorf("releaseTagPattern rejected fork tag %q", tag)
		}
	}
	for _, tag := range []string{"v1.6.12", "1.6.12-qs1", "v1.6.12-qs", "v1.6.12;rm"} {
		if releaseTagPattern.MatchString(tag) {
			t.Errorf("releaseTagPattern accepted %q", tag)
		}
	}
}
