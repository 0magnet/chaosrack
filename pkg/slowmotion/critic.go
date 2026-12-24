package slowmotion

import (
	"fmt"
	"math"
)

// The kinds of finding.
const (
	KindZoom     = "zoom"      // the view closed in or stood back by itself
	KindStepBack = "step_back" // the view stood back in one step, once
	KindJump     = "jump"      // the figure was elsewhere in the next frame
	KindBlank    = "blank"     // nothing was lit for a while
	KindWhite    = "white"     // the picture was burnt out
	KindFlicker  = "flicker"   // two pictures took turns
	KindMissed   = "missed"    // the display went without a new frame
	KindRepeated = "repeated"  // a moving picture was drawn twice
	KindTrail    = "trail"     // the picture came after its sound
)

// Finding is something a person watching would have noticed, from one time to
// another in milliseconds.
type Finding struct {
	Kind   string  `json:"kind"`
	FromMS float64 `json:"from_ms"`
	ToMS   float64 `json:"to_ms"`
	// By is how many times as large a zoom shows everything, how far a jump
	// went as a share of the picture, and how many frames the others are.
	By     float64 `json:"by"`
	Said   string  `json:"-"`
	frames []int   // the frames it is about
}

// Told is what is known of the moment beside its frames, every time in seconds
// from its start.
type Told struct {
	// Sized is when a control was turned that sizes the figure or the view.
	Sized []float64
	// Struck is when something else happened that may change the picture at
	// once: a note, or any control turned.
	Struck []float64
	// SoundFrom is when the sound began after a silence, or below 0 for a
	// moment whose sound did not.
	SoundFrom float64
}

// The thresholds.
const (
	// zoomLeast is the least change of the view's scale that is said: people
	// tell two lengths apart from about 2 to 3 percent side by side, and less
	// well over time.
	zoomLeast = 1.05
	// zoomRest is how long, in seconds, the view may rest within one zoom.
	zoomRest = 0.25
	// stepFrames is how many frames a single step may take.
	stepFrames = 2
	// causeBefore is how long after a cause, in seconds, a change is put down
	// to it: a few frames, and the sound's own way to the picture.
	causeBefore = 0.15
	// sizedBefore is the same for a control that sizes the view, which some
	// views follow slowly.
	sizedBefore = 0.6

	// jumpLeast is the least way the light's middle moves in a jump, or the
	// least the figure's size changes by, as a share of the picture.
	jumpLeast = 0.08
	// jumpTimes is how many times the usual change near it a jump is, so a
	// picture that is always lively has none.
	jumpTimes = 5
	// jumpNear is how many frames each side say what is usual.
	jumpNear = 8

	// blankMost is the share of the picture lit in one that is blank: a
	// handful of pixels, less than the finest line across it.
	blankMost = 0.0003
	// litLeast is the share lit in one that is not.
	litLeast = 0.002
	// whiteLeast is the share burnt to white in one that is white.
	whiteLeast = 0.5

	// flickerFrames is how many frames in a row take turns in a flicker. A
	// random brightness goes up and down by turns too, but it does not come
	// back to the same picture.
	flickerFrames = 8
	// flickerLeast is the least difference in brightness, a share of the mean,
	// that is seen when the display alternates.
	flickerLeast = 0.05
	// flickerRest is how long, in seconds, a flicker may rest within it.
	flickerRest = 0.1
	// flickerBack is how much nearer the picture is to the one before last
	// than to the last.
	flickerBack = 0.4

	// movesLeast is the change of a picture that moves.
	movesLeast = 0.0005

	// goneDB is how far under its loudest, in dB, a sound no longer keeps its
	// figure in sight.
	goneDB = 30
	// stirsLeast is the change of a picture that was still and is not: a few
	// pixels of a fine trace.
	stirsLeast = 0.00003
	// stirsFrames is how many frames show whether it goes on.
	stirsFrames = 10
	// trailMost is how long after a sound, in seconds, a picture is still put
	// down to it.
	trailMost = 1.0
	// trailLeast is how late in seconds a picture may be to its sound: from 90
	// ms on people object to it (ITU-R BT.1359-1).
	trailLeast = 0.09
)

func ms(sec float64) float64 { return math.Round(sec * 1000) }

func after(times []float64, from, to, within float64) bool {
	for _, t := range times {
		if t >= from-within && t <= to+1e-6 {
			return true
		}
	}
	return false
}

// Critic is what a person watching the frames would have noticed.
func Critic(m []Measured, t Told) []Finding {
	var out []Finding
	out = append(out, zooms(m, t)...)
	out = append(out, jumps(m, t)...)
	out = append(out, gaps(m)...)
	out = append(out, flickers(m)...)
	out = append(out, paced(m)...)
	if late, ok := Trail(m, t); ok && late >= trailLeast {
		i := 0
		for i < len(m)-1 && m[i].At < t.SoundFrom+late-1e-9 {
			i++
		}
		out = append(out, Finding{Kind: KindTrail, By: math.Round(late / max(Interval(m), 1e-3)), FromMS: ms(t.SoundFrom), ToMS: ms(t.SoundFrom + late), frames: []int{i},
			Said: fmt.Sprintf("the picture trails the sound by %.0f ms: the sound begins at %.0f ms and the picture first moves at %.0f ms", ms(late), ms(t.SoundFrom), ms(t.SoundFrom+late))})
	}
	return out
}

// zooms are the changes of the camera that no control accounts for.
func zooms(m []Measured, t Told) []Finding {
	var out []Finding
	least := math.Log(zoomLeast)
	for i := 1; i < len(m); {
		way := func(k int) float64 {
			if m[k].Camera <= 0 || m[k-1].Camera <= 0 {
				return 0
			}
			d := math.Log(m[k].Camera / m[k-1].Camera)
			if math.Abs(d) < 1e-4 {
				return 0
			}
			return d
		}
		d := way(i)
		if d == 0 {
			i++
			continue
		}
		from, to, sum := i, i, d
		for k := i + 1; k < len(m); k++ {
			e := way(k)
			if e*d < 0 || e == 0 && m[k].At-m[to].At > zoomRest {
				break
			}
			if e != 0 {
				to, sum = k, sum+e
			}
		}
		i = to + 1
		if math.Abs(sum) < least || after(t.Sized, m[from-1].At, m[to].At, sizedBefore) {
			continue
		}
		a, b := m[from-1], m[to]
		f := Finding{Kind: KindZoom, By: math.Exp(sum), FromMS: ms(a.At), ToMS: ms(b.At), frames: []int{from, to}}
		how := "closed in"
		if sum < 0 {
			how = "stood back"
			if to-from < stepFrames {
				f.Kind = KindStepBack
			}
		}
		f.Said = fmt.Sprintf("the view %s, to show everything %.2f times as large, from %.0f to %.0f ms while no Zoom, GAIN or model knob was turned; the sound went from %.0f to %.0f dB, and the lit part from %s to %s of the picture",
			how, math.Exp(sum), f.FromMS, f.ToMS, a.LevelDB, b.LevelDB, sizeSaid(a), sizeSaid(b))
		out = append(out, f)
	}
	// Steps back alone are a view giving a figure room. With any other change
	// they are a view that follows something.
	steps := 0
	for _, f := range out {
		if f.Kind == KindStepBack {
			steps++
		}
	}
	for i := range out {
		if len(out) > steps {
			out[i].Kind = KindZoom
		} else {
			out[i].Said += "; it did so in one step, as an opening view may to give a figure room"
		}
	}
	return out
}

func sizeSaid(m Measured) string { return fmt.Sprintf("%.0f%% by %.0f%%", 100*m.W, 100*m.H) }

// jumps are the frames in which the figure is elsewhere at once, with no note,
// control or camera to account for it.
func jumps(m []Measured, t Told) []Finding {
	var out []Finding
	moved := make([]float64, len(m))
	for i := 1; i < len(m); i++ {
		moved[i] = max(math.Hypot(m[i].X-m[i-1].X, m[i].Y-m[i-1].Y), math.Abs(m[i].W-m[i-1].W), math.Abs(m[i].H-m[i-1].H))
	}
	for i := 1; i < len(m); i++ {
		if moved[i] < jumpLeast || min(m[i].Lit, m[i-1].Lit) < litLeast || max(m[i].White, m[i-1].White) >= whiteLeast || m[i].Missed > 0 {
			continue
		}
		var near, change []float64
		for k := max(1, i-jumpNear); k <= min(len(m)-1, i+jumpNear); k++ {
			if k != i {
				near, change = append(near, moved[k]), append(change, m[k].Change)
			}
		}
		if len(near) < jumpNear || moved[i] < jumpTimes*median(near) || m[i].Change < jumpTimes*median(change) {
			continue
		}
		if after(t.Struck, m[i-1].At, m[i].At, causeBefore) || math.Abs(m[i].LevelDB-m[i-1].LevelDB) > 6 {
			continue
		}
		if m[i].Camera > 0 && m[i-1].Camera > 0 && math.Abs(math.Log(m[i].Camera/m[i-1].Camera)) >= math.Log(zoomLeast) {
			continue // a zoom, which is said as one
		}
		out = append(out, Finding{Kind: KindJump, By: moved[i], FromMS: ms(m[i-1].At), ToMS: ms(m[i].At), frames: []int{i},
			Said: fmt.Sprintf("the figure jumped at %.0f ms, with no note or control to account for it: its middle went from %.2f, %.2f to %.2f, %.2f and its size from %s to %s in one frame",
				ms(m[i].At), m[i-1].X, m[i-1].Y, m[i].X, m[i].Y, sizeSaid(m[i-1]), sizeSaid(m[i]))})
	}
	return out
}

// gaps are the stretches in which the picture was blank or burnt out, after it
// was not and before it was not again or the moment ended.
func gaps(m []Measured) []Finding {
	var out []Finding
	runs := func(kind string, in, not func(Measured) bool, said func(a, b, n int) (string, bool)) {
		seen := false
		for i := 0; i < len(m); i++ {
			if !in(m[i]) {
				seen = seen || not(m[i])
				continue
			}
			from := i
			for i+1 < len(m) && in(m[i+1]) {
				i++
			}
			if !seen {
				continue
			}
			if s, ok := said(from, i, i-from+1); ok {
				out = append(out, Finding{Kind: kind, By: float64(i - from + 1), FromMS: ms(m[from].At), ToMS: ms(m[i].At), Said: s, frames: []int{from, i}})
			}
		}
	}
	runs(KindBlank, func(x Measured) bool { return x.Lit <= blankMost }, func(x Measured) bool { return x.Lit >= litLeast },
		func(a, b, n int) (string, bool) {
			// A figure drawn from a sound goes with it.
			loudest := -120.0
			for _, x := range m[:a] {
				loudest = max(loudest, x.LevelDB)
			}
			if loudest > goneDB-100 && m[a].LevelDB <= loudest-goneDB {
				return "", false
			}
			return fmt.Sprintf("the picture went blank for %d frames, from %.0f to %.0f ms, with the sound at %.0f dB", n, ms(m[a].At), ms(m[b].At), m[a].LevelDB), true
		})
	runs(KindWhite, func(x Measured) bool { return x.White >= whiteLeast }, func(x Measured) bool { return x.White < whiteLeast/2 },
		func(a, b, n int) (string, bool) {
			return fmt.Sprintf("the picture went white for %d frames, from %.0f to %.0f ms: %.0f%% of it is burnt out", n, ms(m[a].At), ms(m[b].At), 100*m[a].White), true
		})
	return out
}

// flickers are the stretches in which two pictures of different brightness
// take turns.
func flickers(m []Measured) []Finding {
	var out []Finding
	turns := func(i int) bool {
		d, e := m[i].Bright-m[i-1].Bright, m[i-1].Bright-m[i-2].Bright
		mean := (m[i].Bright + m[i-1].Bright) / 2
		return d*e < 0 && math.Abs(d) >= flickerLeast*mean && math.Abs(e) >= flickerLeast*mean &&
			m[i].Change > movesLeast && m[i].Change2 < flickerBack*m[i].Change
	}
	for i := 2; i < len(m); i++ {
		if !turns(i) {
			continue
		}
		from := i
		for i+1 < len(m) && turns(i+1) {
			i++
		}
		if n := i - from + 3; n >= flickerFrames {
			// Two stretches a moment apart are one flicker.
			if k := len(out) - 1; k >= 0 && ms(m[from-2].At)-out[k].ToMS <= flickerRest*1000 {
				from = out[k].frames[0] + 1
				n = i - from + 3
				out = out[:k]
			}
			a, b := m[i-1].Bright, m[i].Bright
			out = append(out, Finding{Kind: KindFlicker, By: float64(n), FromMS: ms(m[from-2].At), ToMS: ms(m[i].At), frames: []int{from - 1, from},
				Said: fmt.Sprintf("the picture flickered from %.0f to %.0f ms: %d frames took turns between two pictures, one %.2f times as bright as the other", ms(m[from-2].At), ms(m[i].At), n, max(a, b)/max(min(a, b), 1e-6))})
		}
	}
	return out
}

// paced are the frames missed, and those that a moving picture was drawn twice
// for.
func paced(m []Measured) []Finding {
	var out []Finding
	missed, at, worst := 0, []int{}, 0
	for i := range m {
		if m[i].Missed > 0 {
			missed += m[i].Missed
			at = append(at, i)
			if m[i].Missed > m[worst].Missed {
				worst = i
			}
		}
	}
	if missed > 0 {
		out = append(out, Finding{Kind: KindMissed, By: float64(missed), FromMS: ms(m[at[0]].At), ToMS: ms(m[at[len(at)-1]].At), frames: []int{worst},
			Said: fmt.Sprintf("%d of the display's frames were missed, in %d places; the longest wait was %.0f ms, before the frame at %.0f ms", missed, len(at), ms(m[worst].At-m[worst-1].At), ms(m[worst].At))})
	}
	var twice []int
	moving := 0
	for i := 1; i+1 < len(m); i++ {
		if m[i].Change > movesLeast {
			moving++
		}
		if m[i].Change == 0 && m[i-1].Change > movesLeast && m[i+1].Change > movesLeast {
			twice = append(twice, i)
		}
	}
	// A picture that moves on every second or third frame by design is no
	// fault, and is most of the frames.
	if n := len(twice); n > 0 && n <= moving/3 {
		out = append(out, Finding{Kind: KindRepeated, By: float64(n), FromMS: ms(m[twice[0]].At), ToMS: ms(m[twice[n-1]].At), frames: twice[:1],
			Said: fmt.Sprintf("%d frames show the picture of the frame before while it moves, the first at %.0f ms", n, ms(m[twice[0]].At))})
	}
	return out
}

// goesOn reports whether most of the frames change the picture.
func goesOn(m []Measured) bool {
	n := 0
	for _, x := range m {
		if x.Change > stirsLeast {
			n++
		}
	}
	return 2*n > len(m)
}

// Trail is how long after the sound began the picture first moved, in seconds.
// It is not known of a picture that moved already, or did not move at all.
func Trail(m []Measured, t Told) (late float64, ok bool) {
	if t.SoundFrom < 0 {
		return 0, false
	}
	usual, first := 0.0, -1
	for i := 1; i < len(m); i++ {
		if m[i].At <= t.SoundFrom {
			usual = max(usual, m[i].Change)
			continue
		}
		// A clear change is a move. A faint one is when it goes on.
		if c := m[i].Change; c > max(movesLeast, 3*usual) || c > max(stirsLeast, 3*usual) && goesOn(m[i:min(i+stirsFrames, len(m))]) {
			first = i
			break
		}
	}
	if first < 0 || usual > movesLeast || m[first].At-t.SoundFrom > trailMost {
		return 0, false
	}
	return m[first].At - t.SoundFrom, true
}
