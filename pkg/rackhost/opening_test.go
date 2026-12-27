package rackhost

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

func openingRack(t *testing.T) *Rack {
	t.Helper()
	r, err := New()
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func srcMap(r *Rack) string { return r.value("gradient-source") + "," + r.value("gradient-colors") }

// A model chosen by hand opens in its own colors. A link from before there was
// an opening view shows it in the ones it always had.
func TestOpeningColors(t *testing.T) {
	r := openingRack(t)
	if err := r.ModelSelect("lorenz"); err != nil {
		t.Fatal(err)
	}
	if got := srcMap(r); got != "2,8" {
		t.Errorf("chosen, Lorenz is colored %s, want 2,8", got)
	}
	for link, want := range map[string]string{
		"lorenz&zm=3":           "2,2",
		"lorenz&zm=3&op=1":      "2,8",
		"lorenz":                "2,8",
		"lorenz&gs=1&gc=4":      "1,4",
		"lorenz&op=1&gs=1&gc=4": "1,4",
	} {
		if _, _, _, err := r.LinkLoad(link, false); err != nil {
			t.Fatal(link, err)
		}
		if got := srcMap(r); got != want {
			t.Errorf("%s is colored %s, want %s", link, got, want)
		}
	}
	// The next model chosen by hand opens again.
	if _, _, _, err := r.LinkLoad("lorenz&zm=3", false); err != nil {
		t.Fatal(err)
	}
	if err := r.ModelSelect("aizawa"); err != nil {
		t.Fatal(err)
	}
	if got := srcMap(r); got != "2,8" {
		t.Errorf("chosen after an old link, Aizawa is colored %s, want 2,8", got)
	}
}

// A scene's models are as they were when it was made.
func TestOpeningNever(t *testing.T) {
	r := openingRack(t)
	r.OpeningNever()
	if err := r.ModelSelect("lorenz"); err != nil {
		t.Fatal(err)
	}
	if got := srcMap(r); got != "2,2" {
		t.Errorf("in a scene Lorenz is colored %s, want 2,2", got)
	}
}

// A model that is held still opens in its pose, and not face-on for being still.
func TestAStillModelOpensInItsPose(t *testing.T) {
	r := newRack(t)
	const model = "ruttetra"
	set(t, r, r.modelControl(), model)
	scenePicture(t, r, 80, 60)
	if want, _ := attractor.OpeningPose(model, false); r.scene.angle != want || want == [3]float64{} {
		t.Errorf("%s opens at %v, want %v", model, r.scene.angle, want)
	}
}
