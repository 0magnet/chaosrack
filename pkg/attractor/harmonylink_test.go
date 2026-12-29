package attractor

import (
	"strings"
	"testing"
)

// A link made before HARMONY could count from the pitch opens as it sounded, and no
// other link is changed.
func TestAnOldLinkKeepsTheHarmonyOfTheSound(t *testing.T) {
	key := ModuleControl(HarmonySourceID).PermaKey + "="
	for link, want := range map[string]string{
		"zho=1&zht=2":              "1", // HARMONY unsaid is at its first, 7
		"zho=1&zhh=5&zht=-3":       "1",
		"zho=1&zhh=5&zht=-3&zhf=0": "0",
		"zho=1&zhh=5&zht=-3&zhf=1": "1",
		"zho=1&zhh=5":              "",
		"zho=1&zhh=0&zht=2":        "",
		"zhh=5&zht=2":              "", // the effect is off
		"zpd=0.3":                  "",
	} {
		got := ""
		out := migrateHash("#lorenz&" + link)
		for _, part := range strings.Split(out, "&") {
			if v, ok := strings.CutPrefix(part, key); ok {
				got += v
			}
		}
		if got != want {
			t.Errorf("%s opens with the harmony from %q, want %q", link, got, want)
		}
		if again := migrateHash(out); strings.Count(again, "&"+key) != strings.Count(out, "&"+key) {
			t.Errorf("%s became %s, and then %s", link, out, again)
		}
	}
}

func TestTheHarmonysSourceIsSaidWithBothOn(t *testing.T) {
	r := newPanelRack(t)
	for _, step := range []struct {
		id, v string
		both  bool
	}{{"fx-pit-harm", "7", false}, {"fx-pit-tune", "2", true}, {"fx-pit-harm", "0", false}} {
		r.set(step.id, step.v)
		if got := r.p.HarmonyOnPitch(); got != step.both {
			t.Errorf("with %s at %s: %v", step.id, step.v, got)
		}
	}
}

// A scene kept before it opens as its link does.
func TestAnOldLookKeepsTheHarmonyOfTheSound(t *testing.T) {
	if part := LookPartOf(ModuleControl(HarmonySourceID).PermaKey); part != LookPartSound {
		t.Errorf("the harmony's source is of part %v of a look", part)
	}
}
