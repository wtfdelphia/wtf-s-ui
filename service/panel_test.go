package service

import "testing"

func TestParseLatestTagRedirect(t *testing.T) {
	tag, err := parseLatestTagRedirect("https://github.com/wtfdelphia/wtf-s-ui/releases/tag/v1.6.3-qs2")
	if err != nil || tag != "v1.6.3-qs2" {
		t.Fatalf("got %q, %v", tag, err)
	}
	for _, bad := range []string{"", "https://github.com/wtfdelphia/wtf-s-ui/releases", "https://github.com/x/releases/tag/"} {
		if _, err := parseLatestTagRedirect(bad); err == nil {
			t.Fatalf("expected error for %q", bad)
		}
	}
}

func TestPanelScriptURLsByTag(t *testing.T) {
	urls := panelScriptURLs("v1.6.3-qs2")
	if len(urls) != 4 {
		t.Fatalf("want 4 urls, got %d", len(urls))
	}
	want := "https://raw.githubusercontent.com/wtfdelphia/wtf-s-ui/v1.6.3-qs2/install.sh"
	if urls[0] != want {
		t.Fatalf("got %q want %q", urls[0], want)
	}
	for _, u := range urls {
		if len(u) >= 6 && u[len(u)-6:] == "/main/" {
			t.Fatalf("url must not reference main: %q", u)
		}
	}
}
