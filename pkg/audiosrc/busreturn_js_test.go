//go:build js && wasm && !canvasonly

package audiosrc

import (
	"math"
	"testing"
)

// lateSource plays a sine, and hands over what it has played less what the
// test holds back.
type lateSource struct {
	fakeCapture
	played, read int
	page         bool
}

func (s *lateSource) DrainStereo(l, r []float32) int {
	n := min(s.played-s.read, len(l))
	for i := range n {
		v := float32(0.5 + 0.25*math.Sin(0.03*float64(s.read+i)))
		l[i], r[i] = v, v
	}
	s.read += n
	return n
}

func (s *lateSource) HearsPage() bool { return s.page }

// A return that is often a quantum late beside the capture, as two readers of
// one context are, leaves no holes in the mix but the first.
func TestALateReturnLeavesOneHoleAtMost(t *testing.T) {
	c := &lateSource{fakeCapture: fakeCapture{sr: 48000}}
	ret := &lateSource{fakeCapture: fakeCapture{sr: 48000}}
	b := NewBus(NewFuncGen())
	b.Mix[0][InCaptureL], b.Mix[1][InCaptureR] = 1, 1
	b.Capture = func() Source { return c }
	b.Return = func() Source { return ret }
	b.ReturnOn = true
	l, r := make([]float32, 4096), make([]float32, 4096)
	holes, last, out := 0, 0, false
	at := 0
	for f := range 400 {
		at += 768
		c.played = at
		ret.played = max(at-128*(f*7%3), ret.played)
		n := b.DrainStereo(l, r)
		for k := range n {
			// The return is never below 0.25; the capture's share is known.
			v := l[k] - float32(0.5+0.25*math.Sin(0.03*float64(last+k)))
			if gone := v < 0.1 && last+k > 0; gone != out {
				out = gone
				if gone {
					holes++
				}
			}
		}
		last += n
	}
	if holes > 1 {
		t.Errorf("%d holes in the return's share of the mix, want 1 at most", holes)
	}
}

// Beside the page's own speakers the return made whole is its own clock: read
// early or late, every sample of it is in the rack's signal, once.
func TestAWholeReturnLosesAndRepeatsNothing(t *testing.T) {
	c := &lateSource{fakeCapture: fakeCapture{sr: 48000}, page: true}
	whole := &lateSource{fakeCapture: fakeCapture{sr: 48000}}
	b := NewBus(NewFuncGen())
	b.Mix[0][InCaptureL], b.Mix[1][InCaptureR] = 1, 1
	b.Capture = func() Source { return c }
	b.Whole = func() Source { return whole }
	b.WholeOn = true
	l, r := make([]float32, 4096), make([]float32, 4096)
	at, next := 0, 0
	for f := range 400 {
		at += 768
		c.played = at
		whole.played = at + 128*(f*7%5-2)
		n := b.DrainStereo(l, r)
		if f == 1 {
			next = whole.read - n // past the first, which matched the capture
		}
		for k := range n {
			if want := float32(0.5 + 0.25*math.Sin(0.03*float64(next+k))); f > 0 && l[k] != want {
				t.Fatalf("drain %d, sample %d is %v, want %v", f, k, l[k], want)
			}
		}
		next += n
	}
}

// While the capture is the page's own speakers and a source is pinned to the
// rack too, the rack is the return made whole and nothing of the capture; when
// the capture is the machine's again, it is the capture and the return.
func TestASourcePinnedBesideThePagesOwnSpeakersIsHeardOnce(t *testing.T) {
	c := &lateSource{fakeCapture: fakeCapture{sr: 48000}, page: true}
	b := NewBus(NewFuncGen())
	b.Mix[0][InCaptureL], b.Mix[1][InCaptureR] = 1, 1
	b.ModMix[0][InCaptureL] = 1
	b.Capture = func() Source { return c }
	b.Return = func() Source { return &fakeCapture{n: 1 << 20, l: 4, r: 4, sr: 48000} }
	b.Whole = func() Source { return &fakeCapture{n: 1 << 20, l: 0.5, r: 0.25, sr: 48000} }
	b.ModWhole = func() Source { return &fakeCapture{n: 1 << 20, l: 0.125, r: 0, sr: 48000} }
	b.ReturnOn, b.WholeOn, b.ModWholeOn = true, true, true
	l, r := make([]float32, 4096), make([]float32, 4096)
	c.played = 800
	if n := b.DrainStereo(l, r); n != 800 || l[799] != 0.5 || r[799] != 0.25 {
		t.Errorf("%d samples, the last %v and %v, want 800 of 0.5 and 0.25", n, l[799], r[799])
	}
	if a, _ := b.ModWindow(256); a[255] != 0.125 {
		t.Errorf("MOD A is %v, want the whole return's 0.125", a[255])
	}
	c.page, c.played = false, 1600
	if n := b.DrainStereo(l, r); n != 800 || l[799] < 4 {
		t.Errorf("with the machine's sound captured, %d samples, the last %v, want the return's 4 and the capture", n, l[799])
	}
}

// With the capture pinned but not open, as on a page nobody has given a
// microphone, the return is the clock: the frame's clock runs ahead of it when
// the page stalls, and asking it for that many left holes.
func TestAReturnBesideAClosedCaptureHasNoHoles(t *testing.T) {
	ret := &lateSource{fakeCapture: fakeCapture{sr: 48000}}
	b := NewBus(NewFuncGen())
	b.Mix[0][InCaptureL], b.Mix[1][InCaptureR] = 1, 1
	b.Capture = func() Source { return nil }
	b.Return = func() Source { return ret }
	b.ReturnOn = true
	l, r := make([]float32, 4096), make([]float32, 4096)
	at, got := 0, 0
	for f := range 400 {
		at += 800
		ret.played = at - 512*(f%3)
		b.PaceTo(int64(at + 256*(f%2)))
		n := b.DrainStereo(l, r)
		for k := range n {
			if want := float32(0.5 + 0.25*math.Sin(0.03*float64(got+k))); l[k] != want {
				t.Fatalf("sample %d is %g, want the return's %g", got+k, l[k], want)
			}
		}
		got += n
	}
	if got != ret.played {
		t.Errorf("%d samples of the %d played", got, ret.played)
	}
}
