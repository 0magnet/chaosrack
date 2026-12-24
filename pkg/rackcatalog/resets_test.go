package rackcatalog

import (
	"math"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// resetless are the dials and knobs with no reset button, as path.Match
// patterns, and why.
var resetless = map[string]string{
	"bay-visual-0-sel-all": "it chooses the model, and none is the one to go back to",
	"fam-*":                "it chooses the model, as MODEL does",
	"stlfile-builtin":      "its first position is the file a person loaded, which may not be there",
	"mix-??-*":             "it is a pin: a press takes it out",
	"modmx-*":              "it shows the route of the cell chosen on the Mod matrix, not a setting of its own",
	"gen-?-wave":           "off is its first detent, and it shares its cell with the output's dial",
	"gen-?-out":            "off is its first detent, and it shares its cell with the wave's dial",
	"scope*-tmode":         "one of the trigger's three small dials, in a cell whose reset is the level's",
	"scope*-slope":         "one of the trigger's three small dials, in a cell whose reset is the level's",
	"scope*-chan":          "one of the trigger's three small dials, in a cell whose reset is the level's",
}

// resetsIn is the controls that the reset buttons among items put back: those
// a button names, or else the one whose cell it is in.
func resetsIn(items []*rackpic.Item, ctls map[string][4]float64) map[string]bool {
	out := map[string]bool{}
	for _, it := range items {
		if it == nil || it.Mark != "rst" && !strings.HasPrefix(it.Mark, "rst ") {
			continue
		}
		if ids := strings.Fields(it.Mark)[1:]; len(ids) > 0 {
			for _, id := range ids {
				out[id] = true
			}
			continue
		}
		x, y := it.X+it.W/2, it.Y+it.H/2
		in, area := "", math.Inf(1)
		for id, b := range ctls {
			if a := b[2] * b[3]; x >= b[0] && x <= b[0]+b[2] && y >= b[1] && y <= b[1]+b[3] && a < area {
				in, area = id, a
			}
		}
		out[in] = true
	}
	return out
}

// Every dial and knob on the panel has a reset button, or a reason why not.
func TestEveryDialAndKnobHasAReset(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	turned := map[string]bool{}
	for _, k := range c.Controls {
		turned[k.ID] = !k.IsSwitch && !k.IsText
	}
	missing := map[string]bool{}
	check := func(items []*rackpic.Item, ctls map[string][4]float64) {
		resets := resetsIn(items, ctls)
		for id := range ctls {
			if turned[id] && !resets[id] {
				missing[id] = true
			}
		}
	}
	check(c.Picture.Items, c.Picture.Ctls)
	for _, b := range c.Banks {
		check(b.Items, b.Ctls)
	}
	ids := []string{}
	for id := range missing {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	excused := map[string]bool{}
	for _, id := range ids {
		found := false
		for pattern := range resetless {
			if ok, err := path.Match(pattern, id); err != nil {
				t.Fatal(err)
			} else if ok {
				found, excused[pattern] = true, true
			}
		}
		if !found {
			t.Errorf("%s has no reset button", id)
		}
	}
	for pattern := range resetless {
		if !excused[pattern] {
			t.Errorf("all of %s have a reset button now: take it out of resetless", pattern)
		}
	}
}
