package rackhost

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// A knob's LED ring, lit as the page lights it: a bank position's encoder,
// a selector's dot and a generator's FREQ, whose laps are colors. The
// catalog marks each LED with its place round the ring and how the ring
// lights (attractor.RingSpec), and turning the knob relights them.

// ledRing is a control's ring: its LEDs' items, in order round it, and how
// it lights.
type ledRing struct {
	leds []int
	spec attractor.RingSpec
	// dormant is a ring the page keeps dark, its cell out of play
	// (pkg/attractor homedmods_js.go cell-off, dormant): see ringDormant.
	dormant bool
}

// findRing is the LED ring among items lo to hi in a control's box: of LEDs
// marked with the same place, the one nearest the box's middle, since a box
// can hold a neighbor's ring as well.
func (r *Rack) findRing(box [4]float64, lo, hi int) (ledRing, bool) {
	return ringAmong(r.pic.Items, box, r.partsIn(box, lo, hi))
}

// ringAmong is findRing among the items numbered so.
func ringAmong(items []*rackpic.Item, box [4]float64, among []int) (ledRing, bool) {
	mx, my := box[0]+box[2]/2, box[1]+box[3]/2
	type led struct {
		item int
		dist float64
	}
	at := map[int]led{}
	var spec attractor.RingSpec
	for _, i := range among {
		it := items[i]
		if it == nil || !strings.HasPrefix(it.Mark, "ring ") || !inside(it, box) {
			continue
		}
		f := strings.SplitN(it.Mark, " ", 3)
		if len(f) != 3 {
			continue
		}
		n, err := strconv.Atoi(f[1])
		s, ok := attractor.ParseRing(f[2])
		if err != nil || !ok {
			continue
		}
		d := math.Hypot(it.X+it.W/2-mx, it.Y+it.H/2-my)
		if old, has := at[n]; !has || d < old.dist {
			at[n], spec = led{i, d}, s
		}
	}
	if len(at) == 0 {
		return ledRing{}, false
	}
	places := make([]int, 0, len(at))
	for n := range at {
		places = append(places, n)
	}
	slices.Sort(places)
	rg := ledRing{spec: spec, leds: make([]int, places[len(places)-1]+1)}
	for i := range rg.leds {
		rg.leds[i] = -1
	}
	for n, l := range at {
		rg.leds[n] = l.item
	}
	return rg, true
}

// paintRing lights c's ring for its value, in the LED color chosen.
func (r *Rack) paintRing(rg ledRing, c *racktui.Control) {
	v, count := 0.0, 0
	if c.IsSelect {
		at, n := r.ringPlace(c, c.Value)
		v, count = float64(at), n
	} else {
		f, err := strconv.ParseFloat(c.Value, 64)
		if err != nil {
			return
		}
		v = f
	}
	base := r.ledColorIndex()
	dark := hexColor(attractor.LEDColors[base].BG)
	lights := rg.spec.Lights(v, count, len(rg.leds), base)
	dormant := rg.dormant
	if light, changes := r.cellLight(c.ID); changes {
		dormant = light < 1
	}
	if dormant {
		for i := range lights {
			lights[i] = -1
		}
	}
	rim := hexColor(attractor.LEDColors[base].BD)
	for i, col := range lights {
		item := rg.leds[i]
		if item < 0 {
			continue
		}
		it := *r.pic.Items[item]
		ledLight(&it, col, dark, rim)
		if old := r.pic.Items[item]; eqInt(old.Fill, it.Fill) && eqInt(old.Glow, it.Glow) && eqInt(old.Rim, it.Rim) {
			continue
		}
		r.pic.Gen++
		r.pic.Items[item] = &it
		r.changed[item] = r.pic.Gen
	}
}

// ledLight sets a ring's LED as the page styles it (panel.css .vdial-tick):
// lit in LED color col with its glow round it, or dark, a rim inside its
// edge, for col -1. The glow is blurred as far as the LED is wide and the
// rim is a quarter of that (4px, 0 0 4px and inset 0 0 0 1px), where the
// catalog caught the LED in the other state.
func ledLight(it *rackpic.Item, col, dark, rim int) {
	if col < 0 {
		it.Fill, it.Glow, it.GlowBlur = &dark, nil, 0
		it.Rim = &rim
		if it.RimWidth <= 0 {
			it.RimWidth = min(it.W, it.H) / 4
		}
		return
	}
	fill, glow := hexColor(attractor.LEDColors[col].Col), hexColor(attractor.LEDColors[col].Glow)
	it.Fill, it.Rim = &fill, nil
	it.Glow = &glow
	if it.GlowBlur <= 0 {
		it.GlowBlur = min(it.W, it.H)
	}
}

// paintRings relights every ring: when the LED color changes, which the
// laps count from, and once a bank is put up.
func (r *Rack) paintRings() {
	for id, rg := range r.rings {
		if i, ok := r.byID[id]; ok {
			r.paintRing(rg, &r.ctls[i])
		}
	}
}

// ledColorIndex is where the Style knob's LED color is in the table.
func (r *Rack) ledColorIndex() int { return attractor.LEDColorIndex(r.value("led-color")) }

// ringDormant reports whether the page drew rg dark although control c's
// value, as the catalog caught it, lights some of it: the page keeps a cell
// out of play dark whatever its knob says.
func (r *Rack) ringDormant(rg ledRing, c *racktui.Control, value string) bool {
	v, count := 0.0, 0
	if c.IsSelect {
		at, n := r.ringPlace(c, value)
		v, count = float64(at), n
	} else {
		f, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return false
		}
		v = f
	}
	lit := false
	for _, col := range rg.spec.Lights(v, count, len(rg.leds), r.ledColorIndex()) {
		lit = lit || col >= 0
	}
	if !lit {
		return false
	}
	dark := map[int]bool{}
	for _, c := range attractor.LEDColors {
		dark[hexColor(c.BG)] = true
	}
	for _, item := range rg.leds {
		if item >= 0 {
			if f := r.pic.Items[item].Fill; f == nil || !dark[*f] {
				return false
			}
		}
	}
	return true
}
