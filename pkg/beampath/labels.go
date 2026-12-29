package beampath

import "math"

// View is the side a figure is seen from: the directions, in the figure's own
// frame and each 1 long, that lie across the picture, up it, and out of it
// toward the viewer. The beam writes in its plane, so that a name can be read
// whichever way the figure is turned.
type View struct {
	Across, Up, Toward Point
	// Eye is where the eye is in the axes and the sizes of the figure, or the
	// middle for one very far off.
	Eye Point
}

// ViewFront is a figure that is not turned.
var ViewFront = View{Across: Point{1}, Up: Point{0, 1}, Toward: Point{0, 0, 1}}

// or is v, or ViewFront if v has not been set.
func (v View) or() View {
	if v.Across == (Point{}) {
		return ViewFront
	}
	return v
}

// Seen is where a place is in the picture.
func (v View) Seen(p Point) (x, y float64) {
	v = v.or()
	return p[0]*v.Across[0] + p[1]*v.Across[1] + p[2]*v.Across[2], p[0]*v.Up[0] + p[1]*v.Up[1] + p[2]*v.Up[2]
}

// Moved is p moved x across the picture and y up it.
func (v View) Moved(p Point, x, y float64) Point {
	v = v.or()
	for i := range p {
		p[i] += x*v.Across[i] + y*v.Up[i]
	}
	return p
}

// Label is a name beside a place.
type Label struct {
	Text string
	At   Point
	Room float64 // how far the name keeps from At at least
	High float64
	Hue  float64
	// Light is how bright it is, and Must that it is written even where it
	// can not stand clear of the others.
	Light float64
	Must  bool
	// Outward has it stand on the side of At away from the figure's middle.
	Outward bool
}

// Labels writes names, none over another. It keeps each where it stood as long
// as there is room, so that they do not hop about as the figure turns.
type Labels struct {
	places  map[string]int
	written []labelBox
}

// labelSides are the ways a name may stand from its place, and labelRings how
// far out, in heights of its letters.
var (
	labelSides = [...][2]float64{{0, 1}, {0, -1}, {1, 0.3}, {-1, 0.3}, {0.8, 1}, {-0.8, 1}, {0.8, -1}, {-0.8, -1}}
	labelRings = [...]float64{0.25, 1.2, 2.4, 3.8, 5.4, 7.2, 9.2}
)

// labelBox is a rectangle in the picture: its middle and half its size.
type labelBox struct{ x, y, w, h float64 }

func (a labelBox) over(b labelBox, room float64) bool {
	return math.Abs(a.x-b.x) < a.w+b.w+2*room && math.Abs(a.y-b.y) < a.h+b.h+room
}

// Write puts the labels in path, the first ones first, in the picture seen
// from view of a figure that reaches so far.
func (l *Labels) Write(path *Path, view View, labels []Label, reach float64) {
	if l.places == nil {
		l.places = map[string]int{}
	}
	l.written = l.written[:0]
	stood := map[string]int{}
	for i, b := range labels {
		x, y := view.Seen(b.At)
		if b.Text == "" {
			continue // only a place for the others to keep clear of
		}
		// A little wider than the letters: the page draws what is near larger.
		w, h := TextWidth(b.Text, b.High)/2*1.15, b.High/2*1.15
		box := func(slot int) labelBox {
			side, out := labelSides[slot%len(labelSides)], b.Room+labelRings[slot/len(labelSides)]*b.High
			return labelBox{x + side[0]*(w+out), y + side[1]*(h+out), w, h}
		}
		cost := func(slot int, room float64) float64 {
			at := box(slot)
			if math.Abs(at.x)+at.w > reach*1.13 || math.Abs(at.y)+at.h > reach*1.13 {
				return 100
			}
			c := 0.0
			for _, o := range l.written {
				if at.over(o, room) {
					c += 10
				}
			}
			for k, o := range labels {
				ox, oy := view.Seen(o.At)
				if k != i && at.over(labelBox{ox, oy, o.Room, o.Room}, 0) {
					c++
				}
			}
			return c
		}
		best, least := -1, math.Inf(1)
		if slot, ok := l.places[b.Text]; ok && cost(slot, b.High*0.2) == 0 {
			best, least = slot, 0
		}
		for slot := 0; best < 0 || slot < len(labelSides)*len(labelRings) && least > 0; slot++ {
			c := cost(slot, b.High*0.35) + 0.01*float64(slot/len(labelSides))
			if side := labelSides[slot%len(labelSides)]; b.Outward {
				c += 0.004 * (1 - (side[0]*x+side[1]*y)/math.Max(math.Hypot(x, y)*math.Hypot(side[0], side[1]), 1e-6))
			}
			if c < least-1e-9 {
				best, least = slot, c
			}
			if least < 1 && (slot+1)%len(labelSides) == 0 {
				break // no use looking farther out
			}
		}
		if least >= 10 && !b.Must {
			continue
		}
		at := box(best)
		l.written = append(l.written, at)
		stood[b.Text] = best
		mid := view.Moved(b.At, at.x-x, at.y-y)
		if best >= 2*len(labelSides) { // a thread to a place farther off
			dx, dy := at.x-x, at.y-y
			whole := math.Hypot(dx, dy)
			from, to := b.Room/whole, 1-math.Min(at.w/math.Max(math.Abs(dx), 1e-9), at.h/math.Max(math.Abs(dy), 1e-9))
			path.Line(view.Moved(b.At, dx*from, dy*from), view.Moved(b.At, dx*to, dy*to), b.Hue, 0.5*min(b.Light, 1))
		}
		path.Text(b.Text, mid, view.or().Across, view.or().Up, b.High, b.Hue, b.Light)
	}
	l.places = stood
}

// TextWidth is how wide Text writes s, high tall.
func TextWidth(s string, high float64) float64 {
	return (float64(len([]rune(s))-1)*glyphStep + glyphWide) * high / glyphHigh
}
