package ntsc

import (
	"math"
	"runtime"
	"sync"
)

// Broadcast is a transmitter, a channel and a receiver, on this machine's processor.
// The zero is ready. It gives the picture that Script does.
type Broadcast struct {
	// Pause, if there is one, is called every few rows where there is one processor for all,
	// for whatever else has to go on there.
	Pause func()

	w, h int
	step Step

	sent    []float32 // the signal as it was made, FrameSamples of it
	mixed   []float32 // with the echo and the noise, for a filter, its ends again on either side
	arrived []float32 // what the receiver has
	columns []column

	receiver
}

// column is where a sample of a line is across a picture: the pixels it lies between,
// for the color and for the two halves of the brightness.
type column struct {
	color, left, right between
	shown              float32 // how much of it the blanking leaves
}

type between struct {
	at, next int
	part     float32
}

// colorFrom and colorWide are the samples of a line that the color's filter reads.
const (
	pictureFirst = 129
	pictureLast  = 892
	colorFrom    = pictureFirst - colorReach
	colorWide    = pictureLast + colorReach + 1 - colorFrom
)

// rows has do make each of n rows, on as many processors as there are.
func (b *Broadcast) rows(n int, do func(i int)) {
	k := min(runtime.GOMAXPROCS(0), n)
	if k == 1 {
		for i := range n {
			do(i)
			if b.Pause != nil && i%16 == 15 {
				b.Pause()
			}
		}
		return
	}
	var wait sync.WaitGroup
	for part := range k {
		wait.Go(func() {
			for i := n * part / k; i < n*(part+1)/k; i++ {
				do(i)
			}
		})
	}
	wait.Wait()
}

// Next is a picture of w by h pixels, 4 bytes each with row 0 the top, after a frame of
// the broadcast. The bytes are new each time.
func (b *Broadcast) Next(pix []byte, w, h int, step Step) []byte {
	if w <= 0 || h <= 0 || len(pix) < 4*w*h {
		return nil
	}
	b.start(w, h)
	b.step = step
	b.rows(Lines, func(n int) { b.send(n, pix) })
	b.channel()
	b.receive()
	out := make([]byte, 4*w*h)
	b.rows(h, func(y int) { b.show(out[4*w*y:4*w*(y+1)], y) })
	return out
}

func (b *Broadcast) start(w, h int) {
	if b.sent == nil {
		b.sent = make([]float32, FrameSamples)
		b.arrived = make([]float32, FrameSamples)
		b.receiver.start()
	}
	if b.w == w && b.h == h {
		return
	}
	b.w, b.h = w, h
	b.columns = make([]column, colorWide)
	for i := range b.columns {
		at := func(off float64) between {
			return betweenOf((float64(colorFrom+i)+off-pictureFrom)/pictureWide, w)
		}
		t := float64(colorFrom + i)
		b.columns[i] = column{at(0), at(-0.25), at(0.25), float32(edge(t-pictureFrom, edgeWide) * (1 - edge(t-pictureTo, edgeWide)))}
	}
}

// betweenOf is the pixels of n that part of the way over them is between.
func betweenOf(part float64, n int) between {
	x := part*float64(n) - 0.5
	i := math.Floor(x)
	last := float64(n - 1)
	return between{int(min(max(i, 0), last)), int(min(max(i+1, 0), last)), float32(x - i)}
}

func (a between) of(x []float32) float32 { return x[a.at] + a.part*(x[a.next]-x[a.at]) }

// quarter is a sine by quarters of a cycle.
var quarter = [4]float32{0, 1, 0, -1}

// phase is how many quarters of a cycle on from the reference sample i of line n is.
func (s *Step) phase(n, i int) int { return (2*n + i + 2*int(s[stepOdd])) & 3 }

// send makes line n of the signal.
func (b *Broadcast) send(n int, pix []byte) {
	line := b.sent[n*LineSamples : (n+1)*LineSamples]
	clear(line)
	addSync := func(h, from, to int, start float64) {
		for i := max(from, 0); i < min(to, LineSamples); i++ {
			line[i] += float32(LevelSync * syncAt(h, float64(i)-start))
		}
	}
	const early = 4 // that an edge begins
	addSync(2*n, 0, halfSamples, 0)
	addSync(2*n+1, halfSamples-early, LineSamples, halfSamples)
	addSync(2*n+2, LineSamples-early, LineSamples, LineSamples)
	if burstSent(n) {
		sin, cos := b.step[stepTintSin], b.step[stepTintCos]
		for i := burstFrom - 8; i < burstTo+8; i++ {
			at := b.step.phase(n, i)
			// 180 degrees on from the reference, and late by the tint.
			much := -LevelBurst * float32(pulse(float64(i-burstFrom), burstTo-burstFrom, burstEdge))
			line[i] += much * (quarter[at]*cos - quarter[(at+1)&3]*sin)
		}
	}
	if row := pictureRow(n); row >= 0 {
		b.sendPicture(line, n, row, pix)
	}
}

// sendPicture adds row of a picture to line n.
func (b *Broadcast) sendPicture(line []float32, n, row int, pix []byte) {
	across := make([]float32, 3*b.w+3*colorWide)
	y, u, v := across[:b.w], across[b.w:2*b.w], across[2*b.w:3*b.w]
	down := betweenOf((float64(row)+0.5)/Rows, b.h)
	one, two := pix[4*b.w*down.at:], pix[4*b.w*down.next:]
	for x := range b.w {
		var c [3]float32
		for k := range c {
			p, q := float32(one[4*x+k]), float32(two[4*x+k])
			c[k] = (p + down.part*(q-p)) / 255
		}
		y[x] = lumaRed*c[0] + lumaGreen*c[1] + lumaBlue*c[2]
		u[x], v[x] = ReduceBlue*(c[2]-y[x]), ReduceRed*(c[0]-y[x])
	}
	blue, red := across[3*b.w:3*b.w+colorWide], across[3*b.w+colorWide:3*b.w+2*colorWide]
	for i, c := range b.columns {
		blue[i], red[i] = c.color.of(u), c.color.of(v)
	}
	for i := pictureFirst; i < pictureLast; i++ {
		c := &b.columns[i-colorFrom]
		at := b.step.phase(n, i)
		from, sign := blue, quarter[at]
		if at&1 == 0 {
			from, sign = red, quarter[(at+1)&3]
		}
		j := i - colorFrom
		chroma := colorTaps[0] * from[j]
		for k := 1; k <= colorReach; k++ {
			chroma += colorTaps[k] * (from[j-k] + from[j+k])
		}
		shown := c.shown
		if row == Rows { // the first field ends in the middle of its last line
			shown *= float32(1 - edge(float64(i)-(pictureTo-halfSamples), edgeWide))
		}
		line[i] += shown * (LevelSetup + levelSpan*((c.left.of(y)+c.right.of(y))/2+sign*chroma))
	}
}

// channel has the signal arrive: an echo and noise on it, and with a CUTOFF no more of
// its frequencies than get through.
//
// A set's gain control holds the peak of the carrier, which is there in the sync, and an
// echo in step with the carrier adds to that peak as much as it is strong. So all of what
// arrives is less by that, and more for an echo that takes away from it.
func (b *Broadcast) channel() {
	ghost, late := b.step[stepGhost], b.step[stepDelay]
	whole := int(late)
	part, snow, seed := late-float32(whole), b.step[stepSnow], uint32(b.step[stepSeed])*FrameSamples
	gain := 1 / (1 + ghost)
	snow *= gain
	narrow := b.step[stepNarrow] > 0
	to := b.arrived
	if narrow {
		if b.mixed == nil {
			b.mixed = make([]float32, FrameSamples+2*channelReach)
		}
		to = b.mixed[channelReach : channelReach+FrameSamples]
	}
	b.rows(Lines, func(n int) {
		out := to[n*LineSamples : (n+1)*LineSamples]
		copy(out, b.sent[n*LineSamples:])
		if ghost != 0 {
			echo := around(b.sent, n*LineSamples-whole-1, LineSamples+1)
			for i := range out {
				out[i] = (out[i] + ghost*(echo[i+1]+part*(echo[i]-echo[i+1]))) * gain
			}
		}
		if snow > 0 {
			at := seed + uint32(n*LineSamples) //nolint:gosec // a frame has under a million
			was, now := noise(at-1), noise(at)
			for i := range out {
				at++
				next := noise(at)
				out[i] += snow * (was + 2*now + next) / 4
				was, now = now, next
			}
		}
	})
	if !narrow {
		return
	}
	copy(b.mixed[:channelReach], to[FrameSamples-channelReach:])
	copy(b.mixed[channelReach+FrameSamples:], to[:channelReach])
	taps := [channelReach + 1]float32(b.step[stepTaps:])
	b.rows(Lines, func(n int) {
		out := b.arrived[n*LineSamples : (n+1)*LineSamples]
		for i := range out {
			x := b.mixed[n*LineSamples+i:][:2*channelReach+1]
			sum := taps[0] * x[channelReach]
			for k := 1; k <= channelReach; k++ {
				sum += taps[k] * (x[channelReach-k] + x[channelReach+k])
			}
			out[i] = sum
		}
	})
}

// around is n of a frame's samples from k, whichever frame that is in.
func around(x []float32, k, n int) []float32 {
	if k = (k + len(x)) % len(x); k+n <= len(x) {
		return x[k : k+n]
	}
	return append(append(make([]float32, 0, n), x[k:]...), x[:k+n-len(x)]...)
}

// noise is a number near a normal one, always the same for at: the sum of the four bytes
// of a hash (PCG-RXS-M-XS-32, Jarzynski and Olano, JCGT 9(3), 2020), of an RMS of 1.
func noise(at uint32) float32 {
	x := at*747796405 + 2891336453
	x = ((x >> ((x >> 28) + 4)) ^ x) * 277803737
	x = x>>22 ^ x
	return (float32(x&255+x>>8&255+x>>16&255+x>>24) - 510) / 147.8
}
