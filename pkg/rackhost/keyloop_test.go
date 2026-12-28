package rackhost

import (
	"math"
	"runtime"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// loopPictureAway is how far the points of the Stereo Embedding's picture of l
// and r are from loop turned by turn, at worst, as a share of the loop's reach.
func loopPictureAway(t *testing.T, loop *dynamics.Loop, turn [3][3]float64, l, r []float32) float64 {
	t.Helper()
	fig, ok := attractor.AudioFigure("stereo", l, r, len(l), attractor.AudioOptions{SampleRate: sampleRate, WindowMS: 40})
	if !ok {
		t.Fatal("no picture")
	}
	const places = 4096
	var path [places][2]float64
	var middle, size, drawnMiddle, drawnSize [2]float64
	for i := range path {
		p := loop.At(loop.Period * float64(i) / places)
		for side := range 2 {
			path[i][side] = turn[side][0]*p[0] + turn[side][1]*p[1] + turn[side][2]*p[2]
			middle[side] += path[i][side] / places
		}
	}
	reach := 0.0
	for i := range path {
		for side := range 2 {
			path[i][side] -= middle[side]
			size[side] = max(size[side], math.Abs(path[i][side]))
		}
		reach = max(reach, math.Hypot(path[i][0], path[i][1]))
	}
	for _, p := range fig.Points {
		for side := range 2 {
			drawnMiddle[side] += p[side] / float64(len(fig.Points))
		}
	}
	for _, p := range fig.Points {
		for side := range 2 {
			drawnSize[side] = max(drawnSize[side], math.Abs(p[side]-drawnMiddle[side]))
		}
	}
	scale := math.Hypot(size[0], size[1]) / math.Hypot(drawnSize[0], drawnSize[1])
	worst := 0.0
	for _, p := range fig.Points {
		nearest := math.Inf(1)
		for i := range path {
			nearest = min(nearest, math.Hypot((p[0]-drawnMiddle[0])*scale-path[i][0], (p[1]-drawnMiddle[1])*scale-path[i][1]))
		}
		worst = max(worst, nearest)
	}
	return worst / reach
}

// A flow held on a loop is played by the Keys, and the Stereo Embedding draws
// the loop back from the sound: followed, and frozen with another model on.
func TestTheKeysDrawAHeldFlowsLoop(t *testing.T) {
	turn := rotX(0.5).mul(rotY(0.3)).mul(rotZ(0.2))
	flows := []struct{ model, loop string }{{"lorenz", "1"}, {"lorenz", "3"}, {"rossler", "2"}, {"halvorsen", "2"}}
	if runtime.GOOS == "js" {
		flows = flows[:1] // the same sums as on the host, many times slower
	}
	for _, k := range flows {
		r := outlineRack(t, k.model, k.model+dynamics.HoldSuffix, "0.5", k.model+dynamics.HoldLoopSuffix, k.loop)
		r.viewAngle = [3]float64{0.5, 0.3, 0.2}
		r.outlineLook()
		if err := r.SoundErr(); err != nil {
			t.Fatalf("%s: %v", k.model, err)
		}
		var loop *dynamics.Loop
		r.params.Use(func() { loop, _ = dynamics.LoopHeld(k.model) })
		const key = 48
		l, rt := outlinePlay(r, sampleRate/2, key)
		away := loopPictureAway(t, loop, turn, l, rt)
		t.Logf("%s loop %s: %.3f off, %.2f at most", k.model, k.loop, away, most(l, rt))
		if away > 0.05 || most(l, rt) > 0.5 {
			t.Errorf("%s loop %s is drawn %.3f off its path, at %.2f", k.model, k.loop, away, most(l, rt))
		}
		// Once round is one swing of the key.
		period := sampleRate / keysynth.Hz(key)
		if off := repeatAway(l, 20*period); off > 0.02 {
			t.Errorf("%s loop %s is %.3f from repeating at the key's pitch", k.model, k.loop, off)
		}

		set(t, r, attractor.OutlineFreezeID, "1")
		code := r.value(attractor.OutlineFrozenID)
		if code == "" {
			t.Fatalf("%s: nothing frozen, %v", k.model, r.SoundErr())
		}
		r2 := outlineRack(t, "xy", attractor.OutlineFrozenID, code)
		r2.viewAngle = r.viewAngle
		r2.outlineLook()
		l, rt = outlinePlay(r2, sampleRate/2, key)
		if away := loopPictureAway(t, loop, turn, l, rt); away > 0.05 {
			t.Errorf("%s loop %s is drawn %.3f off its path once frozen", k.model, k.loop, away)
		}
	}
}

func most(l, r []float32) (peak float64) {
	for i := range l {
		peak = max(peak, math.Abs(float64(l[i])), math.Abs(float64(r[i])))
	}
	return peak
}

// repeatAway is how far the last quarter of x is from what it was samples ago,
// over its own size.
func repeatAway(x []float32, samples float64) float64 {
	off, size := 0.0, 0.0
	for i := 3 * len(x) / 4; i < len(x); i++ {
		at := float64(i) - samples
		j := int(at)
		was := float64(x[j]) + (float64(x[j+1])-float64(x[j]))*(at-float64(j))
		off += (float64(x[i]) - was) * (float64(x[i]) - was)
		size += float64(x[i]) * float64(x[i])
	}
	return math.Sqrt(off / size)
}
