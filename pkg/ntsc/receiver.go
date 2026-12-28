package ntsc

import "math"

// The sync separator. It takes what is under the slice for sync, after a filter of four
// cycles of the subcarrier, so that the color is out of it, and works on the bins of a
// line from there.
const (
	sliceLevel = LevelSync / 2
	sliceWide  = 10. // IRE units from no sync to all of it
	smoothWide = 16

	binSamples = 13
	lineBins   = LineSamples / binSamples
	// syncLate is how many samples late the separator has an edge.
	syncLate = 1
)

// The line oscillator is held by a loop that compares it with the leading edges of the
// sync, as a set's automatic frequency control is: one that is off by itself stands that
// much to a side of the sync, and past the comparator's ends it is not held at all. The
// numbers are ours: it holds to about 500 Hz, takes hold again within about 350, and evens
// out the noise of a few lines.
const (
	comparatorEnd = 48. // samples to each side
	loopQuick     = 0.2
	loopSlow      = 0.42
	loopLines     = 15. // that the slow part takes
)

// The field oscillator starts again when the sync's length in half lines, evened out by
// fieldCharge a half line, passes fieldTrip, but only in the last fieldReach of its time.
// So it is held from about 53 to 59.9 Hz. The numbers are ours.
const (
	fieldCharge = 0.35
	fieldTrip   = 0.5
	fieldReach  = 0.12
	// fieldTop is how many lines after that the top of the picture is, for a field that
	// is held. A test has the number from the parts.
	fieldTop = 16.065
)

// The burst's gate, the samples after the middle of the sync's leading edge, and what it
// has to have in it for the receiver to show color: ours.
const (
	gateFrom = burstFrom + 8 // off the ends, which the channel blurs
	gateWide = 20

	killerNone, killerAll = 0.1, 0.25  // of the burst as it was sent
	killerLost, killerFit = 0.35, 0.55 // of what is in the gate, how much agrees
	colorGainMost         = 4          // that a weak burst has the color turned up by
)

// oscillators are how the receiver's two stand as a line begins.
type oscillators struct {
	late   float32 // how many samples after the line's reference the receiver has it
	pull   float32 // the slow part of the loop
	charge float32 // of the field's sync
	field  float32 // lines since the field began
}

// binSum is the sync in a line's bins up to one.
type binSum struct {
	edges, places float32 // the leading edges, and each by its place in the line
	sync          float32
}

// sweep is a run of lines of one field on the screen.
type sweep struct {
	from, to int
	row      float32 // where from is, in rows of the picture
}

// sweepsMost is how many there may be in a frame.
const sweepsMost = 4

// receiver is a set's oscillators and what it makes of a frame.
type receiver struct {
	bins   []binSum
	lines  [Lines + 1]oscillators // the last is where the next frame begins
	sweeps []sweep
	bursts [Lines][2]float32
	burst  [2]float32   // the color signals of the burst, less the noise, 1 as it was sent
	color  float32      // how much color is shown
	colors [][2]float32 // the signals of the color, in IRE units, every colorEach samples
}

func (r *receiver) start() {
	r.bins = make([]binSum, Lines*(lineBins+1))
	r.colors = make([][2]float32, colorRow*colorRows)
	r.lines[Lines].field = fieldAtFrame
}

// fieldAtFrame is how far the field oscillator is as a frame begins, held.
const fieldAtFrame = fieldTop + Lines/2. - halfPicture/2

func (b *Broadcast) receive() {
	b.rows(Lines, b.separate)
	b.oscillate()
	b.sweep()
	b.rows(Lines, b.gate)
	b.burstMean()
	b.rows(colorRows, b.decode)
}

// separate finds the sync of line n.
func (b *Broadcast) separate(n int) {
	at := func(i int) float32 { return b.arrived[(n*LineSamples+i+FrameSamples)%FrameSamples] }
	slice := func(sum float32) float32 {
		return min(max((sliceLevel-sum/smoothWide)/sliceWide+0.5, 0), 1)
	}
	sum := float32(0)
	for i := -smoothWide/2 - 1; i < smoothWide/2-1; i++ {
		sum += at(i)
	}
	was := slice(sum)
	out := b.bins[n*(lineBins+1):][:lineBins+1]
	out[0] = binSum{}
	for bin := range lineBins {
		to := out[bin]
		for i := bin * binSamples; i < (bin+1)*binSamples; i++ {
			sum += at(i+smoothWide/2-1) - at(i-smoothWide/2-1)
			now := slice(sum)
			rise := max(now-was, 0)
			was = now
			to.edges += rise
			to.places += rise * float32(i)
			to.sync += now
		}
		out[bin+1] = to
	}
}

// binsTo is the sum from line n's place first, a line's start, to bin i of line n, i
// under 0 in the line before and past the last in the next.
func (r *receiver) binsTo(n, i, first int) (edges, places float32) {
	m := floorDiv(i, lineBins)
	line := func(m int) []binSum { return r.bins[(n+m+Lines)%Lines*(lineBins+1):][:lineBins+1] }
	s := line(m)[i-m*lineBins]
	edges, places = s.edges, s.places+float32(m*LineSamples)*s.edges
	if m > first {
		all := line(first)[lineBins]
		edges += all.edges
		places += all.places + float32(first*LineSamples)*all.edges
	}
	return edges, places
}

func floorDiv(a, b int) int {
	if a < 0 {
		return -((b - 1 - a) / b)
	}
	return a / b
}

// compare is how far after the oscillator, late at line n, the sync's edges are: a ramp
// about it, and back to nothing half a line to each side.
func (r *receiver) compare(n int, late float32) float32 {
	late += syncLate
	const back = comparatorEnd / (halfSamples - comparatorEnd)
	bin := func(x float32) int { return int(math.Floor(float64(late+x)/binSamples + 0.5)) }
	from, to := bin(-halfSamples), bin(-comparatorEnd)
	first := floorDiv(from, lineBins)
	e0, p0 := r.binsTo(n, from, first)
	e1, p1 := r.binsTo(n, to, first)
	e2, p2 := r.binsTo(n, bin(comparatorEnd), first)
	e3, p3 := r.binsTo(n, from+lineBins, first)
	off := -back * ((halfSamples-late)*(e1-e0) + p1 - p0)
	off += p2 - p1 - late*(e2-e1)
	off += back * ((halfSamples+late)*(e3-e2) - p3 + p2)
	return min(max(off, -comparatorEnd), comparatorEnd)
}

// oscillate runs both oscillators over a frame.
func (b *Broadcast) oscillate() {
	period, longest := b.step[stepPeriod], b.step[stepField]
	o := b.lines[Lines]
	for n := range Lines {
		b.lines[n] = o
		off := b.compare(n, o.late)
		o.pull += (off - o.pull) / loopLines
		o.late += period + loopQuick*off + loopSlow*o.pull
		if o.late < -halfSamples {
			o.late += LineSamples
		} else if o.late > halfSamples {
			o.late -= LineSamples
		}
		line := b.bins[n*(lineBins+1):][:lineBins+1]
		first := line[lineBins/2].sync
		for _, sync := range [2]float32{first, line[lineBins].sync - first} {
			was := o.charge
			o.charge += fieldCharge * (sync/halfSamples - was)
			if was < fieldTrip && o.charge >= fieldTrip {
				part := (fieldTrip - was) / (o.charge - was) / 2
				if o.field+part >= longest*(1-fieldReach) {
					o.field = -part
				}
			}
			o.field += 0.5
			if o.field >= longest {
				o.field -= longest
			}
		}
	}
	b.lines[Lines] = o
}

// sweep finds the runs of lines of the frame.
func (r *receiver) sweep() {
	r.sweeps = r.sweeps[:0]
	for n := range Lines {
		if n > 0 && r.lines[n].field > r.lines[n-1].field || len(r.sweeps) == sweepsMost {
			continue
		}
		if n > 0 {
			r.sweeps[len(r.sweeps)-1].to = n
		}
		r.sweeps = append(r.sweeps, sweep{n, Lines, 2 * (r.lines[n].field - fieldTop)})
	}
}

// gate is line n's burst, where the receiver has it.
func (b *Broadcast) gate(n int) {
	from := int(math.Floor(float64(b.lines[n].late)+0.5)) + gateFrom
	var u, v float32
	for i := from; i < from+gateWide; i++ {
		at := b.step.phase(n, i)
		x := b.arrived[(n*LineSamples+i+FrameSamples)%FrameSamples]
		u += x * quarter[at]
		v += x * quarter[(at+1)&3]
	}
	const share = 2. / gateWide / LevelBurst
	b.bursts[n] = [2]float32{u * share, v * share}
}

// burstMean is what the receiver's own subcarrier follows, over the frame, and whether
// there is enough of it.
func (r *receiver) burstMean() {
	var u, v, power float32
	for _, one := range r.bursts {
		u += one[0]
		v += one[1]
		power += one[0]*one[0] + one[1]*one[1]
	}
	const share = 1. / burstLines
	r.burst = [2]float32{u * share, v * share}
	long := r.burst[0]*r.burst[0] + r.burst[1]*r.burst[1]
	r.color = smooth(killerNone, killerAll, float32(math.Sqrt(float64(long)))) * smooth(killerLost, killerFit, long/max(power*share, 1e-6))
}

func smooth(from, to, x float32) float32 {
	t := min(max((x-from)/(to-from), 0), 1)
	return t * t * (3 - 2*t)
}

// colorEach is how many samples there are to each place where the color is worked out: a
// cycle of the subcarrier, which is five times as often as the color's filter needs.
const colorEach = 4

// colors are worked out in rows of two lines, which have a whole number of cycles.
const (
	colorRow  = 2 * LineSamples / colorEach
	colorRows = (Lines + 1) / 2
)

// decode finds the two color signals of row of the places, in IRE units.
func (b *Broadcast) decode(row int) {
	const wide = 2*LineSamples + 2*decodeReach
	from := row*2*LineSamples - decodeReach
	x := around(b.arrived, from, wide)
	if b.step[stepComb] > 0 {
		// What is the same in the lines above and below is not color.
		above, below := around(b.arrived, from-LineSamples, wide), around(b.arrived, from+LineSamples, wide)
		own := x
		x = make([]float32, wide)
		for i := range x {
			x[i] = (2*own[i] - above[i] - below[i]) / 4
		}
	}
	turned := 1 - 2*b.step[stepOdd]
	out := b.colors[row*colorRow : (row+1)*colorRow]
	for j := range out {
		s := (*[2*decodeReach + 1]float32)(x[colorEach*j:])
		var u, v float32
		for i, one := range s {
			u += one * decodeSine[i]
			v += one * decodeCosine[i]
		}
		out[j] = [2]float32{u * turned, v * turned}
	}
}

// show paints row y of the screen.
func (b *Broadcast) show(out []byte, y int) {
	much, line := b.painted((float32(y)+0.5)/float32(b.h)*Rows - 0.5)
	across := make([][3]float32, b.w)
	for i, part := range much {
		if part > 0 {
			b.paint(across, line[i], part)
		}
	}
	cos, sin := b.turn()
	for x, c := range across {
		u, v := c[1]*cos+c[2]*sin, c[2]*cos-c[1]*sin
		red, blue := c[0]+v/ReduceRed, c[0]+u/ReduceBlue
		green := (c[0] - lumaRed*red - lumaBlue*blue) / lumaGreen
		out[4*x], out[4*x+1], out[4*x+2], out[4*x+3] = level(red), level(green), level(blue), 255
	}
}

// turn is what brings a color as it was found to the burst, at the strength it is shown.
func (b *Broadcast) turn() (cos, sin float32) {
	long := max(float32(math.Hypot(float64(b.burst[0]), float64(b.burst[1]))), 1e-6)
	gain := b.color * b.step[stepColor] * min(1/long, colorGainMost) / long
	return -b.burst[0] * gain, -b.burst[1] * gain
}

func level(v float32) byte { return byte(min(max(v, 0), 1)*255 + 0.5) }

// paint adds so much of line n to across, as a brightness and two color signals, 0 to 1
// from black to white: the brightness is the signal without what the color is in it.
func (b *Broadcast) paint(across [][3]float32, n int, much float32) {
	from := b.lines[n].late + pictureFrom
	first := int(math.Floor(float64(from)))
	from -= float32(first)
	each := float32(pictureWide) / float32(b.w)
	line := around(b.arrived, n*LineSamples+first, pictureLast)
	k := (n*LineSamples + first + FrameSamples) % FrameSamples
	phase := k + 2*int(b.step[stepOdd])
	much /= levelSpan
	for x := range across {
		t := from + (float32(x)+0.5)*each
		i := int(t)
		t -= float32(i)
		at := k + i
		if at >= FrameSamples {
			at -= FrameSamples
		}
		p := &b.colors[at/colorEach]
		q := &b.colors[min(at/colorEach+1, len(b.colors)-1)]
		part := float32(at%colorEach) / colorEach
		du, dv := q[0]-p[0], q[1]-p[1]
		u, v := p[0]+part*du, p[1]+part*dv
		s, c := quarter[(phase+i)&3], quarter[(phase+i+1)&3]
		one := line[i] - u*s - v*c
		two := line[i+1] - (u+du/colorEach)*c + (v+dv/colorEach)*s
		out := &across[x]
		out[0] += much * (one + t*(two-one) - LevelSetup)
		out[1] += much * (u + t*du/colorEach)
		out[2] += much * (v + t*dv/colorEach)
	}
}

// painted is the two lines that are nearest to a row of the picture, one of each field,
// and how much of each is seen there. A row that no line came near is dark.
func (r *receiver) painted(row float32) (much [2]float32, line [2]int) {
	far := [2]float32{2, 2}
	for _, s := range r.sweeps {
		n := min(max(s.from+int(math.Floor(float64(row-s.row)/2+0.5)), s.from), s.to-1)
		off := float32(math.Abs(float64(s.row + 2*float32(n-s.from) - row)))
		switch {
		case off < far[0]:
			far[1], line[1] = far[0], line[0]
			far[0], line[0] = off, n
		case off < far[1]:
			far[1], line[1] = off, n
		}
	}
	switch {
	case far[0] >= 2:
	case far[1] >= 2 || far[0]+far[1] == 0:
		much[0] = 1
	default:
		much[0] = far[1] / (far[0] + far[1])
		much[1] = 1 - much[0]
	}
	return much, line
}
