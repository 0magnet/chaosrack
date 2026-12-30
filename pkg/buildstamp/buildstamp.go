// Package buildstamp names the build that is running, for the panel's title:
// the module's version, or a pseudo-version made from the commit the build
// info records.
package buildstamp

import (
	"runtime/debug"
	"strings"
	"time"
)

// commitLen is how much of a commit the title shows.
const commitLen = 8

// Version is this build's version, as v0.0.0-20261213120000-8df850ec, or ""
// when the binary records none (TinyGo, or a build outside a checkout).
func Version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	var rev, at string
	dirty := false
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.time":
			at = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	return versionOf(info.Main.Version, rev, at, dirty)
}

// versionOf is the version a build with these records names.
func versionOf(mainVersion, rev, at string, dirty bool) string {
	if v := strings.TrimSuffix(mainVersion, "+dirty"); v != "" && v != "(devel)" {
		return pseudoShort(v) + dirtyMark(dirty || strings.HasSuffix(mainVersion, "+dirty"))
	}
	if rev == "" {
		return ""
	}
	if len(rev) > commitLen {
		rev = rev[:commitLen]
	}
	stamp := "00000000000000"
	if t, err := time.Parse(time.RFC3339, at); err == nil {
		stamp = t.UTC().Format("20060102150405")
	}
	return "v0.0.0-" + stamp + "-" + rev + dirtyMark(dirty)
}

// pseudoShort cuts a pseudo-version's twelve figure commit to commitLen.
func pseudoShort(v string) string {
	i := strings.LastIndex(v, "-")
	c := v[i+1:]
	if i < 0 || len(c) != 12 || strings.Trim(c, "0123456789abcdef") != "" {
		return v
	}
	return v[:i+1] + c[:commitLen]
}

func dirtyMark(dirty bool) string {
	if dirty {
		return "+dirty"
	}
	return ""
}

// frontEnd is the name of the front end that is running.
var frontEnd = "chaosrack"

// FrontEnd names the front end that is running, as chaosrack-gio or
// chaosrack-wasm, for the titles of its windows.
func FrontEnd() string { return frontEnd }

// FrontEndSet names it, once, before a window opens.
func FrontEndSet(name string) { frontEnd = name }

// Title is the panel window's title: the front end and the version, or
// fallback when the build records no version.
func Title(fallback string) string {
	v := Version()
	if v == "" {
		v = fallback
	}
	return strings.TrimSpace(frontEnd + " " + v)
}
