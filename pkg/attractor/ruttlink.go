package attractor

import (
	"slices"
	"strconv"
	"strings"
)

// ruttColorKey was the Rutt-Etra's own COL: 0 the rack's gradient, 1 the picture
// or, drawing the sound, each line's note. SRC in the Colors module says both now.
const ruttColorKey = "p.rutt-color"

// ruttColorLink is link h with that COL as the SRC, and for the sound the MAP,
// that color as it did, or h where it has none.
func ruttColorLink(h string) string {
	parts := strings.Split(h, "&")
	at := slices.IndexFunc(parts, func(p string) bool { return strings.HasPrefix(p, ruttColorKey+"=") })
	if at < 0 {
		return h
	}
	set := parts[at] != ruttColorKey+"=0"
	sound := slices.Contains(parts, "p."+RuttSource+"=1")
	parts = slices.Delete(parts, at, at+1)
	if !set {
		return strings.Join(parts, "&")
	}
	source, was := gradientSourceCamera, []string{"gs="}
	if sound {
		source, was = gradientSourceNote, []string{"gs=", "gc=", "rf=", "gr="}
	}
	parts = slices.DeleteFunc(parts, func(p string) bool {
		return slices.ContainsFunc(was, func(k string) bool { return strings.HasPrefix(p, k) })
	})
	parts = append(parts, "gs="+strconv.Itoa(source))
	if sound {
		parts = append(parts, "gc=4")
	}
	return strings.Join(parts, "&")
}
