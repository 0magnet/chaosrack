// Package quad draws four signals as one point in four dimensions: the Quad
// Embedding. The page, the native rack and `chaosrack render` all draw it
// from here.
//
// A signal that is silent, or the same as one before it, gives its axis up to
// the past of those that sound, so one note is a ring, two are a knot on a
// torus, and four are a figure of their own. Each signal is leveled, so a
// quiet one draws as large as a loud one, and held in step with its own last
// frame, so a held chord stands still. In silence there is no figure: every point
// is in the middle.
package quad

import (
	"math"
)

// Channels is how many signals there are: RACK L and R, MOD A and B.
const Channels = 4

// ringSize is how much of each signal is kept, in samples: 0.68 s at 48 kHz.
const ringSize = 1 << 15

// TurnsMax is the longest window, in turns of the lowest tone.
const TurnsMax = 64

// windowMin and windowMax bound the window in seconds, whatever the tone.
const (
	windowMin = 0.002
	windowMax = 0.3
)

// ViewMax is the strongest perspective from the fourth dimension.
const ViewMax = 0.9

// Size is how far from the middle a full figure goes, before perspective: as
// large as the other embeddings, which the camera is set for.
const Size = 10

// pointsMax is the most points a frame draws.
const pointsMax = 20000

const (
	quietLevel  = 0.0005 // the RMS under which a signal fades from the figure
	quietShare  = 0.03   // the same as a share of the loudest signal
	twinAlike   = 0.985  // two signals this alike count as one
	twinApart   = 0.96   // and count as two again below this
	releaseTime = 0.08   // seconds the leveling takes to let go
	mixTime     = 0.08   // seconds an axis takes to change its signal
	lagTime     = 0.12   // seconds a lag takes to follow the pitch
	lagHeld     = 0.005  // and as near as this to it, a held note's, it is as good as there
	lagHeldTime = 1.0    // and takes this long, not to shake with the measuring

	stepBackMax  = 0.03 // the furthest back in seconds that is looked for
	templateSize = 160  // points of the last frame a signal is held to
	filled       = 0.78 // how much of its bound a chord's figure fills
	starvedMax   = 0.25 // seconds with no samples that count as silence
	overtoneMost = 2.2  // the strongest overtone may cut the first quarter turn this short
)

// Settings are the figure's knobs.
type Settings struct {
	Turns      float64    // how much sound is drawn, in turns of the lowest tone
	Lag        float64    // how far back a filled axis looks, in degrees of the signal's own turn
	Turn       [3]float64 // the turns into the fourth dimension, x, y and z with w, degrees
	Spin       float64    // how fast the figure turns there by itself, degrees a second
	View       float64    // the perspective from the fourth dimension, 0 none to ViewMax
	Lock       bool       // hold each signal in step with its last frame
	Round      float64    // how much of a tone's overtones is left out, 0 to 1
	Smooth     int        // curve steps to a sample
	SampleRate int
}

// SettingsDefault are the knobs as the model starts.
func SettingsDefault() Settings {
	return Settings{Turns: 8, Lag: 90, View: 0.6, Lock: true, Round: 0.9, Smooth: 4, SampleRate: 48000}
}

// Reach is how far the figure can go from the middle, seen with view.
func Reach(view float64) float64 {
	v := min(max(view, 0), ViewMax)
	return filled * Size / math.Sqrt(1-v*v)
}

// axisOf is where each signal is drawn, of x, y, z, w: the first two turn
// about different axes of the torus two notes lie on.
var axisOf = [Channels]int{0, 2, 1, 3}

// Embedding is the figure and what it remembers from frame to frame.
type Embedding struct {
	Settings
	ring  [Channels][]float32
	made  int     // samples taken
	drawn float64 // turns of the lowest tone in the last frame
	// starved is how long nothing has come in, in seconds: a rack with
	// nothing on its rows sends no samples, not silent ones.
	starved float64

	level  [Channels]float64 // the leveling's envelope
	loss   [Channels]float64 // what rounding leaves of the level
	sounds [Channels]bool    // this signal has an axis of its own
	alike  [Channels]bool    // this signal is another one's twin
	lag    [Channels]float64 // a quarter turn of the signal, samples
	back   [Channels]float64 // how far back the signal is read to be in step
	last   [Channels][]float32
	lastOK [Channels]bool
	// mix is what each axis draws: of signal c, lagged k lags.
	mix     [Channels][Channels][Channels]float64
	low     float64 // the lowest tone's quarter turn, kept through silence
	started bool
	spun    float64
	points  [][Channels]float64

	// near is the newest of each signal, newest first, rounded: what the
	// figure is drawn from.
	near [Channels][]float64
	sums []float64
}

// New is a figure with nothing heard yet.
func New() *Embedding {
	q := &Embedding{Settings: SettingsDefault()}
	for c := range q.ring {
		q.ring[c] = make([]float32, ringSize)
		q.last[c] = make([]float32, templateSize)
		q.lag[c] = 48
	}
	q.low = 48
	return q
}

// Push takes the next samples of the four signals, which are as long as one
// another or empty for silence.
func (q *Embedding) Push(signals [Channels][]float32) {
	n := 0
	for _, s := range signals {
		n = max(n, len(s))
	}
	for c := range q.ring {
		s := signals[c]
		for i := range n {
			x := float32(0)
			if i < len(s) && s[i] == s[i] { // a NaN is silence
				x = min(max(s[i], -8), 8)
			}
			q.ring[c][(q.made+i)%ringSize] = x
		}
	}
	q.made += n
	if n > 0 {
		q.starved = 0
	}
}

// at is signal c, at samples before the newest, between samples.
func (q *Embedding) at(c int, at float64) float64 {
	near := q.near[c]
	i := min(max(int(at), 0), len(near)-2)
	f := min(at-float64(i), 1)
	return near[i] + (near[i+1]-near[i])*f
}

// round reads n samples of each signal back from the newest into near. Round
// averages over up to half a turn of the tone, twice, which leaves its pitch
// and phase alone and takes the overtones out: the second and fourth whole,
// most of the third.
func (q *Embedding) round(n int) {
	for c := range q.near {
		near := q.newest(c, n)
		half := int(min(max(q.Round, 0), 1)*q.lag[c] + 0.5) // each side
		if !q.sounds[c] || half < 1 {
			continue
		}
		if len(q.sums) <= n {
			q.sums = make([]float64, n+1)
		}
		for range 2 {
			boxAverage(near, q.sums, half)
		}
	}
}

// newest reads n samples of signal c back from the newest into near.
func (q *Embedding) newest(c, n int) []float64 {
	if cap(q.near[c]) < n {
		q.near[c] = make([]float64, n)
	}
	near, from := q.near[c][:n], (q.made-1)%ringSize
	if from < 0 {
		from += ringSize
	}
	for i := range near {
		near[i] = float64(q.ring[c][from])
		from--
		if from < 0 {
			from = ringSize - 1
		}
	}
	q.near[c] = near
	return near
}

// boxAverage puts in each place of x the mean of it and half to each side, as
// far as x goes. sums is room for one more than x holds.
func boxAverage(x, sums []float64, half int) {
	n, sum := len(x), 0.0
	for i, v := range x {
		sums[i] = sum
		sum += v
	}
	sums[n] = sum
	whole := 1 / float64(2*half+1)
	for i := range x {
		lo, hi := i-half, i+half+1
		if lo < 0 || hi > n {
			lo, hi = max(lo, 0), min(hi, n)
			x[i] = (sums[hi] - sums[lo]) / float64(hi-lo)
			continue
		}
		x[i] = (sums[hi] - sums[lo]) * whole
	}
}

// Frame is the figure dt seconds after the last: x, y, z and where each point
// is in the fourth dimension, 0 to 1, for as many points as dst holds. It
// answers how many it wrote.
func (q *Embedding) Frame(dt float64, dst []float32) int {
	sr := float64(max(q.SampleRate, 8000))
	dt = min(max(dt, 0), 0.25)
	smooth := min(max(q.Smooth, 1), 16)
	most := min(len(dst)/4, pointsMax)
	if most < 2 {
		return 0
	}
	if q.starved += dt; q.starved > starvedMax {
		for c := range q.ring {
			for i := range int(dt * sr) {
				q.ring[c][(q.made+i)%ringSize] = 0
			}
		}
		q.made += int(dt * sr)
	}
	q.listen(dt, sr)
	span := q.span(sr)
	q.step(span, sr)
	q.drawn = span / (4 * q.low)
	// Source points: one a sample, or fewer when they would not fit, from one
	// end of the window to the other, wherever between samples that is.
	n := min(int(span)+1, (most-1)/smooth+1)
	if n < 2 {
		return 0
	}
	stride := span / float64(n-1)

	q.route(dt)
	q.spun = math.Mod(q.spun+q.Spin*dt, 360)
	q.sample(n, stride)
	return q.draw(n, smooth, dst)
}

// span is how many samples the figure is drawn from: Turns of the lowest tone
// there is, so a chord is the same figure in every key. A signal's lag is a
// quarter of its turn.
func (q *Embedding) span(sr float64) float64 {
	low := 0.0
	for c, sounds := range q.sounds {
		if sounds {
			low = max(low, q.lag[c])
		}
	}
	if low == 0 {
		low = q.low
	}
	q.low = low
	return min(max(min(q.Turns, TurnsMax)*4*low, windowMin*sr), windowMax*sr)
}

// listen measures the signals: how loud, which are the same, and how long
// their quarter turn is.
func (q *Embedding) listen(dt, sr float64) {
	const looks, step = 512, 3 // the last 32 ms
	heard := func(c, i int) float64 {
		return float64(q.ring[c][(q.made-1-i*step+2*ringSize)%ringSize])
	}
	var rms [Channels]float64
	loudest := 0.0
	for c := range rms {
		// Over whole turns, or a steady tone would be louder and quieter as
		// a part of one came and went.
		over := looks
		if turn := 4 * q.lag[c] / step; q.sounds[c] && turn < looks {
			over = int(math.Floor(looks/turn)*turn + 0.5)
		}
		sum := 0.0
		for i := range over {
			x := heard(c, i)
			sum += x * x
		}
		rms[c] = math.Sqrt(sum / float64(over))
		loudest = max(loudest, rms[c])
	}
	release := 1 - math.Exp(-dt/releaseTime)
	for c := range rms {
		if rms[c] >= q.level[c] {
			q.level[c] = rms[c]
		} else {
			q.level[c] += (rms[c] - q.level[c]) * release
		}
		// With a little between on and off, so an edge does not flicker.
		floor := max(quietLevel, loudest*quietShare)
		if q.sounds[c] {
			floor /= 2
		}
		q.sounds[c] = rms[c] > floor
	}
	for c := 1; c < Channels; c++ {
		bar := twinAlike
		if q.alike[c] {
			bar = twinApart
		}
		q.alike[c] = false
		for o := range c {
			if !q.sounds[c] || !q.sounds[o] || q.alike[o] {
				continue
			}
			var sum, a, b float64
			for i := range looks {
				x, y := heard(c, i), heard(o, i)
				sum, a, b = sum+x*y, a+x*x, b+y*y
			}
			if math.Abs(sum) > bar*math.Sqrt(a*b) {
				q.alike[c] = true
			}
		}
	}
	follow, settle := 1-math.Exp(-dt/lagTime), 1-math.Exp(-dt/lagHeldTime)
	for c := range rms {
		if !q.sounds[c] {
			continue
		}
		if quarter, ok := q.quarterTurn(c, sr); ok {
			if !q.started || !q.lastOK[c] {
				q.lag[c] = quarter
			}
			by := quarter / q.lag[c]
			if math.Abs(by-1) < lagHeld {
				q.lag[c] *= math.Pow(by, settle)
			} else {
				q.lag[c] *= math.Pow(by, follow)
			}
		}
	}
	q.started = true
}

// step rounds the signals over the window and holds each in step.
func (q *Embedding) step(span, sr float64) {
	// The window, the furthest step back, and the furthest lag.
	q.round(min(int(span+(stepBackMax+4.0/80)*sr)+2, ringSize))
	for c := range q.sounds {
		if !q.sounds[c] {
			q.lastOK[c], q.back[c] = false, 0
			continue
		}
		// Rounding made the tone quieter: a full figure all the same.
		q.loss[c] = 1
		if whole := q.ringLevel(c, span); whole > 0 {
			q.loss[c] = min(max(q.nearLevel(c, span)/whole, 0.05), 1)
		}
		q.keepStep(c, span, sr)
	}
}

// levelLooks is how many samples of a window its level is measured from.
const levelLooks = 400

// nearLevel is the RMS of signal c over the window as it is drawn, and
// ringLevel as it came in. Both leave out what is not rounded yet, which is
// more or less of the level as the tone is elsewhere in its turn.
func (q *Embedding) nearLevel(c int, span float64) float64 {
	sum, from := 0.0, q.fresh(c)
	for i := range levelLooks {
		x := q.at(c, from+float64(i)*span/levelLooks)
		sum += x * x
	}
	return math.Sqrt(sum / levelLooks)
}

func (q *Embedding) ringLevel(c int, span float64) float64 {
	sum, from := 0.0, q.fresh(c)
	for i := range levelLooks {
		x := float64(q.ring[c][(q.made-1-int(from+float64(i)*span/levelLooks)+2*ringSize)%ringSize])
		sum += x * x
	}
	return math.Sqrt(sum / levelLooks)
}

// quarterTurn is a quarter of signal c's period in samples: of its pitch, or
// for a mix of several, of the pitch their middle makes. False when it has
// none.
func (q *Embedding) quarterTurn(c int, sr float64) (float64, bool) {
	const looks, step = 400, 5
	longest := int(sr/80)*5 + 1
	x := q.newest(c, looks*step+longest)
	over := looks * step
	like := func(lag int) float64 {
		if lag >= longest {
			return 0
		}
		sum := 0.0
		for i, past := 0, x[lag:]; i < over; i += step {
			sum += x[i] * past[i]
		}
		return sum
	}
	// Where it first has nothing in common with itself: a quarter turn, or
	// less while an overtone is the loudest.
	first := like(0)
	if first <= 0 {
		return 0, false
	}
	zero, before, was := 0.0, first, 0
	for lag := 1; lag < int(sr/80) && zero == 0; lag += 1 + lag/12 {
		now := like(lag)
		if now <= 0 {
			zero = float64(was) + float64(lag-was)*before/(before-now)
		}
		before, was = now, lag
	}
	if zero < 0.5 {
		return 0, false
	}
	// Where it next is itself again: a whole turn. Notes sounding together
	// are themselves again only after several, and then the first will do.
	hop := max(int(zero/6), 1)
	best, period := 0.0, 0.0
	a, b := 0.0, like(int(2*zero))
	for lag := int(2*zero) + hop; float64(lag) < 4*overtoneMost*zero; lag += hop {
		now := like(lag)
		if b > a && b >= now && b > best*1.1 && b > first*0.5 {
			best = b
			period = float64(lag-hop) + float64(hop)*0.5*(a-now)/(a-2*b+now)
		}
		a, b = b, now
	}
	if best == 0 {
		return zero, true
	}
	// Again near there, over whole turns: a part of one leans the answer
	// to one side or the other as the tone is elsewhere in its turn.
	if period < looks*step {
		over = int(math.Floor(looks*step/period) * period)
	}
	near, to := int(period+0.5), max(int(period/16), 1)
	a, b = like(near-to), like(near)
	if now := like(near + to); b > a && b >= now {
		period = float64(near) + float64(to)*0.5*(a-now)/(a-2*b+now)
	}
	return period / 4, true
}

// fresh is how many of signal c's newest samples have not yet their other side
// to be rounded with, in both of the averages.
func (q *Embedding) fresh(c int) float64 {
	return 2 * math.Ceil(min(max(q.Round, 0), 1)*q.lag[c])
}

// keepStep finds how far back signal c is drawn from: where it rises through
// nothing in the middle of the window, so the same chord is the same figure
// whenever it is struck. Of the places it does, it is the one most like the
// last frame, and of those alike the newest.
func (q *Embedding) keepStep(c int, span, sr float64) {
	last := q.last[c]
	hop := span / templateSize
	like := func(back float64) float64 {
		var sum, a, b float64
		for i, y := range last {
			x := q.at(c, back+float64(i)*hop)
			sum += x * float64(y)
			a += x * x
			b += float64(y) * float64(y)
		}
		if a <= 0 || b <= 0 {
			return 0
		}
		return sum / math.Sqrt(a*b)
	}
	newest := q.fresh(c)
	back := newest
	if q.Lock {
		mid, best := span/2, -1.0
		most := max(stepBackMax*sr, newest+4*q.lag[c]+2)
		after := q.at(c, mid+newest)
		for d := newest; d < most; d++ {
			before := q.at(c, mid+d+1)
			if after > 0 && before <= 0 {
				at := d + after/(after-before)
				if !q.lastOK[c] {
					back = at
					break
				}
				if l := like(at); l > best+0.01 {
					best, back = l, at
				}
			}
			after = before
		}
	}
	q.back[c] = back
	for i := range last {
		last[i] = float32(q.at(c, back+float64(i)*hop))
	}
	q.lastOK[c] = true
}

// route eases each axis toward the signal it draws: its own, or while that is
// silent the past of one that sounds.
func (q *Embedding) route(dt float64) {
	var own, free []int
	for c := range Channels {
		if q.sounds[c] && !q.alike[c] {
			own = append(own, c)
		} else {
			free = append(free, c)
		}
	}
	var want [Channels][Channels][Channels]float64
	for _, c := range own {
		want[c][c][0] = 1
	}
	if len(own) > 0 {
		for j, c := range free {
			want[c][own[j%len(own)]][1+j/len(own)] = 1
		}
	}
	ease := 1 - math.Exp(-dt/mixTime)
	for a := range want {
		for c := range want[a] {
			for k := range want[a][c] {
				m := &q.mix[a][c][k]
				*m += (want[a][c][k] - *m) * ease
				if math.Abs(*m) < 1e-4 {
					*m = 0
				}
			}
		}
	}
}

// sample reads the figure's source points, oldest first, leveled and turned.
func (q *Embedding) sample(n int, stride float64) {
	if cap(q.points) < n {
		q.points = make([][Channels]float64, n)
	}
	q.points = q.points[:n]
	type source struct{ gain, back float64 }
	var from [Channels][Channels]([Channels]source)
	for a := range from {
		for c := range from[a] {
			// Full size down to quietLevel or so, then shrinking to nothing.
			gain := 1 / (math.Sqrt2 * (q.level[c] + quietLevel) * max(q.loss[c], 0.05))
			for k := range from[a][c] {
				m := q.mix[a][c][k]
				from[a][c][k] = source{m * gain, q.back[c] + float64(k)*q.lag[c]*q.Lag/90}
			}
		}
	}
	turns := [3][2]float64{}
	for i := range turns {
		deg := q.Turn[i]
		if i == 0 {
			deg += q.spun
		}
		turns[i][0], turns[i][1] = math.Sincos(deg * math.Pi / 180)
	}
	const half = 1 / math.Sqrt2 // four full axes reach the figure's edge
	for i := range q.points {
		at := float64(n-1-i) * stride
		var p [Channels]float64
		for a := range from {
			x := 0.0
			for c := range from[a] {
				for k := range from[a][c] {
					if s := &from[a][c][k]; s.gain != 0 {
						x += s.gain * q.at(c, min(at+s.back, ringSize-2))
					}
				}
			}
			p[axisOf[a]] = x * half
		}
		for t, sc := range turns {
			p[t], p[3] = p[t]*sc[1]-p[3]*sc[0], p[t]*sc[0]+p[3]*sc[1]
		}
		q.points[i] = p
	}
}

// bound bends a length so that it never passes 1: straight to the knee, and
// slower and slower after it.
func bound(r float64) float64 {
	const knee = 0.8
	if r <= knee {
		return r
	}
	over := (r - knee) / (1 - knee)
	return knee + (1-knee)*over/(1+over)
}

// draw runs a curve through the source points, in perspective.
func (q *Embedding) draw(n, smooth int, dst []float32) int {
	view := min(max(q.View, 0), ViewMax)
	nv := (n-1)*smooth + 1
	at := func(k int) *[Channels]float64 { return &q.points[min(max(k, 0), n-1)] }
	for m := range nv {
		i, f := m/smooth, float64(m%smooth)/float64(smooth)
		p0, p1, p2, p3 := at(i-1), at(i), at(i+1), at(i+2)
		var p [Channels]float64
		r := 0.0
		for a := range p {
			p[a] = 0.5 * (2*p1[a] + (p2[a]-p0[a])*f +
				(2*p0[a]-5*p1[a]+4*p2[a]-p3[a])*f*f +
				(3*p1[a]-p0[a]-3*p2[a]+p3[a])*f*f*f)
			r += p[a] * p[a]
		}
		if r = math.Sqrt(r); r > 0 {
			s := bound(r) / r
			for a := range p {
				p[a] *= s
			}
		}
		near := Size / (1 - view*p[3])
		dst[4*m] = float32(p[0] * near)
		dst[4*m+1] = float32(p[1] * near)
		dst[4*m+2] = float32(p[2] * near)
		dst[4*m+3] = float32(0.5 + 0.5*p[3])
	}
	return nv
}

// TrailSeconds is how much of the sound Trail draws, at most.
const TrailSeconds = windowMax

// Trail is the figure as it stands, over the last TrailSeconds however few
// turns are drawn: a point a sample, oldest first, as turned as on the screen.
// View and Round are left out of it: the perspective adds tones that are not
// in the sound, and the rounding takes higher notes away. Nothing while no
// signal sounds.
func (q *Embedding) Trail() [][3]float64 {
	sounding := false
	for _, s := range q.sounds {
		sounding = sounding || s
	}
	if !sounding {
		return nil
	}
	sr := float64(max(q.SampleRate, 8000))
	n := int(TrailSeconds * sr)
	rounded, loss := q.Round, q.loss
	defer func() { q.Round, q.loss = rounded, loss }()
	q.Round = 0
	for c := range q.loss {
		q.loss[c] = 1
	}
	q.round(min(n+int((stepBackMax+4.0/80)*sr)+2, ringSize))
	q.sample(n, 1)
	out := make([][3]float64, n)
	for i, p := range q.points {
		out[i] = [3]float64{p[0] * Size, p[1] * Size, p[2] * Size}
	}
	return out
}

// TurnsDrawn is how many turns of the lowest tone the last frame drew: Turns,
// unless the window's longest or shortest held it.
func (q *Embedding) TurnsDrawn() float64 { return q.drawn }
