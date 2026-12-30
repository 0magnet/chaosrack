//go:build js && wasm && !canvasonly

package basin

import (
	"math"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/cardwork"
	"github.com/0magnet/chaosrack/pkg/fieldcode"
)

// Card runs the points of maps on the graphics card, some in every frame.
type Card struct {
	*cardwork.Card
	boxes js.Value
	at    map[*Chart]int // how many runs of each it is at
	job   *planeJob      // the Knob Map's
	codes []*fieldcode.Code
}

const (
	// CardSide is how many points across a map is in the end where a card
	// makes it, and cardFirst how many are run at once to begin with.
	CardSide  = 512
	cardFirst = 64
	// cardAhead is how many runs of a map it may be given before the first is back.
	cardAhead = 2
)

// Ready reports whether there is a card for it, and makes it ready.
func (d *Card) Ready() bool {
	if d.Card == nil {
		d.Card = &cardwork.Card{}
	}
	if d.boxes.Truthy() || !d.Card.Ready() {
		return d.Card.Ready()
	}
	gl := d.GL
	d.at = map[*Chart]int{}
	d.boxes = gl.Call("createTexture")
	at := gl.Get("TEXTURE_3D")
	gl.Call("bindTexture", at, d.boxes)
	gl.Call("texParameteri", at, gl.Get("TEXTURE_MIN_FILTER"), gl.Get("NEAREST"))
	gl.Call("texParameteri", at, gl.Get("TEXTURE_MAG_FILTER"), gl.Get("NEAREST"))
	gl.Call("texStorage3D", at, 1, gl.Get("R8UI"), boxesAcross, boxesAcross, boxesAcross*cardSets)
	return true
}

// Settle is an Explorer's Settler: it takes back what the card has done, and
// gives it more of c.
func (d *Card) Settle(c *Chart) bool {
	if !d.Ready() || !d.Frame() {
		return false
	}
	if c.View.Of != nil {
		return d.planeSettle(c)
	}
	if c.Finished() || c.left == 0 || d.at[c] >= cardAhead {
		return true
	}
	system := SystemOf(c.View)
	law := d.Program("basin "+system.Name, func() string { return cardProgram(system) })
	if law == nil || !c.Known.fits() {
		return false
	}
	if !d.Spare() {
		return true
	}
	if !c.Begun() && c.next == 0 {
		first := cardFirst
		for first > c.Side && first*first > 2*law.Points() {
			first /= 2
		}
		c.round(first)
	}
	want := law.Points()
	if want < c.left && c.Begun() {
		want = max(want/c.Side, 1) * c.Side
	} else if !c.Begun() {
		want = c.left // a whole map, however coarse, at once
	}
	d.give(c, law, c.Next(min(want, cardwork.Most)))
	return true
}

// fits reports whether there is room on a card for all the ends.
func (e *Ends) fits() bool {
	places, sets := 0, 0
	for _, end := range e.List {
		if end.Kind == EndSet {
			sets++
		} else {
			places += len(end.Places)
		}
	}
	return places <= cardPlaces && sets <= cardSets
}

// give has the card run s of c.
func (d *Card) give(c *Chart, law *cardwork.Program, s Span) {
	gl, known, system := d.GL, c.Known, SystemOf(c.View)
	d.Use(law)
	set := func(name, kind string, v ...float64) { d.Set(law, name, kind, v...) }
	slice := system.Slice.At(c.View.Slice)
	a, b := system.A.At(c.View.A), system.B.At(c.View.B)
	midX, midY := c.View.Place(0, 0)
	set("view", "uniform3fv", midX, midY, system.Half*math.Pow(2, -c.View.Zoom))
	set("slice", "uniform1fv", slice)
	set("from", "uniform1fv", system.From)
	set("k", "uniform2fv", a, b)
	gl.Call("uniform1i", d.At(law, "ticks"), system.Ticks)
	set("unit", "uniform4fv", known.unit[:]...)
	set("far", "uniform1fv", min(system.Far*system.Far, 1e37))
	var place, near, low, per, ends []float64
	for i, end := range known.List {
		if end.Kind != EndSet {
			for _, p := range end.Places {
				place, near = append(place, p[:]...), append(near, 1/end.near, float64(i))
			}
			continue
		}
		gl.Call("bindTexture", gl.Get("TEXTURE_3D"), d.boxes)
		gl.Call("pixelStorei", gl.Get("UNPACK_ALIGNMENT"), 1)
		filled := js.Global().Get("Uint8Array").New(boxesAcross * boxesAcross * boxesAcross)
		js.CopyBytesToJS(filled, end.boxes.texels())
		gl.Call("texSubImage3D", gl.Get("TEXTURE_3D"), 0, 0, 0, boxesAcross*len(ends), boxesAcross, boxesAcross, boxesAcross,
			gl.Get("RED_INTEGER"), gl.Get("UNSIGNED_BYTE"), filled)
		low, per, ends = append(low, end.boxes.low[:3]...), append(per, end.boxes.per[:3]...), append(ends, float64(i))
	}
	gl.Call("uniform1i", d.At(law, "places"), len(place)/4)
	set("place", "uniform4fv", place...)
	set("near", "uniform2fv", near...)
	gl.Call("uniform1i", d.At(law, "sets"), len(ends))
	set("low", "uniform3fv", low...)
	set("per", "uniform3fv", per...)
	set("setEnd", "uniform1fv", ends...)
	gl.Call("uniform1i", d.At(law, "boxes"), 0)
	if driven, ok := known.law.(*duffing); ok {
		set("drive", "uniform1fv", driven.push[:]...)
	}
	d.at[c]++
	back := func() {
		d.at[c]--
		if d.at[c] <= 0 {
			delete(d.at, c)
		}
	}
	d.Run(law, c.Side, s.From, s.Count, func(got []byte) {
		back()
		ends, ticks := make([]uint8, s.Count), make([]float32, s.Count)
		long := float32(system.Ticks) / 65535
		for i := range ends {
			ends[i] = got[4*i]
			ticks[i] = long * (256*float32(got[4*i+1]) + float32(got[4*i+2]))
		}
		c.Put(s, ends, ticks)
	}, func() {
		back()
		c.round(s.Side)
	})
}

// texels are b as a texture has them, a byte a box.
func (b *boxes) texels() []byte {
	out := make([]byte, boxesAcross*boxesAcross*boxesAcross)
	for x := range b.across[0] {
		for y := range b.across[1] {
			for z := range b.across[2] {
				i := (x*b.across[1]+y)*b.across[2] + z
				if b.marked[i/64]&(1<<(i%64)) != 0 {
					out[(z*boxesAcross+y)*boxesAcross+x] = 1
				}
			}
		}
	}
	return out
}
