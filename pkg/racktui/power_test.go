package racktui

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/controlspec"
)

// cellRecord keeps what was painted last.
type cellRecord struct{ cell cellAt }

func (r *cellRecord) Set(_, _ int, c cellAt) { r.cell = c }

func TestAnUnpoweredPanelHasNoLight(t *testing.T) {
	var r cellRecord
	p := unpoweredPainter{&r}
	p.Set(0, 0, cellAt{Ch: '7', Style: styValue})
	if r.cell.Ch != ' ' {
		t.Error("a reading is on its glass")
	}
	p.Set(0, 0, rgbCell('7', puLED, puGlass))
	if r.cell.Ch != ' ' {
		t.Error("a P-unit's display is lit")
	}
	p.Set(0, 0, rgbCell('●', puLED, puPlate))
	if r.cell.Ch != '●' || lampLit(r.cell.Top) {
		t.Errorf("a lamp is %+v", r.cell)
	}
	printed := rgbCell('a', puGrey, puPlate)
	p.Set(0, 0, printed)
	if r.cell != printed {
		t.Error("the panel's print has changed")
	}
}

// handRack is a rack whose encoders take no hand.
type handRack struct{ fakeRack }

func (handRack) HandTakes(id string) bool { return id == controlspec.PowerID }

func TestAHandIsAskedAbout(t *testing.T) {
	if !HandTakes(struct{}{}, "x") {
		t.Error("a rack that says nothing about hands refuses one")
	}
	if HandTakes(handRack{}, "x") || !HandTakes(handRack{}, controlspec.PowerID) {
		t.Error("the rack is not asked")
	}
}
