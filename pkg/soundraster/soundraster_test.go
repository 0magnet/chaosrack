package soundraster

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/videoin"
)

var scan = videoin.RuttEtra{Lines: 40, Displace: 0.6, Threshold: 0.05, Contrast: 1}

// play has r hear secs of hz from sample from, and draw at 60 frames a second.
func play(r *Raster, from int, secs, amp float64, hz ...float64) {
	const rate = 48000
	for f := range int(secs * 60) {
		x := make([]float32, rate/60)
		for i := range x {
			for _, h := range hz {
				x[i] += float32(amp * math.Sin(2*math.Pi*h*float64(from+f*rate/60+i)/rate))
			}
		}
		r.Hear(x, rate)
		r.Advance(1.0 / 60)
	}
}

// swing is the widest any line is pushed.
func swing(l *videoin.RuttEtraLines) float32 {
	most := float32(0)
	for i := 2; i < len(l.Vertices); i += 3 {
		most = max(most, max(l.Vertices[i], -l.Vertices[i]))
	}
	return most
}

func TestATonesLinesLieAlike(t *testing.T) {
	r := New()
	play(r, 0, 2, 0.3, 233)
	for i := range 20 {
		a, b := &r.rows[(r.newest-i+rowsMax)%rowsMax], &r.rows[(r.newest-i-1+rowsMax)%rowsMax]
		sum := 0.0
		for c := range a.wave {
			sum += math.Abs(float64(a.wave[c] - b.wave[c]))
		}
		if sum /= columns; sum > 0.06 {
			t.Fatalf("line %d is %.3f from the one before it", i, sum)
		}
	}
	if s := swing(r.Scan(scan, nil)); s < 0.8 {
		t.Errorf("a tone pushes the lines only %.2f", s)
	}
}

func TestSilenceIsFlatLines(t *testing.T) {
	r := New()
	l := r.Scan(scan, nil)
	if s := swing(l); s != 0 || len(l.Indices) != 2*40*(columns-1) {
		t.Errorf("before any sound: pushed %.3f, %d ends of lines", s, len(l.Indices))
	}
	play(r, 0, 1, 0.3, 220)
	for range 200 { // and with no samples at all
		r.Advance(1.0 / 60)
	}
	if s := swing(r.Scan(scan, l)); s > 0.01 {
		t.Errorf("3 s after the sound the lines are still pushed %.3f", s)
	}
}

func TestAQuietSoundIsDrawnToo(t *testing.T) {
	loud, quiet := New(), New()
	play(loud, 0, 1, 0.5, 220)
	play(quiet, 0, 1, 0.02, 220)
	a, b := swing(loud.Scan(scan, nil)), swing(quiet.Scan(scan, nil))
	if b < 0.7*a {
		t.Errorf("28 dB down pushes %.2f, against %.2f", b, a)
	}
}

func TestTheLinesMoveSmoothly(t *testing.T) {
	r := New()
	play(r, 0, 1, 0.3, 220)
	place := func() float64 { return float64(r.newest) + r.phase }
	for f := range 60 {
		was := place()
		play(r, 48000+f*800, 1.0/60+1e-9, 0.3, 220)
		if moved := math.Mod(place()-was+rowsMax, rowsMax); moved < 0.2 || moved > 0.7 {
			t.Fatalf("frame %d moved the lines %.2f, want near %.2f", f, moved, 1/60.0/r.Step)
		}
	}
}

func TestBadSamples(t *testing.T) {
	r := New()
	nan := float32(math.NaN())
	x := make([]float32, 9000)
	for i := range x {
		x[i] = []float32{nan, float32(math.Inf(1)), -1}[i%3]
	}
	r.Hear(x, 48000)
	r.Advance(0.1)
	for _, v := range r.Scan(videoin.RuttEtra{Lines: 240, Displace: 2, Contrast: 4}, nil).Vertices {
		if v != v || v > 20 || v < -20 {
			t.Fatalf("drew %v", v)
		}
	}
}

func BenchmarkFrame(b *testing.B) {
	r := New()
	var l videoin.RuttEtraLines
	for f := range b.N {
		play(r, f*800, 1.0/60+1e-9, 0.3, 220, 277, 330)
		r.Scan(scan, &l)
	}
}
