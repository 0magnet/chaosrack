package attractor

import (
	"slices"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/lookdeck"
)

// lookPictureKeys are the keys that are the picture's for want of anything that places
// them: a new key that is not one of these has to be put with the sound or the rack.
const lookPictureKeys = `ar bd bfd bfs bk bn cb cg ck cm ct dn drag eq fl fm fo gc gd gh gp gr gs ivo ky la lo lr lw pd pf ph
	pm po ps pt pts pw px py rb rf rot rx ry rz sg sk sp sw tb tn tr tx vce vcrx vcry vcrz vcv vd vo vq vr vt vw w2 wh wl wp wt z zb`

func TestEveryLinkKeyHasItsPartOfALook(t *testing.T) {
	placed := strings.Fields(lookPictureKeys)
	linkKeysWritten(t, func(key, where string) {
		if _, known := lookKeyParts[key]; !known && LookPartOf(key) == LookPartPicture && !slices.Contains(placed, key) {
			t.Errorf("link key %q (%s) is in no part of a look (looklink.go)", key, where)
		}
	})
	for key, want := range map[string]LookPart{
		"g1f": LookPartSound, "s2v": LookPartSound, "si1a": LookPartSound, "p.rho": LookPartPicture, "vm.zoom": LookPartPicture,
		"mt": LookPartRack, "lkb": LookPartRack, "mx": LookPartSound, "lw": LookPartPicture, "gso": LookPartSound,
		"p." + wobbulatorKnobs[0].ID: LookPartSound, "m." + wobbulatorKnobs[0].ID: LookPartSound, "xmf": LookPartPicture,
	} {
		if got := LookPartOf(key); got != want {
			t.Errorf("%s is of part %v, want %v", key, got, want)
		}
	}
}

// laid is link as it would be with what LookChange said done to it.
func laid(now, change string, gone []string) string {
	model, parts := linkParts(now)
	_, set := linkParts(change)
	parts = slices.DeleteFunc(parts, func(p [2]string) bool {
		return slices.Contains(gone, p[0]) || slices.ContainsFunc(set, func(s [2]string) bool { return s[0] == p[0] })
	})
	for _, s := range set {
		if s != lookNothing {
			parts = append(parts, s)
		}
	}
	slices.SortFunc(parts, func(a, b [2]string) int { return strings.Compare(a[0], b[0]) })
	return linkJoin(model, parts)
}

func TestALookChangesWhatDiffersAndNoMore(t *testing.T) {
	const now = "lorenz&lw=3&gs=2&p.rho=99&g1f=45&mt=140&bk=x&radio=y&mx=rl.g1"
	const look = "lorenz&lw=2&p.rho=99&g1f=52&loop=z&mt=90&hb=1"
	link, gone, settled := LookChange(now, LookOf(look), LookPartPicture)
	if link != "lorenz&lw=2&q=0" || !slices.Equal(gone, []string{"gs", "bk"}) || settled {
		t.Errorf("the picture: %q, without %v", link, gone)
	}
	after := laid(now, link, gone)
	if after != "lorenz&g1f=45&lw=2&mt=140&mx=rl.g1&p.rho=99&radio=y" {
		t.Errorf("after the picture it is %q", after)
	}
	if _, gone, settled := LookChange(after, LookOf(look), LookPartPicture); !settled {
		t.Errorf("the picture is not there yet: %v", gone)
	}
	link, gone, _ = LookChange(after, LookOf(look), LookPartSound)
	if link != "lorenz&g1f=52&loop=z" || !slices.Equal(gone, []string{"mx"}) {
		t.Errorf("the sound: %q, without %v; the station is to go on", link, gone)
	}
	after = laid(after, link, gone)
	if _, _, settled := LookChange(after, LookOf(look), LookPartSound); !settled {
		t.Errorf("%q is not there yet", after)
	}
}

// A model's opening view is said by a key, and by a link of the model alone.
func TestALookOpensAModelAsItsLinkDoes(t *testing.T) {
	for _, c := range []struct {
		now, look string
		opens     bool
	}{
		{"lorenz&lw=2", "lorenz", true},
		{"lorenz&mt=90&op=1", "lorenz&lw=2", false},
		{"lorenz", "lorenz&lw=2", false},
		{"lorenz&lw=2", "lorenz&lw=2&op=1", true},
	} {
		link, _, _ := LookChange(c.now, c.look, LookPartPicture)
		if LinkOpens(link) != c.opens {
			t.Errorf("%q from %q by %q: opens %v", c.look, c.now, link, !c.opens)
		}
	}
}

// Links from before the bay say nothing of it, and none carries what a hand is at now.
func TestTheLooksBayIsOffAsTheRackOpens(t *testing.T) {
	for d := range moduleLooks.Controls {
		off := map[string]string{LooksStore: LooksPlay, LooksChain: lookdeck.ChainOff, LooksOutput: LooksOff, LooksHold: LooksOff}[d.ID]
		if off != "" && d.SelectDef != off {
			t.Errorf("%s opens at %s", d.ID, d.SelectDef)
		}
		if d.Unlinked != (d.PermaKey == "") {
			t.Errorf("%s has the link key %q", d.ID, d.PermaKey)
		}
	}
	if d := moduleLooks.control(LooksDim); d.Def != 0 {
		t.Errorf("dim opens at %v", d.Def)
	}
}

func TestTheRacksOwnLooksAreWhole(t *testing.T) {
	looks := LooksFactory()
	if len(looks) != 14 {
		t.Fatalf("%d looks", len(looks))
	}
	for _, l := range looks {
		if ModelLabel(LookModel(l.State)) == LookModel(l.State) {
			t.Errorf("%s is of model %q, which has no name", l.Name, LookModel(l.State))
		}
		if l.Still == nil || len([]rune(l.Name)) > lookdeck.NameMost {
			t.Errorf("%s has no still or too long a name", l.Name)
		}
		if LookOf(l.State) != l.State {
			t.Errorf("%s has something that is no look's", l.Name)
		}
		_, parts := linkParts(l.State)
		for _, p := range parts {
			if p[0] == "rot" && !strings.Contains(l.State, "ar=0") {
				t.Errorf("%s is posed and does not say that it stands still", l.Name)
			}
		}
	}
}

func TestTheCrossfadeIsAsLongAsLengthSays(t *testing.T) {
	s := LooksSettings{Change: "wipe", Length: 4}
	if step := s.Transition(120); step.Kind != "wipe" || step.Seconds != 2 {
		t.Errorf("4 beats at 120 are %s of %v s", step.Kind, step.Seconds)
	}
	s.Length = 0
	if step := s.Transition(120); step.Kind != "" {
		t.Errorf("no length is a %s", step.Kind)
	}
	for _, o := range moduleLooks.control(LooksChange).Options {
		s = LooksSettings{Change: o.Value, Length: 1}
		if step := s.Transition(60); (step.Kind == "") != (o.Value == "cut") || step.Kind != "" && step.Seconds != 1 {
			t.Errorf("%s gives %q of %v s", o.Value, step.Kind, step.Seconds)
		}
	}
}
