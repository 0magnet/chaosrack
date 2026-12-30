package attractor

import (
	"fmt"
	"math"
	"testing"
)

const insideTestRate = 24000

// insideSheetPlayed is model inside after seconds of a tone of amplitude, in frames as a
// screen has them.
func insideSheetPlayed(t *testing.T, model string, seconds, hz, amplitude float64) *insideSheet {
	t.Helper()
	g := NewInsideModel(model)
	s, ok := g.Sound.(*insideSheet)
	if !ok {
		t.Fatalf("%s is no sheet", model)
	}
	const frames = 60
	x, at := make([]float32, insideTestRate/frames), 0
	f := &GridModelFrame{Seconds: 1. / frames, Rate: insideTestRate, Trail: 2, Steps: 1, Scale: 1}
	for range int(seconds * frames) {
		for i := range x {
			x[i] = float32(amplitude * math.Sin(2*math.Pi*hz*float64(at)/insideTestRate))
			at++
		}
		f.Fresh = [4][]float32{x, x, nil, nil}
		if fig := g.Next(f, InsideKnob(model)); fig.Surface == nil {
			t.Fatalf("%s has no surface", model)
		}
	}
	return s
}

// The Rutt-Etra lifts its lines by a picture's brightness, so a louder place has to be
// brighter, whatever the two levels are.
func TestTheSheetsColorsGetBrighterWithTheLevel(t *testing.T) {
	bright := func(c [4]uint8) float64 {
		return 0.299*float64(c[0]) + 0.587*float64(c[1]) + 0.114*float64(c[2])
	}
	for i := 1; i < len(insideSheetColors); i++ {
		if a, b := bright(insideSheetColors[i-1]), bright(insideSheetColors[i]); b < a-0.8 || i >= 8 && b <= bright(insideSheetColors[i-8]) {
			t.Errorf("level %d is %.1f bright and level %d %.1f", i-1, a, i, b)
		}
	}
	if low, high := bright(insideSheetColors[0]), bright(insideSheetColors[255]); low > 2 || high < 230 {
		t.Errorf("they go from %.1f to %.1f", low, high)
	}
}

func TestTheSheetsFillThePicture(t *testing.T) {
	const aspect = float64(InsideWide) / InsideHigh
	for model := range insideSheetReaders {
		if !InsideStands(model) || GridModelStands(model) {
			t.Errorf("%s stands inside: %v, in a cell: %v", model, InsideStands(model), GridModelStands(model))
		}
		g := NewInsideModel(model)
		g.Next(&GridModelFrame{Rate: insideTestRate}, InsideKnob(model))
		if got := g.Fit().Span(aspect); math.Abs(got-1) > 1e-9 {
			t.Errorf("the picture of %s is %v of the sheet high", model, got)
		}
	}
}

// A tone is one bright row at its pitch, that reaches from the right as far as it has
// sounded, and it is as near in the depth.
func TestTheSpectrogramInsideHasTheTone(t *testing.T) {
	const hz, seconds = 3000, 4
	s := insideSheetPlayed(t, modelSpectrogram.Key, seconds, hz, 0.5)
	across, up := s.size()
	peak := 0
	for y := range up {
		if s.levels[s.place(across-20, y)] > s.levels[s.place(across-20, peak)] {
			peak = y
		}
	}
	if want := up - hz*up/(insideTestRate/2); peak < want-3 || peak > want+3 {
		t.Errorf("the tone is in row %d, want %d", peak, want)
	}
	if s.levels[s.place(20, peak)] != 0 {
		t.Error("the tone is on the picture from before it sounded")
	}
	y := 1 - 2*float64(peak)/float64(up)
	on, _ := s.SpotSeen(0.95, y)
	off, _ := s.SpotSeen(0.95, y-0.3)
	if on[2] < off[2]+0.4 {
		t.Errorf("the tone stands at %v and beside it is %v", on[2], off[2])
	}
}

// The columns are colored by level alone, so C has no dashes that would be ridges.
func TestTheNotesInsideHaveNoMarks(t *testing.T) {
	ctl := NewSpectroControls()
	ctl.Set("spect-axis", 1)
	defer NewSpectroControls().Apply()
	ctl.Apply()
	f := SpectroFeed{Relief: true}
	f.Reset(SpectroSize())
	f.Add(make([]float32, insideTestRate), insideTestRate)
	f.Step(ctl, insideLevel)
	for _, col := range f.queue {
		for i := 0; i < len(col); i += 4 {
			if col[i] != 0 {
				t.Fatalf("silence is lit at row %d", i/4)
			}
		}
	}
}

// Every sheet has more on it with a sound than without one, and all but the Transfer
// Function, which draws where its coherence of 0 is, are then dark.
func TestTheSheetsHear(t *testing.T) {
	for model := range insideSheetReaders {
		lit := map[float64]int{}
		for _, amplitude := range []float64{0, 0.5} {
			for _, v := range insideSheetPlayed(t, model, 2, 440, amplitude).levels {
				if v > 60 {
					lit[amplitude]++
				}
			}
		}
		if silent := lit[0]; lit[0.5] < silent+50 || silent > 0 && model != modelTransfer.Key {
			t.Errorf("%s has %d places lit with a tone and %d in silence", model, lit[0.5], silent)
		}
	}
}

// Another copy of the knobs that sets the transform does not hide the change from the
// model's own.
func TestTwoSpectrogramsBothSeeTheTransformChange(t *testing.T) {
	a, b := NewSpectroControls(), NewSpectroControls()
	defer NewSpectroControls().Apply()
	a.Apply()
	b.Apply()
	for _, c := range []*SpectroControls{a, b} {
		c.Set("spect-dft", 5)
		if !c.Apply() {
			t.Error("one did not see it")
		}
		if c.Apply() {
			t.Error("one saw it twice")
		}
	}
}

func BenchmarkInsideSpectrogram(b *testing.B) {
	for _, axis := range []string{"hertz", "notes"} {
		for _, deep := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s deep=%v", axis, deep), func(b *testing.B) { insideSpectrogramBench(b, axis == "notes", deep) })
		}
	}
}

func insideSpectrogramBench(b *testing.B, notes, deep bool) {
	knob := func(id string) float64 {
		if id == "spect-axis" && notes {
			return 1
		}
		return InsideKnob(modelSpectrogram.Key)(id)
	}
	g := NewInsideModel(modelSpectrogram.Key)
	x := make([]float32, 48000/60)
	for i := range x {
		x[i] = float32(math.Sin(float64(i) / 9))
	}
	f := &GridModelFrame{Seconds: 1. / 60, Rate: 48000, Fresh: [4][]float32{x, x, nil, nil}}
	var d InsideDepth
	for b.Loop() {
		g.Next(f, knob)
		if !deep {
			continue
		}
		d.Begin(InsideSightOf(turnIdentity, g.Fit(), InsideEye))
		d.Model(g)
	}
}

// The picture of the spectrogram is written round and round, and the sheet's faces show it
// from its oldest column to its newest, with only the new ones said to have changed.
func TestTheSpectrogramInsideGoesRound(t *testing.T) {
	s := newInsideSheet(modelSpectrogram.Key)
	s.rolling()
	col := func(level byte) []byte {
		out := make([]byte, 4*insideSheetHigh)
		for i := range out {
			out[i] = level
		}
		return out
	}
	for k := range insideSheetWide + 100 {
		s.scroll([][]byte{col(byte(k % 251))})
		if s.surface.PicRows != [2]int{k % insideSheetWide, k%insideSheetWide + 1} {
			t.Fatalf("column %d changed the rows %v", k, s.surface.PicRows)
		}
	}
	for _, x := range []int{0, insideSheetWide - 101, insideSheetWide - 100, insideSheetWide - 1} {
		if got, want := int(s.levels[s.place(x, 7)]), (x+100)%251; got != want {
			t.Errorf("%d from the left is %d, want %d", x, got, want)
		}
	}
	s.scroll([][]byte{col(1), col(2)})
	if s.surface.PicRows != [2]int{100, 102} {
		t.Errorf("two columns changed the rows %v", s.surface.PicRows)
	}
	s.rolling()
	if s.surface.PicRows != [2]int{} {
		t.Error("a new picture says that only some of it changed")
	}
	v := s.surface.Verts
	if left, right := v[0], v[4*5+5]; left != -float32(s.half[0]) || right != float32(s.half[0]) || v[5] != v[4*5] {
		t.Errorf("the faces go from %v to %v and from %v to %v", left, v[5], v[4*5], right)
	}
}
