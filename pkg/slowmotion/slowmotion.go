// Package slowmotion looks at every frame of a short moment, for an agent that
// can see still pictures only: it measures each frame, says in plain words what
// a person watching would have noticed between them (Critic), and picks the
// frames that show it (Choose).
//
// A frame is packed RGB, three bytes a pixel, row by row.
package slowmotion

import (
	"math"
	"sort"

	"github.com/0magnet/chaosrack/pkg/picturemeasure"
)

// Frame is one frame as it was drawn.
type Frame struct {
	Px   []byte
	W, H int
	// At is when it was drawn, in seconds from the moment's start.
	At float64
	// LevelDB is the sound's level then.
	LevelDB float64
	// Camera is how large the view shows a figure of size 1, by the rack's own
	// camera and framing, whatever is drawn. 0 is not known.
	Camera float64
}

// Measured is a frame's numbers. Every length is a share of the picture.
type Measured struct {
	At, LevelDB, Camera float64
	// Lit is the share of the picture that is lit, and White the share burnt
	// to white.
	Lit, White float64
	// Bright is the mean brightness, 0 to 1.
	Bright float64
	// X and Y are the middle of the light from the left and the top, and W and
	// H the size of the lit part, but for its outermost hundredth on each side.
	X, Y, W, H float64
	// Change is how much the picture changed since the frame before, the mean
	// difference in brightness, and Change2 since the one before that.
	Change, Change2 float64
	// Missed is how many of the display's frames went by without one drawn.
	Missed int
}

// missedFrom is how many display intervals a frame may take before one of them
// counts as missed: halfway to two, so jitter in the clock is not a miss.
const missedFrom = 1.5

// Measure is every frame's numbers. live is that they were drawn against a
// display, whose missed frames are counted.
func Measure(frames []Frame, live bool) []Measured {
	out := make([]Measured, len(frames))
	var last, last2 []byte
	for i, f := range frames {
		pm := picturemeasure.Of(f.Px, f.W, f.H, last)
		m := Measured{At: f.At, LevelDB: f.LevelDB, Camera: f.Camera, Lit: pm.Lit, White: pm.Clipped, X: pm.X, Y: pm.Y, Change: pm.Change}
		m.Bright, m.Change2 = brightness(f.Px, last2)
		m.W, m.H = litSize(f)
		out[i] = m
		last, last2 = f.Px, last
	}
	if !live {
		return out
	}
	if usual := Interval(out); usual > 0 {
		for i := 1; i < len(out); i++ {
			if took := (out[i].At - out[i-1].At) / usual; took >= missedFrom {
				out[i].Missed = int(math.Round(took)) - 1
			}
		}
	}
	return out
}

// Interval is the usual time from a frame to the next, in seconds.
func Interval(ms []Measured) float64 {
	var took []float64
	for i := 1; i < len(ms); i++ {
		took = append(took, ms[i].At-ms[i-1].At)
	}
	return median(took)
}

func luma(px []byte, i int) float64 {
	return 0.299*float64(px[i]) + 0.587*float64(px[i+1]) + 0.114*float64(px[i+2])
}

// brightness is px's mean brightness and how far it differs from was, if they
// are of one size.
func brightness(px, was []byte) (bright, change float64) {
	if len(px) < 3 {
		return 0, 0
	}
	for i := 0; i+2 < len(px); i += 3 {
		y := luma(px, i)
		bright += y
		if len(was) == len(px) {
			change += math.Abs(y - luma(was, i))
		}
	}
	n := float64(len(px)/3) * 255
	return bright / n, change / n
}

// litTrim is the share of the lit pixels left out at each side, so a stray one
// is not the figure's size.
const litTrim = 0.01

// litSize is the lit part's width and height.
func litSize(f Frame) (w, h float64) {
	if f.W <= 0 || f.H <= 0 || len(f.Px) < 3*f.W*f.H {
		return 0, 0
	}
	cols, rows, n := make([]int, f.W), make([]int, f.H), 0
	for i := range f.W * f.H {
		if luma(f.Px, 3*i) > picturemeasure.LitLevel {
			cols[i%f.W]++
			rows[i/f.W]++
			n++
		}
	}
	if n == 0 {
		return 0, 0
	}
	reach := func(count []int) float64 {
		least := int(litTrim * float64(n))
		lo, hi := 0, len(count)-1
		for sum := count[lo]; sum <= least && lo < hi; sum += count[lo] {
			lo++
		}
		for sum := count[hi]; sum <= least && hi > lo; sum += count[hi] {
			hi--
		}
		return float64(hi-lo+1) / float64(len(count))
	}
	return reach(cols), reach(rows)
}

func median(v []float64) float64 {
	if len(v) == 0 {
		return 0
	}
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	return s[len(s)/2]
}

// Choose is which most frames of ms show the moment best, in order: those a
// finding is about, the largest changes with the frame before each, and others
// spread evenly, at least half of them.
func Choose(ms []Measured, found []Finding, most int) []int {
	n := len(ms)
	if n <= most {
		all := make([]int, n)
		for i := range all {
			all[i] = i
		}
		return all
	}
	kept := map[int]bool{0: true, n - 1: true}
	add := func(i, room int) {
		if i >= 0 && i < n && len(kept) < room {
			kept[i] = true
		}
	}
	half := most / 2
	for _, f := range found {
		if len(f.frames) == 0 {
			continue
		}
		first, last := f.frames[0], f.frames[len(f.frames)-1]
		for _, i := range []int{first - 1, first, last, last + 1} {
			add(i, half)
		}
	}
	order := make([]int, 0, n)
	for i := 1; i < n; i++ {
		if ms[i].Change > 0 {
			order = append(order, i)
		}
	}
	// A picture that is lively throughout is not telling: what changes the
	// most is how much it changes.
	rise := func(i int) float64 { return math.Abs(ms[i].Change - ms[i-1].Change) }
	sort.SliceStable(order, func(a, b int) bool { return rise(order[a]) > rise(order[b]) })
	apart := n / most
	for _, i := range order {
		// Changes near each other are shown once, by the largest.
		near := false
		for k := i - apart; k <= i+apart; k++ {
			near = near || kept[k]
		}
		if near {
			continue
		}
		add(i-1, half)
		add(i, half)
	}
	for len(kept) < most {
		// The middle of the longest stretch with none shown.
		at, length, last := -1, 1, 0
		for i := 1; i < n; i++ {
			if kept[i] {
				if i-last > length {
					at, length = (i+last)/2, i-last
				}
				last = i
			}
		}
		if at < 0 {
			break
		}
		kept[at] = true
	}
	out := make([]int, 0, len(kept))
	for i := range kept {
		out = append(out, i)
	}
	sort.Ints(out)
	return out
}
