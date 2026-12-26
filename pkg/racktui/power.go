package racktui

import (
	"strings"

	"github.com/0magnet/chaosrack/pkg/controlspec"
)

// HandTaker is a rack that says whether a hand on a control does anything now:
// an encoder and a button do nothing without power.
type HandTaker interface {
	HandTakes(id string) bool
}

// HandTakes reports whether a hand on src's control id does anything.
func HandTakes(src any, id string) bool {
	h, ok := src.(HandTaker)
	return !ok || h.HandTakes(id)
}

// ModelOn has the model drawn for as long as a panel drives the rack, and
// gives back what puts it as it was. In the page, chaosrack in the
// instrument's terminal is what runs the model, and stopping it leaves MODEL
// at OFF; a panel on a host is the same command, so it does the same. The
// rack's Power switch is left to a hand.
func ModelOn(src Source) (restore func()) {
	cs, err := src.Controls()
	if err != nil {
		return func() {}
	}
	for _, c := range cs {
		if !c.IsSelect || c.Value != "" || !strings.HasPrefix(c.ID, "bay-") || !strings.HasSuffix(c.ID, "-sel-all") {
			continue
		}
		if src.Set(controlspec.ModelOnID, "1") != nil {
			return func() {}
		}
		return func() { _ = src.Set(controlspec.ModelOnID, "0") } //nolint:errcheck // on the way out; the page may already be gone
	}
	return func() {}
}

// unpoweredPainter paints the panel with no light in it: a display's words are
// gone from its glass, and a lamp and a ring are as dark as unlit ones.
type unpoweredPainter struct{ Painter }

func (p unpoweredPainter) Set(x, y int, c cellAt) {
	switch {
	case !c.Art:
		if c.Style == styValue {
			c.Ch = ' '
		}
	case lampLit(c.Bottom): // where the cursor is, which is the panel's and not a lamp
		c.Ch, c.Bottom = ' ', [3]uint8{puGrey.R, puGrey.G, puGrey.B}
	case lampLit(c.Top) && c.Bottom == [3]uint8{puGlass.R, puGlass.G, puGlass.B}:
		c.Ch = ' '
	case lampLit(c.Top):
		for i := range c.Top {
			c.Top[i] /= 5
		}
	}
	p.Painter.Set(x, y, c)
}

// lampLit reports whether c is a lit lamp's color: bright, and far from gray.
func lampLit(c [3]uint8) bool {
	most, least := max(c[0], c[1], c[2]), min(c[0], c[1], c[2])
	return most > 95 && float64(most-least) > 0.55*float64(most)
}

// powered reports whether the rack the panel shows has its Power switch on.
func (p *panel) powered() bool {
	for i := range p.all {
		if p.all[i].ID == controlspec.PowerID {
			return switchOn(p.all[i])
		}
	}
	return true
}
