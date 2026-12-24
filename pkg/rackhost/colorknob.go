package rackhost

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// colorKnobFollow recolors a color knob's swatch and Level dial when its hue
// or level turns, as the page's apply does (pkg/attractor colorknob_js.go):
// the swatch is the color dialed, and the Level dial runs from black
// through the pure hue to white.
func (r *Rack) colorKnobFollow(c *racktui.Control) {
	base, ok := strings.CutSuffix(c.ID, "-hue")
	if !ok {
		base, ok = strings.CutSuffix(c.ID, "-lvl")
	}
	if !ok || !strings.HasPrefix(base, "ck-") {
		return
	}
	hue, level := r.shownAt(base+"-hue"), r.shownAt(base+"-lvl")
	dialed, pure := knobRGB(attractor.KnobColor(hue, level)), knobRGB(attractor.KnobColor(hue, 50))
	swatch, dial := "swatch "+strings.TrimPrefix(base, "ck-"), "cklevel "+base
	hex, hexText := "hex "+strings.TrimPrefix(base, "ck-"), fmt.Sprintf("%06X", dialed)
	for i, it := range r.pic.Items {
		if it == nil {
			continue
		}
		switch {
		case it.Mark == swatch && (it.Fill == nil || *it.Fill != dialed):
			n := *it
			n.Fill = &dialed
			r.setItemAlways(i, &n)
		case it.Mark == hex && it.Text != hexText:
			r.write(i, hexText)
		case it.Mark == dial && len(it.Conic) >= 5 && it.Conic[3] != float64(pure):
			n := *it
			n.Conic = slices.Clone(it.Conic)
			n.Conic[3] = float64(pure) // the stop between black and white
			r.setItemAlways(i, &n)
		}
	}
}

// shownAt is the number control id shows on the panel, one cell's or not.
func (r *Rack) shownAt(id string) float64 {
	i, ok := r.byID[id]
	if !ok {
		return 0
	}
	v, _ := strconv.ParseFloat(r.ctls[i].Value, 64) //nolint:errcheck // a dial's value is a number
	return v
}

// knobRGB is a color knob's color as the picture holds one.
func knobRGB(c [3]float32) int {
	b := func(v float32) int { return int(math.Round(float64(max(0, min(1, v))) * 255)) }
	return b(c[0])<<16 | b(c[1])<<8 | b(c[2])
}

// setItemAlways sets item i, as the next patch's, whatever it looked like.
func (r *Rack) setItemAlways(i int, it *rackpic.Item) {
	r.pic.Gen++
	r.pic.Items[i] = it
	r.changed[i] = r.pic.Gen
}
