package rackhost

import (
	"bytes"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// levelsControls gives r the Levels' controls while the catalog is from before them, and
// a clock of its own.
func levelsControls(r *Rack) (now *time.Time) {
	for id, def := range map[string]string{
		attractor.LevelsInvert: "0", "vfx-lev-brt": "0", "vfx-lev-con": "1", "vfx-lev-gam": "1", "vfx-lev-stp": "32", "vfx-lev-col": "1",
	} {
		if _, ok := r.byID[id]; !ok {
			r.byID[id] = len(r.ctls)
			r.ctls = append(r.ctls, racktui.Control{ControlInfo: controlspec.ControlInfo{ID: id, Min: -1, Max: 32, Step: 0.01}, Value: def})
		}
	}
	at := time.Now()
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sound.now = func() time.Time { return at }
	return &at
}

func TestTheLevelsChangeWhatReadsTheCamera(t *testing.T) {
	r, v := pictureTurned(t)
	now := levelsControls(r)
	if f := r.pictureNow(); f != v.frame {
		t.Error("at rest the picture is not the one that came")
	}
	if r.modRow("vfx-lev-brt") >= 0 {
		t.Error("the levels have rows at rest")
	}
	set(t, r, attractor.LevelsInvert, "1")
	r.pictureNow()
	*now = now.Add(time.Second)
	if got, want := r.pictureNow().Pix[:4], []byte{255, 55, 255, 255}; !bytes.Equal(got, want) {
		t.Errorf("the negative of %v is %v", v.frame.Pix[:4], got)
	}
	if r.modRow("vfx-lev-brt") < 0 {
		t.Error("the levels have no rows with INVERT up")
	}
	set(t, r, attractor.LevelsInvert, "0")
	r.pictureNow()
	*now = now.Add(time.Second)
	if f := r.pictureNow(); f != v.frame {
		t.Error("back at rest the picture is not the one that came")
	}
}

// A square of 10 a second on INVERT makes at most three flashes in any second.
func TestAFastInvertDoesNotFlash(t *testing.T) {
	r, _ := pictureTurned(t)
	now := levelsControls(r)
	var turns []int
	way, was := 0, int(r.pictureNow().Pix[1])
	for i := range 240 {
		set(t, r, attractor.LevelsInvert, []string{"1", "0"}[i/3%2])
		*now = now.Add(time.Second / 60)
		g := int(r.pictureNow().Pix[1])
		if g > was && way <= 0 || g < was && way >= 0 {
			way = 1
			if g < was {
				way = -1
			}
			turns = append(turns, i)
		}
		was = g
	}
	if len(turns) < 5 {
		t.Fatalf("it turns %d times only", len(turns))
	}
	for i := 6; i < len(turns); i++ {
		if turns[i]-turns[i-6] < 60 {
			t.Errorf("three flashes and a half within a second, from picture %d on", turns[i-6])
		}
	}
}
