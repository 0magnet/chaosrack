package rackhost

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The panel without power. Every item is asked what of it gives light, by how
// it is drawn and not by a list of the displays there are, so that a new
// module is dark without power by itself (power_test.go walks them all). The
// colors are those of panel.css under .rack-unpowered.

const (
	unlitWord     = 0x8d959c // a word on a button whose lamp is out
	unlitPosition = 0x7fd0ff // a position of a selector, chosen or not
	unlitPointer  = 0xf0f0f0 // the LED selector's pointer, which is of its color
	unlitSwatch   = 0x0c1014
	unlitRing     = 0x171c21 // a color dial's ring
	unlitPinEdge  = 0x4a5560
	unlitKey      = 0xd4d4d4 // a white key of a generator's, whose light is out
	keyLight      = 0x16f06a // and with it on (attractor gen_js.go)

	// unlitShare is what is left of a lamp's color with no light in it.
	unlitShare = 0.12
)

// The track of a switch that is off (panel.css .sw).
var unlitTrack = []int{0x141414, 0x242424}

// seen is item i of the picture as the panel shows it. Called with r.mu held.
func (r *Rack) seen(i int) *rackpic.Item {
	it := r.pic.Items[i]
	if it == nil || r.powered() || r.printed(i) {
		return r.stand.item(it)
	}
	return r.stand.item(r.unlit(it))
}

// printed reports whether item i is paint however bright its color: the marks
// of the Style module's knobs, each in the color it stands for.
func (r *Rack) printed(i int) bool {
	it := r.pic.Items[i]
	if it == nil || it.Mark != "" || it.Fill == nil || it.Pointer() || it.Text != "" || it.Glow != nil && vivid(*it.Glow) {
		return false
	}
	for _, id := range []string{"led-color", "phosphor"} {
		b, ok := r.pic.Ctls[id]
		if !ok {
			continue
		}
		dx, dy := it.X+it.W/2-b[0]-b[2]/2, it.Y+it.H/2-b[1]-b[3]/2
		if math.Hypot(dx, dy) < max(b[2], b[3]) && it.W < 20 && it.H < 20 {
			return true
		}
	}
	return false
}

// vivid reports whether color c is a lamp's: bright, and far from gray. The
// panel's print is white, gray and pale.
func vivid(c int) bool {
	a, b, d := c>>16&0xff, c>>8&0xff, c&0xff
	most, least := max(a, b, d), min(a, b, d)
	return most > 95 && float64(most-least) > 0.55*float64(most)
}

// unlit is it with its light gone. Called with r.mu held.
func (r *Rack) unlit(was *rackpic.Item) *rackpic.Item {
	cp := *was
	it := &cp
	color := func(c int) *int { return &c }
	word, _, _ := strings.Cut(it.Mark, " ")
	if it.FontFace == "dseg" || it.FontFace == "dmd" || word == "mro" || word == "led" || word == "ustep" || listChoice(it) {
		it.Text, it.TextGlow = "", nil // the glass and its unlit segments stay
	}
	if word == "ring" {
		dark := attractor.LEDColors[r.ledColorIndex()]
		ledLight(it, -1, hexColor(dark.BG), hexColor(dark.BD))
	}
	if it.Text != "" && it.TextGlow != nil && it.Ink != nil {
		// A lit word: a selector's position, or a button's legend.
		it.Ink = color(unlitWord)
		if it.FontFace == "b612" && word != "tab" {
			it.Ink, it.Opacity = color(unlitPosition), 0.85
		}
	}
	it.TextGlow, it.Glow, it.GlowBlur = nil, nil, 0
	if len(it.Conic) > 0 { // the angle it starts at, then a color and an angle by turns
		it.Conic = slices.Clone(it.Conic)
		for i := 1; i < len(it.Conic); i += 2 {
			if it.Conic[i] >= 0 {
				it.Conic[i] = unlitRing
			}
		}
	}
	switch {
	case it.Fill == nil:
	case word == "swatch":
		it.Fill = color(unlitSwatch)
	case word == "pad":
		it.Fill, it.Border = color(padOff), color(padEdge)
		if it.Gradient != nil {
			it.Gradient = nil
		}
	case word == "drum":
		if n, err := strconv.Atoi(it.Mark[len("drum "):]); err == nil {
			it.Fill, it.Gradient = r.drumPads.base[n].Fill, r.drumPads.base[n].Gradient
		}
	case word == "key":
		if n, ok := keyMark(it.Mark); ok {
			it.Fill, it.Gradient = r.keys.base[n].Fill, r.keys.base[n].Gradient
		}
	case *it.Fill == keyLight:
		it.Fill = color(unlitKey)
	case it.Pointer():
		if vivid(*it.Fill) {
			it.Fill = color(unlitPointer)
		}
	case toggleTrack(it):
		it.Fill, it.Gradient = color(unlitTrack[1]), unlitTrack
	case it.Round != 0 && it.Border != nil && vivid(*it.Border):
		it.Fill, it.Border = color(pinDark), color(unlitPinEdge)
	case vivid(*it.Fill):
		it.Fill = color(mixRGB(0, *it.Fill, unlitShare))
	}
	for _, c := range it.Gradient {
		if vivid(c) {
			it.Gradient = nil
			break
		}
	}
	switch {
	case it.Border == nil || !vivid(*it.Border):
	case it.Fill == nil && it.Text == "":
		it.Border = nil // a mark round a display
	default:
		it.Border = color(hexColor(attractor.LEDColors[r.ledColorIndex()].BD))
	}
	return it
}

// listChoice reports whether it is a list's or a text field's glass with what
// is chosen or typed on it: a button's words are in its middle.
func listChoice(it *rackpic.Item) bool {
	return it.Mark == "" && it.PadLeft > 0 && it.Fill != nil && it.Border != nil
}

// toggleTrack reports whether it is a switch's track, lit green.
func toggleTrack(it *rackpic.Item) bool {
	return len(it.Gradient) == 2 && it.CornerRadius > 0 && it.W > it.H && vivid(it.Gradient[1]) && it.Mark == ""
}
