package attractor

import (
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// Each module and each of its controls is described once, and in the manual.
func TestModulesAreWhole(t *testing.T) {
	keys, ids := map[string]bool{}, map[string]bool{}
	once := func(id string) {
		if ids[id] {
			t.Errorf("%s is the id of two controls", id)
		}
		ids[id] = true
	}
	told := func(id, entry string) {
		if doc(entry) == "" {
			t.Errorf("%s has no entry %s in the manual", id, entry)
		}
	}
	entry := func(own, id string) string {
		if own != "" {
			return own
		}
		return id
	}
	for i := range rackModules {
		m := &rackModules[i]
		if keys[m.Key()] {
			t.Errorf("two modules are %q", m.Key())
		}
		keys[m.Key()] = true
		if m.ID != "" {
			told(m.Key(), m.Doc)
		}
		if m.Screen.After > len(m.Cells) {
			t.Errorf("%s's screen comes after %d cells of its %d", m.Key(), m.Screen.After, len(m.Cells))
		}
		cells := len(m.Cells)
		if m.Standard && len(m.Presses) > 0 {
			cells++ // the buttons' own
		}
		if n := len(m.Screens); n > 0 && cells != m.screensWide() {
			t.Errorf("%s has %d cells under %d screens", m.Key(), cells, n)
		}
		for _, s := range m.Screens {
			once(s.ID)
			told(s.ID, s.ID)
		}
		for d := range m.Controls {
			once(d.ID)
			told(d.ID, entry(d.Doc, d.ID))
			if d.PermaKey == "" && !d.Unlinked && d.ID != EffectsTape && !slices.Contains(CubeCameraAngles[:], d.ID) { // its three switches' keys do, and LinkCubeCamera
				t.Errorf("no link carries %s", d.ID)
			}
			if d.IsSelect && !slices.ContainsFunc(d.Options, func(o ControlOption) bool { return o.Value == d.SelectDef }) {
				t.Errorf("%s has no position %q to start in", d.ID, d.SelectDef)
			}
			for _, o := range d.Options {
				told(d.ID, entry(o.Doc, entry(d.Doc, d.ID)+"="+o.Value))
			}
			if !d.IsSelect && (d.Def < d.Min || d.Def > d.Max) {
				t.Errorf("%s starts at %v, outside %v to %v", d.ID, d.Def, d.Min, d.Max)
			}
		}
		for _, s := range m.Switches {
			once(s.ID)
			told(s.ID, entry(s.Doc, s.ID))
		}
		for _, b := range m.Presses {
			once(b.ID)
			told(b.ID, b.ID)
		}
	}
}

// A layer of the Looper's keeps the knobs as the panel has them: the same
// ranges, and the same places to start.
func TestLayersKeepTheKnobsRanges(t *testing.T) {
	stateless := []string{"syn-bend", "syn-feed"} // a hand's, and one the layers go without
	for i := range rackModules {
		for d := range rackModules[i].Controls {
			opened := keysynth.ParamsOfState("")
			number := opened.Field(d.ID)
			if d.IsSelect || number == nil || slices.Contains(stateless, d.ID) {
				continue
			}
			if *number != d.Def {
				t.Errorf("%s starts at %v on the panel and at %v in a layer", d.ID, d.Def, *number)
			}
			low, high := keysynth.ParamsOfState(d.ID+"=-1e9"), keysynth.ParamsOfState(d.ID+"=1e9")
			if *low.Field(d.ID) != d.Min || *high.Field(d.ID) != d.Max {
				t.Errorf("%s goes from %v to %v on the panel and from %v to %v in a layer", d.ID, d.Min, d.Max, *low.Field(d.ID), *high.Field(d.ID))
			}
		}
	}
}
