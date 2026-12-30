package rackhost

import (
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The Style module's LED color, natively: every readout drawn in an LED
// color — its lit segments, its ground and its border — redrawn in the one
// chosen, from the table the page colors its readouts from.

// hexColor is a CSS "#rrggbb" as the picture holds a color.
func hexColor(s string) int {
	v, err := strconv.ParseInt(strings.TrimPrefix(s, "#"), 16, 32)
	if err != nil {
		return -1
	}
	return int(v)
}

// colorLEDs redraws the readouts in the LED color chosen. A readout is
// known by its colors being one of the table's, which it was drawn in.
// Called with r.mu held, when the color is turned and when a bank is put up.
func (r *Rack) colorLEDs() {
	want := attractor.LEDColors[0]
	for _, c := range attractor.LEDColors {
		if c.Name == r.value("led-color") {
			want = c
		}
	}
	to := map[int]int{}
	for _, c := range attractor.LEDColors {
		to[hexColor(c.Col)] = hexColor(want.Col)
		to[hexColor(c.BG)] = hexColor(want.BG)
		to[hexColor(c.BD)] = hexColor(want.BD)
		to[hexColor(c.Glow)] = hexColor(want.Glow)
	}
	recolor := func(p **int) bool {
		if *p == nil {
			return false
		}
		n, ok := to[**p]
		if !ok || n == **p {
			return false
		}
		*p = &n
		return true
	}
	dots := r.ledColorDots()
	for i, it := range r.pic.Items {
		if it == nil || slices.Contains(dots, i) {
			continue
		}
		c := *it
		a, b, d := recolor(&c.Ink), recolor(&c.Fill), recolor(&c.Border)
		g, h, k := recolor(&c.TextGlow), recolor(&c.Glow), recolor(&c.Rim)
		if a || b || d || g || h || k {
			r.setItem(i, &c)
		}
	}
	for k, i := range dots {
		r.ledColorDotShow(i, k < len(attractor.LEDColors) && attractor.LEDColors[k].Name == want.Name)
	}
	for id := range r.reads {
		r.displayLight(&r.ctls[r.byID[id]])
	}
}

// ledColorDots are the items of the colors round the knob of the LED color, in the
// table's order. Each is in its own color, whatever the readouts are in.
func (r *Rack) ledColorDots() (out []int) {
	box, ok := r.pic.Ctls["led-color"]
	if !ok {
		return nil
	}
	for i, it := range r.pic.Items {
		if it != nil && it.Round != 0 && it.Fill != nil && it.W < ledColorDotUnder && strings.Contains(it.Title, " — ") && !it.Pointer() && inside(it, box) {
			out = append(out, i)
		}
	}
	return out
}

// ledColorDotUnder is what a dot is narrower than, and ledColorDotRing how wide the ring
// round the chosen one is (panel.css .dot-active), in the picture's pixels.
const (
	ledColorDotUnder = 12
	ledColorDotRing  = 1.5
)

// ledColorDotShow has the dot of item i in a white ring, or in none.
func (r *Rack) ledColorDotShow(i int, chosen bool) {
	it := r.pic.Items[i]
	if (it.Border != nil) == chosen {
		return
	}
	c, by := *it, float64(ledColorDotRing)
	if c.Border = nil; chosen {
		white := 0xffffff
		c.Border = &white
	} else {
		by = -by
	}
	c.X, c.Y, c.W, c.H = c.X-by, c.Y-by, c.W+2*by, c.H+2*by
	r.setItem(i, &c)
}
