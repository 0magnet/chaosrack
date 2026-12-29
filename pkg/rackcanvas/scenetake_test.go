package rackcanvas

import (
	"errors"
	"image"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/framestats"
)

// The pane left black for a model that the front end shows itself is drawn once, and
// again for a picture, for an error and for the end of either.
func TestThePaneUnderTheFrontEndsModelIsDrawnOnce(t *testing.T) {
	c := canvasNew(t)
	c.sceneOn = true
	size := image.Pt(1200, 700)
	c.Draw(size, 1)
	if c.scenePane.Empty() {
		t.Fatal("there is no pane")
	}
	drawn := func() bool {
		for _, r := range c.Draw(size, 1) {
			if r.Overlaps(c.scenePane) {
				return true
			}
		}
		return false
	}
	drawn()
	picture := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for i, step := range []struct {
		name string
		img  *image.RGBA
		err  error
		want bool
	}{
		{"no picture", nil, nil, false},
		{"none again", nil, nil, false},
		{"a picture", picture, nil, true},
		{"another", picture, nil, true},
		{"the picture gone", nil, nil, true},
		{"an error", nil, errors.New("no"), true},
		{"the same error", nil, errors.New("no"), false},
		{"the error over", nil, nil, true},
		{"none after it", nil, nil, false},
	} {
		c.SceneTake(step.img, step.err)
		if got := drawn(); got != step.want {
			t.Errorf("%d, %s: drawn %v, want %v", i, step.name, got, step.want)
		}
	}
}

// A frame of the model that the front end draws is counted though the panel presents
// none, and one that both have is counted once.
func TestTheFrontEndsFramesOfTheModelAreCounted(t *testing.T) {
	var stats framestats.Recorder
	shown := framesShown{stats: &stats, timing: &timingMeter{}}
	at, counted := time.Unix(100, 0), 0
	look := func(after time.Duration, model *sceneResult, presented, want bool) {
		t.Helper()
		at = at.Add(after)
		if model != nil {
			shown.modelTake(*model)
		}
		was := shown.at
		shown.look(at, presented)
		if got := shown.at != was; got != want {
			t.Errorf("counted %v, want %v", got, want)
		} else if got {
			counted++
		}
	}
	drawn := &sceneResult{}
	look(time.Second, nil, false, false)
	look(time.Second, drawn, false, true)
	look(time.Second, nil, false, false)
	look(time.Second, drawn, true, true)
	look(frameGap/4, nil, true, false)
	look(time.Second, &sceneResult{err: errors.New("no")}, false, false)
	look(time.Second, nil, true, true)
	if counted != 3 {
		t.Errorf("%d frames, want 3", counted)
	}
}
