package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/videochain"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The globe in relief is highest in its middle, falls away as a ball does, and has
// nothing of it beside it.
func TestInsideDepthOfTheGlobe(t *testing.T) {
	run := NewGridModel("globe")
	knob := InsideKnob("globe")
	var frame GridModelFrame
	run.Next(&frame, knob)
	for _, eye := range []float64{0, InsideEye} {
		var d InsideDepth
		fit := run.Fit()
		d.Begin(InsideSightOf(TurnOf([3]float64{0.3, 0.8, 0}), fit, eye))
		d.Model(run)
		radius := 1 / fit.Span(4./3)
		if got := float64(d.At(0.5, 0.5)); math.Abs(got-radius) > 0.05 {
			t.Errorf("from %v its middle is %v near, want %v", eye, got, radius)
		}
		last := math.Inf(1)
		for u := 0.5; u < 0.5+radius/2*0.75*0.9; u += 0.02 {
			now := float64(d.At(float32(u), 0.5))
			if now > last+0.02 {
				t.Errorf("from %v it rises again at %v", eye, u)
			}
			last = now
		}
		if got := d.At(0.02, 0.02); got != 0 {
			t.Errorf("from %v the corner is %v near", eye, got)
		}
	}
}

func TestInsideDepthOfASolidFractal(t *testing.T) {
	run := NewGridModel("mandelbulb")
	run.Sound.(solidFractal).Settle()
	knob := InsideKnob("mandelbulb")
	turn := TurnOf([3]float64{0.3, 0.8, 0})
	frame := GridModelFrame{Rows: turn, Seconds: 1. / 60, Rate: 48000}
	run.Next(&frame, knob)
	var d InsideDepth
	d.Begin(InsideSightOf(turn, run.Fit(), InsideEye))
	if !d.Model(run) {
		t.Error("its surface is not the sheet it is a picture on")
	}
	places := map[float32]bool{}
	for i := range 20 {
		places[d.At(0.4+0.01*float32(i), 0.5)] = true
	}
	if len(places) < 10 {
		t.Errorf("only %d depths across its middle", len(places))
	}
}

func BenchmarkInsideDepth(b *testing.B) {
	for _, model := range []string{"globe", "mandelbulb"} {
		b.Run(model, func(b *testing.B) {
			run := NewGridModel(model)
			if s, ok := run.Sound.(solidFractal); ok {
				s.Settle()
			}
			turn := TurnOf([3]float64{0.3, 0.8, 0})
			frame := GridModelFrame{Rows: turn, Seconds: 1. / 60, Rate: 48000}
			run.Next(&frame, InsideKnob(model))
			var d InsideDepth
			for b.Loop() {
				d.Begin(InsideSightOf(turn, run.Fit(), InsideEye))
				d.Model(run)
			}
		})
	}
	b.Run("trail", func(b *testing.B) {
		fig := Figure{Kind: FigurePath}
		for i := range insideTrailMost {
			at := float64(i) * 0.16
			fig.Points = append(fig.Points, [3]float64{math.Sin(at), math.Sin(1.31 * at), math.Cos(0.73 * at)})
		}
		var d InsideDepth
		for b.Loop() {
			d.Begin(InsideSightOf(TurnOf([3]float64{0.3, 0.8, 0}), GridModelFit{Reach: 1.5}, InsideEye))
			d.Figure(fig)
		}
	})
}

func TestRuttReliefIsAsDeepAsTheModel(t *testing.T) {
	var d InsideDepth
	d.near[0] = 0.4
	knob := func(string) float64 { return 1 }
	height, _ := RuttRelief(knob, &d, &videochain.BendPlaces{})(videoin.RuttEtraPoint{})
	if got := (height - 0.5) * 2; math.Abs(float64(got)-0.4) > 1e-6 {
		t.Errorf("at DISP 2 it stands out by %v, want 0.4", got)
	}
}
