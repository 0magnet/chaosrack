package buildstamp

import (
	"strings"
	"testing"
)

func TestVersionOf(t *testing.T) {
	for _, c := range []struct {
		main, rev, at string
		dirty         bool
		want          string
	}{
		{"v0.0.0-20261213120000-8df850ec5f3a", "", "", false, "v0.0.0-20261213120000-8df850ec"},
		{"v0.0.0-20261213120000-8df850ec5f3a+dirty", "", "", false, "v0.0.0-20261213120000-8df850ec+dirty"},
		{"v1.2.3", "", "", false, "v1.2.3"},
		{"(devel)", "8df850ec5f3a0000", "2026-12-13T12:00:00Z", false, "v0.0.0-20261213120000-8df850ec"},
		{"", "8df850ec5f3a0000", "2026-12-13T12:00:00Z", true, "v0.0.0-20261213120000-8df850ec+dirty"},
		{"(devel)", "", "", false, ""},
	} {
		if got := versionOf(c.main, c.rev, c.at, c.dirty); got != c.want {
			t.Errorf("versionOf(%q, %q, %q, %v) = %q, want %q", c.main, c.rev, c.at, c.dirty, got, c.want)
		}
	}
}

func TestTitleFallsBackToTheStamp(t *testing.T) {
	// A test binary records no main module version and no VCS settings.
	if Version() != "" {
		t.Skip("this test binary records a version")
	}
	if got := Title("go 1a2b3c4d"); got != "chaosrack go 1a2b3c4d" {
		t.Errorf("Title = %q", got)
	}
	if got := Title(""); got != "chaosrack" {
		t.Errorf("Title = %q", got)
	}
}

func TestTheTitleNamesTheFrontEnd(t *testing.T) {
	was := FrontEnd()
	t.Cleanup(func() { FrontEndSet(was) })
	FrontEndSet("chaosrack-gio")
	if got, want := Title("go 01234567"), "chaosrack-gio "; !strings.HasPrefix(got, want) || got == want {
		t.Errorf("the title is %q", got)
	}
}
