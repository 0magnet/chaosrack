package rackhost

import (
	"bytes"
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// switchGiven has r know the switch id while the catalog is from before it.
func switchGiven(r *Rack, id string) {
	if _, ok := r.byID[id]; !ok {
		r.byID[id] = len(r.ctls)
		c := racktui.Control{Value: "0"}
		c.ID, c.IsSwitch = id, true
		r.ctls = append(r.ctls, c)
	}
}

// insideThin has the lines of the model inside one pixel across.
func insideThin(r *Rack) {
	r.mu.Lock()
	r.videoIn.inside.thick = 1
	r.mu.Unlock()
}

func insideLit(pix []byte) (n int) {
	for i := 0; i < len(pix); i += 4 {
		if pix[i]|pix[i+1]|pix[i+2] != 0 {
			n++
		}
	}
	return n
}

// The lines of a globe that turns inside the Video Cube open a porthole on the video that
// colors them, which has the video as it is now all over.
func TestThePortholeInside(t *testing.T) {
	for _, by := range []string{"persist-trail", "persist-model"} {
		for _, faces := range []string{"1", "2"} {
			r := insideRack(t, "globe", "mode-select", attractor.VideoCubeModel, attractor.VideoCubeFaces, faces)
			insidePicture(t, r)
			r.mu.Lock()
			r.videoChannelsFill(attractor.VideoChannelSources{1: "TEST1"})
			r.mu.Unlock()
			insidePicture(t, r)
			set(t, r, "gradient-source", "14")
			insideThin(r)
			lines := insideLit(insideDrawn(r))
			set(t, r, by, "1")
			turned := func(from int) (pix []byte) {
				for deg := from; deg < from+14; deg += 2 {
					r.mu.Lock()
					r.insideTurn(attractor.InsideY, float64(deg))
					r.mu.Unlock()
					pix = insideDrawn(r)
				}
				return pix
			}
			swept := turned(0)
			if n := insideLit(swept); n < 2*lines {
				t.Errorf("%s, faces %s: %d are lit after a turn, and %d in the lines", by, faces, n, lines)
			}
			set(t, r, "rainbow-freq", "3")
			other, same := insideDrawn(r), 0
			for i := 0; i < len(other); i += 4 {
				if bytes.Equal(other[i:i+3], swept[i:i+3]) && other[i]|other[i+1]|other[i+2] != 0 {
					same++
				}
			}
			if same > insideLit(other)/2 {
				t.Errorf("%s, faces %s: %d of %d lit ones have the picture as it was", by, faces, same, insideLit(other))
			}
			set(t, r, by, "0")
			if n := insideLit(insideDrawn(r)); n > lines*3/2 {
				t.Errorf("%s, faces %s: %d are still lit with it off", by, faces, n)
			}
		}
	}
}

// With SRC on anything else the lines are kept as they were drawn.
func TestTheLinesInsideAreKept(t *testing.T) {
	r := insideRack(t, "globe", "mode-select", "video")
	insidePicture(t, r)
	set(t, r, "gradient-source", "2")
	insideThin(r)
	lines := insideLit(insideDrawn(r))
	set(t, r, "persist-trail", "1")
	pix := insideDrawn(r)
	for deg := 2; deg < 14; deg += 2 {
		r.mu.Lock()
		r.insideTurn(attractor.InsideY, float64(deg))
		r.mu.Unlock()
		pix = insideDrawn(r)
	}
	if n := insideLit(pix); n < 2*lines {
		t.Errorf("%d are lit after a turn, and %d in the lines", n, lines)
	}
}

// SRC's N inverts the half of the model inside that is turned away.
func TestTheBackOfTheModelInsideIsNegative(t *testing.T) {
	r := insideRack(t, "globe", "mode-select", attractor.VideoCubeModel, attractor.VideoCubeFaces, "2")
	switchGiven(r, "back-negative-sw")
	insidePicture(t, r)
	set(t, r, "gradient-source", "2")
	insideThin(r)
	was := insideDrawn(r)
	set(t, r, "back-negative-sw", "1")
	now, changed, kept := insideDrawn(r), 0, 0
	for i := 0; i < len(was); i += 4 {
		switch {
		case was[i]|was[i+1]|was[i+2] == 0 && now[i]|now[i+1]|now[i+2] == 0:
		case bytes.Equal(was[i:i+3], now[i:i+3]):
			kept++
		default:
			changed++
		}
	}
	if lo, hi := min(changed, kept), max(changed, kept); lo == 0 || hi > 3*lo {
		t.Errorf("%d are inverted and %d are not", changed, kept)
	}
}

// screenDrag presses at part fy of the height of screen k, in its middle, and drags by dx, dy of the picture.
func screenDrag(t *testing.T, r *Rack, k panelCanvas, fy, dx, dy float64) {
	t.Helper()
	i := canvasOf(t, r, k)
	r.mu.Lock()
	it := r.pic.Items[i]
	r.mu.Unlock()
	x, y := it.X+it.W/2, it.Y+it.H*fy
	for _, s := range []struct {
		x, y float64
		kind string
	}{{x, y, "click"}, {x + dx/2, y + dy/2, "drag"}, {x + dx, y + dy, "drag"}, {x + dx, y + dy, "release"}} {
		if err := r.Act(0, s.x, s.y, s.kind, 0); err != nil {
			t.Fatal(err)
		}
	}
}

func TestAHandOnTheScreensTurnsWhatTheyShow(t *testing.T) {
	r := insideRack(t, "globe", "mode-select", attractor.VideoCubeModel, attractor.VideoCubeFaces, "0", "auto-rotate", "0")
	insidePicture(t, r)
	inside := func() (out [3]float64) {
		r.mu.Lock()
		defer r.mu.Unlock()
		for i, id := range attractor.InsideAngles {
			out[i] = r.number(id)
		}
		return out
	}
	model := func() [3]float64 {
		r.scene.mu.Lock()
		defer r.scene.mu.Unlock()
		return r.scene.angle
	}
	tv, monitor := panelCanvas{kind: canvasModule, id: attractor.VideoScreen}, panelCanvas{kind: canvasView}
	wasInside, wasModel := inside(), model()
	screenDrag(t, r, tv, 0.5, 30, 0)
	if inside() == wasInside || model() != wasModel {
		t.Errorf("a drag on the TV has the globe at %v and the cube at %v", inside(), model())
	}
	wasInside = inside()
	screenDrag(t, r, monitor, 0.5, 30, 0)
	if inside() != wasInside || model() == wasModel {
		t.Errorf("a drag on the monitor has the globe at %v and the cube at %v", inside(), model())
	}
	// At the rim it rolls about the screen's own axis.
	set(t, r, "mode-select", "globe")
	scenePicture(t, r, 80, 60)
	r.scene.mu.Lock()
	r.scene.angle = [3]float64{}
	r.scene.mu.Unlock()
	screenDrag(t, r, monitor, 0.25, 20, 5)
	if a := model(); math.Abs(a[0]) > 1e-9 || math.Abs(a[1]) > 1e-9 || a[2] == 0 {
		t.Errorf("a drag at the rim has it at %v", a)
	}
}

// Video is flat on the screens and stays so.
func TestAHandDoesNotTurnFlatVideo(t *testing.T) {
	r, _ := pictureTurned(t)
	set(t, r, "mode-select", "video", "auto-rotate", "0")
	scenePicture(t, r, 80, 60)
	r.scene.mu.Lock()
	was := r.scene.angle
	r.scene.mu.Unlock()
	for _, k := range []panelCanvas{{kind: canvasModule, id: attractor.VideoScreen}, {kind: canvasView}} {
		screenDrag(t, r, k, 0.5, 30, 0)
		r.scene.mu.Lock()
		if r.scene.angle != was {
			t.Errorf("a drag on %+v turns it to %v", k, r.scene.angle)
		}
		r.scene.mu.Unlock()
	}
}

// A model by itself that is colored by the video opens one too, with TRAIL's persist on.
func TestThePortholeOfTheModelOnTheScene(t *testing.T) {
	r, _ := pictureTurned(t)
	set(t, r, "mode-select", "globe", "gradient-source", "14", "auto-rotate", "0")
	lit := func() (n int) {
		img := scenePicture(t, r, 160, 120).Px
		for i := 0; i < len(img); i += 3 {
			if img[i] > 60 || img[i+1] > 60 || img[i+2] > 60 {
				n++
			}
		}
		return n
	}
	lines := lit()
	set(t, r, "persist-trail", "1")
	n := 0
	for range 12 {
		r.scene.mu.Lock()
		r.scene.angle[1] += 0.03
		r.scene.mu.Unlock()
		n = lit()
	}
	if n < lines*5/4 {
		t.Errorf("%d are lit after a turn, and %d in the lines", n, lines)
	}
	set(t, r, "persist-trail", "0")
	if now := lit(); now > lines*11/10 {
		t.Errorf("%d are lit with it off, and %d in the lines", now, lines)
	}
}
