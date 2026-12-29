// Package soundraster turns a sound into a raster the Rutt-Etra model can
// scan (pkg/videoin): each line is the wave of one moment, each held in step
// with the line before it, and the lines move up as new ones come in below.
package soundraster

import (
	"math"

	"github.com/0magnet/chaosrack/pkg/harmony"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// Aspect is the raster's width over its height.
const Aspect = 4.0 / 3

// Size is how large the raster is in the model's units: from -Size to Size
// up, where a picture of the camera's is from -1 to 1.
const Size = 3

const (
	columns     = 200
	ringSize    = 1 << 14 // samples: the longest window and the furthest search
	searchTime  = 0.016   // seconds back a line's start is looked for
	quietLevel  = 0.003   // the peak under which a wave is drawn smaller
	releaseTime = 0.5     // seconds the leveling takes to let go
	hearTime    = 0.12    // seconds a chord takes to be made out
	hueSilent   = 0.6     // the color before any note
	starvedMax  = 0.25    // seconds with no samples that count as silence
	edge        = 0.16    // the share of a line at each end that is eased flat
	lift        = 0.45    // how much of the push goes up the picture
	reach       = 1.5     // how far a full wave is pushed, for the camera's 1
	smoothTime  = 0.0005  // seconds either side a point of a line is a mean of
	rowsMax     = videoin.RuttEtraLinesMax + 2
)

// row is one moment: its wave, -1 to 1, and the lowest note of its chord, C at
// 0 and round to C at 1.
type row struct {
	wave [columns]float32
	hue  float32
}

// Raster is the lines and what it remembers of the sound.
type Raster struct {
	Window float64 // seconds of sound across a line
	Step   float64 // seconds from a line to the next

	ring    [ringSize]float32
	made    int
	rate    int
	due     int // samples until the next line
	rows    [rowsMax]row
	newest  int
	phase   float64 // how far the newest line has come in, in lines
	level   float64
	starved float64
	notes   *harmony.Listener
	hue     float32 // the last chord's
}

// New is a raster of silence.
func New() *Raster {
	r := &Raster{Window: 0.024, Step: 0.04, rate: 48000, notes: harmony.NewListener(), hue: hueSilent}
	for i := range r.rows {
		r.rows[i].hue = hueSilent
	}
	return r
}

// step is the samples from a line to the next.
func (r *Raster) step() int { return max(int(min(max(r.Step, 0.005), 1)*float64(r.rate)), 1) }

// Hear takes the next samples of the signal, rate a second.
func (r *Raster) Hear(x []float32, rate int) {
	if len(x) == 0 || rate <= 0 {
		return
	}
	r.starved, r.rate = 0, rate
	r.notes.Hear(x, rate)
	r.take(x)
}

func (r *Raster) take(x []float32) {
	r.due = min(r.due, r.step())
	for _, v := range x {
		if v != v {
			v = 0
		}
		r.ring[r.made%ringSize] = min(max(v, -8), 8)
		r.made++
		r.due--
		if r.due <= 0 {
			r.due = r.step()
			r.add()
		}
	}
}

// Advance moves the lines on dt seconds.
func (r *Raster) Advance(dt float64) {
	if dt <= 0 {
		return
	}
	dt = min(dt, 0.25)
	if r.notes.Advance(dt) && r.notes.Lowest >= 0 {
		r.hue = float32(r.notes.Lowest) / harmony.Classes
		// And the lines made while it was still being made out.
		for i := range int(hearTime/r.Step) + 1 {
			r.rows[(r.newest-min(i, rowsMax-1)+rowsMax)%rowsMax].hue = r.hue
		}
	}
	if r.starved += dt; r.starved > starvedMax {
		r.take(make([]float32, int(dt*float64(r.rate))))
	}
	// By the clock, and gently toward what the samples say: they come in
	// blocks, and the lines would move in jumps with them.
	step := float64(r.step()) / float64(r.rate)
	r.phase += dt / step
	heard := 1 - float64(r.due)/float64(r.step())
	r.phase += (heard - r.phase) * (1 - math.Exp(-dt/0.15))
	r.phase = min(max(r.phase, -1), 2)
}

// add makes the newest samples a line.
func (r *Raster) add() {
	n := int(min(max(r.Window, 0.002), 0.2) * float64(r.rate))
	back := r.start(n)
	r.newest = (r.newest + 1) % rowsMax
	to := &r.rows[r.newest]
	to.hue = r.hue
	peak, wide := 0.0, max(n/columns, int(smoothTime*float64(r.rate)))
	for c := range to.wave {
		// The samples about the column's, under a triangle: the strings'
		// brightest overtones would only be a roughness on the line.
		at, sum, weight := c*n/columns, 0.0, 0.0
		for i := -wide; i <= wide; i++ {
			w := float64(wide + 1 - max(i, -i))
			sum += w * float64(r.heard(max(back+n-1-at-i, 0)))
			weight += w
		}
		v := sum / weight
		to.wave[c] = float32(v)
		peak = max(peak, math.Abs(v))
	}
	if peak >= r.level {
		r.level = peak
	} else {
		r.level += (peak - r.level) * (1 - math.Exp(-r.Step/releaseTime))
	}
	gain := float32(1 / (r.level + quietLevel))
	for c := range to.wave {
		to.wave[c] *= gain * taper(float64(c)/(columns-1))
	}
	r.phase--
}

// heard is the sample i before the newest.
func (r *Raster) heard(i int) float32 {
	if i >= ringSize || i >= r.made {
		return 0
	}
	return r.ring[(r.made-1-i)%ringSize]
}

// taper eases a line flat at its ends, at u of the way along it.
func taper(u float64) float32 {
	d := min(u, 1-u) / edge
	if d >= 1 {
		return 1
	}
	return float32(0.5 - 0.5*math.Cos(math.Pi*d))
}

// start is how many samples back a line of n ends, so that it lies like the
// line before it.
func (r *Raster) start(n int) int {
	last := &r.rows[r.newest].wave
	most := min(int(searchTime*float64(r.rate)), ringSize-n-1)
	const looks = 50
	best, at := math.Inf(-1), 0
	try := func(back int) {
		dot, power := 0.0, 1e-9
		for k := range looks {
			c := k * columns / looks
			v := float64(r.heard(back + n - 1 - c*n/columns))
			dot += v * float64(last[c])
			power += v * v
		}
		if like := dot/math.Sqrt(power) - 1e-6*float64(back); like > best {
			best, at = like, back
		}
	}
	const hop = 6
	for back := 0; back <= most; back += hop {
		try(back)
	}
	for back, near := max(at-hop+1, 0), min(at+hop, most); back < near; back++ {
		try(back)
	}
	return at
}

// Scan is the raster as scan draws it, in dst, whose slices it reuses: the
// newest line lowest, half brightness where the sound is still.
func (r *Raster) Scan(scan videoin.RuttEtra, dst *videoin.RuttEtraLines) *videoin.RuttEtraLines {
	if dst == nil {
		dst = &videoin.RuttEtraLines{}
	}
	dst.Vertices, dst.Indices, dst.Colors = dst.Vertices[:0], dst.Indices[:0], dst.Colors[:0]
	dst.Ages, dst.Hues, dst.Places = dst.Ages[:0], dst.Hues[:0], dst.Places[:0]
	dst.Aspect = Aspect
	lines := min(max(scan.Lines, videoin.RuttEtraLinesMin), videoin.RuttEtraLinesMax)
	contrast := scan.Contrast
	if contrast <= 0 {
		contrast = 1
	}
	phase := min(max(r.phase, 0), 1)
	for li := range lines {
		from := &r.rows[(r.newest-li+rowsMax)%rowsMax]
		up := (float64(li) + phase) / float64(lines)
		y := float32(2*up - 1)
		// Out of nothing at the bottom, and into it at the top.
		ease := min((float64(li)+phase)/1.5, float64(lines)-float64(li)-phase, 1)
		if up > 0.8 {
			ease = min(ease, (1-up)/0.2)
		}
		color := hueColor(from.hue)
		joined := false
		for c, w := range from.wave {
			b := 0.5 + 0.5*0.85*w*float32(max(ease, 0))*contrast
			if b = min(max(b, 0), 1); b < scan.Threshold {
				joined = false
				continue
			}
			n, height := len(dst.Vertices)/3, b
			if scan.Rise != nil {
				at, place := scan.Rise(videoin.RuttEtraPoint{U: float32(c) / (columns - 1), V: 1 - float32(up), Bright: b, Hue: from.hue})
				height = 0.5 + (at-0.5)*float32(max(ease, 0))
				if scan.Placed {
					dst.Places = append(dst.Places, place)
				}
			}
			push := reach * (height - 0.5) * scan.Displace
			dst.Vertices = append(dst.Vertices, Size*(2*float32(c)/(columns-1)-1)*Aspect, Size*(y+lift*push), Size*push)
			dst.Colors = append(dst.Colors, color)
			dst.Ages = append(dst.Ages, float32(up))
			dst.Hues = append(dst.Hues, from.hue)
			if joined {
				dst.Indices = append(dst.Indices, uint16(n-1), uint16(n)) //nolint:gosec // at most RuttEtraLinesMax*columns points
			}
			joined = true
		}
	}
	return dst
}

// hueColor is a note's color, as the rainbow round the octave has it.
func hueColor(hue float32) [3]float32 {
	c := func(at float64) float32 {
		x := math.Mod(float64(hue)+at, 1)*6 - 3
		return float32(min(max(math.Abs(x)-1, 0), 1))
	}
	return [3]float32{c(1), c(2.0 / 3), c(1.0 / 3)}
}
