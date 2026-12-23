//go:build !js

package audiocap

import (
	"math"
	"testing"
)

// sinePiece is n frames of a sine from frame at, on both sides.
func sinePiece(at, n int, hz float64) []float32 {
	p := make([]float32, 2*n)
	for i := range n {
		v := float32(0.3 * math.Sin(2*math.Pi*hz*float64(at+i)/48000))
		p[2*i], p[2*i+1] = v, v
	}
	return p
}

// jumpMost is the largest second difference on the left: a sine's is small,
// a click's is not.
func jumpMost(p []float32) float64 {
	most := 0.0
	for i := 4; i+1 < len(p); i += 2 {
		most = max(most, math.Abs(float64(p[i]-2*p[i-2]+p[i-4])))
	}
	return most
}

// A stream that comes a piece late now and then, that starts in the middle of
// a sound and ends in one, and the whole turned to and from: no clicks.
func TestStreamMixHasNoClicks(t *testing.T) {
	const n = 256
	var m streamMix
	m.open(1)
	m.open(2)
	var out []float32
	sent := 0
	for k := range 4000 {
		at := k * n
		whole := sinePiece(at, n, 440)
		if k >= 20 && k < 3500 {
			if k%5 != 0 { // each fifth comes with the next
				for ; sent <= k; sent++ {
					m.add(1, sinePiece(sent*n, n, 440))
				}
			}
		} else {
			sent = k + 1
		}
		m.add(2, sinePiece(at, n, 3000))
		m.next(whole, 2, k < 10 || k >= 1000 && k < 1010)
		out = append(out, whole...)
	}
	if j := jumpMost(out); j > 0.012 {
		t.Errorf("a jump of %.4f in a sine whose own is 0.001", j)
	}
	quiet := 0
	for i := 30 * n * 2; i < 3490*n*2; i += 2 * n {
		top := float32(0)
		for _, v := range out[i : i+2*n] {
			top = max(top, v)
		}
		if top < 0.25 {
			quiet++
		}
	}
	if quiet > 0 {
		t.Errorf("%d pieces with a hole", quiet)
	}
}

// What the mix adds to a stream's delay is one piece at first, and once it is
// seen not to be needed, next to nothing.
func TestStreamMixDelay(t *testing.T) {
	const n = 256
	var m streamMix
	m.open(1)
	var out, in []float32
	for k := range 1200 {
		p := make([]float32, 2*n)
		if k == 100 || k == 1100 {
			p[0], p[1] = 1, 1
		}
		in = append(in, p...)
		m.add(1, p)
		whole := make([]float32, 2*n)
		m.next(whole, 0, false)
		out = append(out, whole...)
	}
	at := func(p []float32, from int) int {
		for i := from; i < len(p); i += 2 {
			if p[i] > 0.4 {
				return i / 2
			}
		}
		return -1
	}
	if d := at(out, 0) - at(in, 0); d > n {
		t.Errorf("%d frames late at first, want %d at most", d, n)
	}
	from := 1000 * n * 2
	if d := at(out, from) - at(in, from); d < 0 || d > 2*mixEdge {
		t.Errorf("%d frames late once settled, want %d at most", d, 2*mixEdge)
	}
}

func TestStreamMixLeavesOneOut(t *testing.T) {
	const n = 256
	var m streamMix
	m.open(1)
	m.open(2)
	var out []float32
	for k := range 200 {
		m.add(1, sinePiece(k*n, n, 440))
		m.add(2, sinePiece(k*n, n, 1000))
		whole := make([]float32, 2*n)
		m.next(whole, 2, false)
		if k > 100 {
			out = append(out, whole...)
		}
	}
	if w := toneAt(out, 1000); w > 0.001 {
		t.Errorf("the stream left out is there at %.4f", w)
	}
	if w := toneAt(out, 440); math.Abs(w-0.3) > 0.01 {
		t.Errorf("the other is there at %.4f, want 0.3", w)
	}
}

// toneAt is the level of hz on the left.
func toneAt(p []float32, hz float64) float64 {
	n := len(p) / 2
	n -= n % 1200 // whole periods of 40 Hz
	re, im := 0.0, 0.0
	for i := range n {
		a := 2 * math.Pi * hz * float64(i) / 48000
		re += float64(p[2*i]) * math.Cos(a)
		im += float64(p[2*i]) * math.Sin(a)
	}
	return 2 * math.Hypot(re, im) / float64(n)
}

func TestHalfRateKeepsWhatFitsAndDropsTheRest(t *testing.T) {
	for _, tt := range []struct{ hz, least, most float64 }{{1000, 0.297, 0.301}, {8000, 0.29, 0.31}, {15000, 0, 0.001}, {23000, 0, 0.001}} {
		h := newHalfRate(2)
		var out []float32
		for k := range 100 {
			out = h.next(out, sinePiece(k*301, 301, tt.hz)) // odd pieces
		}
		if want := 100 * 301 / 2; len(out)/2 < want-20 || len(out)/2 > want+20 {
			t.Fatalf("%d frames, want about %d", len(out)/2, want)
		}
		sum := 0.0
		for _, v := range out[200:] {
			sum += float64(v) * float64(v)
		}
		top := math.Sqrt(2 * sum / float64(len(out)-200))
		if top < tt.least || top > tt.most {
			t.Errorf("%g Hz comes out at %.4f, want %.3f to %.3f", tt.hz, top, tt.least, tt.most)
		}
	}
}
