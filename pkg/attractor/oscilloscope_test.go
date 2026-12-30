package attractor

import (
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/oscilloscope"
)

func sightTest() InsideSight {
	return InsideSightOf(turnIdentity, GridModelFit{Reach: 1, Flat: true, Half: [2]float64{1, 1}}, 0)
}

func TestAModelsLineIsAsLargeAsItsPicture(t *testing.T) {
	sight := sightTest()
	_, up, _ := sight.At([3]float64{0, 1, 0})
	s, drawn := OscilloscopeLine(nil, Figure{Kind: FigurePath, Points: [][3]float64{{0, -1, 0}, {0, 1, 0}}}, &sight)
	if !drawn {
		t.Fatal("it is not drawn")
	}
	want := up * oscilloscope.PictureHalf(insideAspect)
	if got := float64(s[len(s)-1].Y); math.Abs(got-want) > 1e-6 {
		t.Errorf("its top is at %v, want %v", got, want)
	}
}

func TestAWireframeIsDrawnWithTheBeamOffBetweenItsPieces(t *testing.T) {
	sight := sightTest()
	fig := Figure{Kind: FigureLines, Points: [][3]float64{{0, 0, 0}, {0.5, 0, 0}, {0.5, 0.5, 0}, {-0.5, 0.5, 0}}, Edges: []uint16{0, 1, 2, 1, 3, 0}}
	s, drawn := OscilloscopeLine(nil, fig, &sight)
	if !drawn {
		t.Fatal("it is not drawn")
	}
	lit, dark := 0.0, 0.0
	for i := 1; i < len(s); i++ {
		long := math.Hypot(float64(s[i].X-s[i-1].X), float64(s[i].Y-s[i-1].Y))
		if s[i].Light > 0 && s[i-1].Light > 0 {
			lit += long
		} else {
			dark += long
		}
	}
	unit, _, _ := sight.At([3]float64{1, 0, 0})
	unit *= oscilloscope.PictureHalf(insideAspect)
	if want := (1 + math.Sqrt(0.5)) * unit; math.Abs(lit-want) > 1e-5 {
		t.Errorf("%v of it is lit, want %v", lit, want)
	}
	if want := unit; math.Abs(dark-want) > 1e-5 {
		t.Errorf("the beam goes %v dark, want %v", dark, want)
	}
}

func TestWhatHasNoLine(t *testing.T) {
	sight := sightTest()
	for _, fig := range []Figure{{}, {Kind: FigureLines, Points: make([][3]float64, 4)}, {Kind: FigurePath, Points: make([][3]float64, 1)}} {
		if s, drawn := OscilloscopeLine(nil, fig, &sight); drawn || len(s) > 0 {
			t.Errorf("%v has a line", fig)
		}
	}
}

// Each model that can stand inside either has a line or is a solid or a picture.
func TestTheLinesOfTheModelsInside(t *testing.T) {
	without := map[string]bool{}
	for _, model := range InsideModels("") {
		if GridPathed(model) {
			continue
		}
		run := NewInsideModel(model)
		frame := gridModelTone(1)
		frame.Rows, frame.Seconds, frame.Picture = turnIdentity, 1./60, InsideNoPicture
		run.Set(InsideKnob(model))
		fig := run.Next(frame, InsideKnob(model))
		sight := InsideSightOf(turnIdentity, run.Fit(), InsideEye)
		s, drawn := OscilloscopeLine(nil, fig, &sight)

		if !drawn {
			without[model] = true
		}
		for _, p := range s {
			if p.Light < 0 || p.Light > 1 {
				t.Errorf("%s is %v bright", model, p.Light)
				break
			}
		}
		if len(s) > 200000 {
			t.Errorf("%s has %d places", model, len(s))
		}
	}
	t.Log("without a line:", without)
	if without["globe"] || !without["mandelbulb"] {
		t.Error("the globe has a line and the Mandelbulb none")
	}
}

func TestTheWholeGraticuleIsInTheScene(t *testing.T) {
	for _, aspect := range []float64{0.5, 1, 1.1, 1.25, 1.6, 3} {

		high := OscilloscopeScale(aspect) * min(aspect, 1) // half its height, in halves of the scene's height
		if wide := high * oscilloscope.HalfWide / aspect; high > XYScale+1e-9 || wide > XYScale+1e-9 || max(high, wide) < XYScale-1e-9 {
			t.Errorf("at %v it takes up %v by %v", aspect, wide, high)
		}
	}
}

// The Oscilloscope takes none of the XY Scope's knobs, which would move them on the panel
// (bankSharedSlots).
func TestTheOscilloscopeSharesNoKnob(t *testing.T) {
	others := map[string]string{}
	for _, m := range modelsByKey {
		for _, k := range m.Knobs {
			if m.Key != OscilloscopeModel {
				others[k.ID] = m.Key
			}
		}
	}
	for _, k := range modelOscilloscope.Knobs {
		if of := others[k.ID]; of != "" {
			t.Errorf("%s is %s's too", k.ID, of)
		}
	}
}
