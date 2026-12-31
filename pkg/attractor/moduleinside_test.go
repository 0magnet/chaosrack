package attractor

import (
	"math"
	"slices"
	"testing"
)

func insideNear(a, b [3]float64) bool {
	for i := range 3 {
		if math.Abs(a[i]-b[i]) > 1e-9 {
			return false
		}
	}
	return true
}

func TestInsideModelsAreSeveralAndNoneShowsThePicture(t *testing.T) {
	all := InsideModels("")
	if len(all) < 60 {
		t.Errorf("only %d models can be the picture", len(all))
	}
	for _, key := range []string{"lorenz", "mandelbulb", "globe", "takens", "spectrogram", "recurrence", "rta", "xfer"} {
		if !slices.Contains(all, key) {
			t.Errorf("%s cannot be the picture", key)
		}
	}
	for _, key := range []string{modelVideo.Key, modelRuttEtra.Key, "colorcloud", "terminal"} {
		if slices.Contains(all, key) {
			t.Errorf("%s can be the picture", key)
		}
	}
	for _, g := range InsideGroups {
		if got := InsideModels(g.Label); !slices.Equal(got, g.Models) {
			t.Errorf("%s has %v, want %v", g.Label, got, g.Models)
		}
	}
}

// With FRAME on rack, what the picture shows, put on the turned plane, stands in the
// rack as it does on a plane that is not turned.
func TestInsideStandsStillInTheRack(t *testing.T) {
	outer := TurnOf([3]float64{0.4, -0.9, 0.2})
	at := [3]float64{0.3, -0.5, 0.8}
	v := InsideView{Angles: [3]float64{20, 30, 40}, Size: 100, ByRack: true}
	still := v.Turn("globe", turnIdentity).Of(at)
	if got := outer.Of(v.Turn("globe", outer).Of(at)); !insideNear(got, still) {
		t.Errorf("on rack it stands at %v on the turned plane, want %v", got, still)
	}
	v.ByRack = false
	if got := v.Turn("globe", outer).Of(at); !insideNear(got, still) {
		t.Errorf("on picture it is at %v in the picture, want %v", got, still)
	}
}

// A flat analyzer fills the picture straight on, however what shows it is turned.
func TestASheetInsideIsSeenStraightOn(t *testing.T) {
	v := InsideView{Size: 100, ByRack: true}
	at := [3]float64{0.3, -0.5, 0}
	if got := v.Turn("spectrogram", TurnOf([3]float64{0.4, -0.9, 0.2})).Of(at); !insideNear(got, at) {
		t.Errorf("%v of the sheet is at %v", at, got)
	}
}

func TestInsideSize(t *testing.T) {
	fit := GridModelFit{Reach: 2, Half: [2]float64{1, 3}}
	if got := (InsideView{Size: 200}).Fit("globe", fit); got.Reach != 1 || got.Half != [2]float64{0.5, 1.5} {
		t.Errorf("twice as large it is framed by %+v", got)
	}
}
