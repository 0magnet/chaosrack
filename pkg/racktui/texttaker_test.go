package racktui

import (
	"testing"

	"github.com/gdamore/tcell/v3"

	"github.com/0magnet/chaosrack/pkg/controlspec"
)

// takerRack is a fakeRack told when the panel takes text.
type takerRack struct {
	fakeRack
	told []bool
}

func (r *takerRack) TextTakingSet(taking bool) { r.told = append(r.told, taking) }

// The page leaves letters to the panel while it takes them as text: a filter
// begun with /, and a text control being typed into. It is told once each
// way, and told the panel takes none as the panel stops.
func TestTheSourceIsToldWhileThePanelTakesText(t *testing.T) {
	text := Control{ControlInfo: controlspec.ControlInfo{ID: "banner", IsText: true}, Value: "ab"}
	r := &takerRack{fakeRack: fakeRack{ctls: []Control{text}}}
	p := newPanel(&r.fakeRack)
	p.src = r
	key := func(k tcell.Key, s string) {
		p.key(tcell.NewEventKey(k, s, tcell.ModNone))
		p.textTakingTell()
	}
	want := func(step string, told ...bool) {
		t.Helper()
		if len(r.told) != len(told) {
			t.Fatalf("after %s the source was told %v, want %v", step, r.told, told)
		}
		for i := range told {
			if r.told[i] != told[i] {
				t.Fatalf("after %s the source was told %v, want %v", step, r.told, told)
			}
		}
	}
	key(tcell.KeyDown, "")
	want("an arrow")
	key(tcell.KeyRune, "/")
	want("/", true)
	key(tcell.KeyRune, "b")
	want("a filter letter", true)
	key(tcell.KeyEscape, "")
	want("Escape", true, false)
	key(tcell.KeyEnter, "")
	want("Enter on a text control", true, false, true)
	key(tcell.KeyEnter, "")
	want("Enter again", true, false, true, false)
	key(tcell.KeyRune, "/")
	p.textTakingEnd()
	want("the panel stopping", true, false, true, false, true, false)
}
