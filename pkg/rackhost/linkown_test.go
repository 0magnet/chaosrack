package rackhost

import (
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// A link of a rack carries what no control holds, and another rack takes all of it.
func TestALinkCarriesEquationsAndTheSweep(t *testing.T) {
	for _, c := range []struct {
		name string
		put  func(r *Rack)
		want string
	}{
		{"equations", func(r *Rack) {
			set(t, r, r.selector, "custom")
			set(t, r, "custom-eq-0", "a*(y - x) + 0")
			set(t, r, "custom-a", "3.5")
		}, "&eq=" + attractor.LinkTextEscape("a*(y - x) + 0")},
		{"sweep", func(r *Rack) {
			set(t, r, r.selector, "rossler")
			if _, err := r.Scene(64, 48, 1); err != nil {
				t.Fatal(err)
			}
			set(t, r, r.selector, "bifurcation")
			if _, err := r.Scene(64, 48, 1); err != nil {
				t.Fatal(err)
			}
			set(t, r, "bif-sweep", "1")
		}, "&" + attractor.LinkBifSweep + "=rossler-"},
	} {
		r := presetRack(t, mapStore{})
		c.put(r)
		link := r.LinkNow()
		if !strings.Contains(link, c.want) {
			t.Errorf("%s: %s has no %s", c.name, link, c.want)
			continue
		}
		to := presetRack(t, mapStore{})
		if _, skipped, _, err := to.LinkLoad(link, false); err != nil || len(skipped) > 0 {
			t.Errorf("%s: of %s the rack skips %v, and says %v", c.name, link, skipped, err)
		}
		if again := to.LinkNow(); again != link {
			t.Errorf("%s: %s comes back as %s", c.name, link, again)
		}
	}
}
