package rackhost

import (
	"math"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// cubeCameraBench is the globe in the Video Cube with FACES on held, seen from the pose
// that turned puts it at, and the module's controls.
func cubeCameraBench(t *testing.T) (r *Rack, turned func(deg [3]float64), outer func() attractor.Turn) {
	t.Helper()
	r = insideRack(t, "globe", "mode-select", attractor.VideoCubeModel, attractor.VideoCubeFaces, "2", "auto-rotate", "0")
	give := func(id string) {
		if _, ok := r.byID[id]; ok { // or the catalog is from before them
			return
		}
		d := attractor.ModuleControl(id)
		c := racktui.Control{ControlInfo: controlspec.ControlInfo{ID: id, Min: d.Min, Max: d.Max, Step: d.Step, IsSelect: d.IsSelect}, Value: d.SelectDef}
		for _, o := range d.Options {
			c.Options = append(c.Options, o.Value)
		}
		r.byID[id] = len(r.ctls)
		r.ctls = append(r.ctls, c)
	}
	give(attractor.CubeCameraScreen)
	for i := range 3 {
		give(attractor.CubeCameraAngles[i])
		give(attractor.CubeCameraRates[i])
	}
	turned = func(deg [3]float64) {
		r.scene.mu.Lock()
		defer r.scene.mu.Unlock()
		r.mu.Lock()
		defer r.mu.Unlock()
		for i := range deg {
			r.viewAngle[i] = deg[i] * math.Pi / 180
			r.scene.angle[i] = r.viewAngle[i]
		}
		r.scene.posed = attractor.VideoCubeModel
	}
	outer = func() attractor.Turn {
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.insideOuter()
	}
	return r, turned, outer
}

func turnsAlike(a, b attractor.Turn) bool {
	for i := range 3 {
		for j := range 3 {
			if math.Abs(a[i][j]-b[i][j]) > 1e-4 {
				return false
			}
		}
	}
	return true
}

func TestTheFacesHoldThePictureFromTheCamera(t *testing.T) {
	r, turned, outer := cubeCameraBench(t)
	skin := func() []float32 {
		v, _, _ := r.skinMesh(attractor.VideoCubeModel, 0)
		return v
	}
	apart := func(a, b []float32) (most float64) {
		for i := range a {
			most = max(most, math.Abs(float64(a[i]-b[i])))
		}
		return most
	}
	turned([3]float64{-25, 35, 0})
	from, window := outer(), skin()
	turned([3]float64{-25, 80, 0})
	if turnsAlike(outer(), from) || apart(skin(), window) < 0.01 {
		t.Fatal("window does not follow the cube")
	}
	turned([3]float64{-25, 35, 0})
	set(t, r, attractor.VideoCubeFaces, "4")
	outer()
	turned([3]float64{-25, 80, 0})
	if !turnsAlike(outer(), from) || apart(skin(), window) > 1e-3 {
		t.Error("held follows the cube")
	}
	if link := r.LinkNow(); !strings.Contains(link, attractor.LinkCubeCamera+"=-25,35,0") {
		t.Errorf("the link is %s", link)
	}
	set(t, r, attractor.CubeCameraY, "90")
	if turnsAlike(outer(), from) || apart(skin(), window) < 0.01 {
		t.Error("its knob does not move the camera")
	}
}

func TestTheCameraGoesOnByItsSpeedAndTheSceneIsWhatItSees(t *testing.T) {
	r, turned, outer := cubeCameraBench(t)
	turned([3]float64{-25, 35, 0})
	set(t, r, attractor.VideoCubeFaces, "4")
	outer()
	set(t, r, attractor.CubeCameraRateY, "0.5")
	r.mu.Lock()
	r.insideAnglesTurn(1)
	at := r.knob(attractor.CubeCameraY)
	r.mu.Unlock()
	if want := attractor.AngleTurned(35, 0.5, 1); math.Abs(at-want) > 0.01 {
		t.Errorf("after a second it is at %v, want %v", at, want)
	}
	set(t, r, attractor.CubeCameraRateY, "0")
	shown := func() attractor.Turn {
		if _, err := r.SceneFrame(64, 48); err != nil {
			t.Fatal(err)
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		return attractor.Turn(poseOf(r.viewAngle))
	}
	room := attractor.TurnOf([3]float64{-25 * degree, 35 * degree, 0})
	if got := shown(); !turnsAlike(got, room) {
		t.Errorf("the room has the cube at %v", got)
	}
	set(t, r, attractor.CubeCameraScreen, attractor.CubeCameraSeen)
	if got := shown(); !turnsAlike(got, outer()) || turnsAlike(got, room) {
		t.Errorf("the camera has it at %v", got)
	}
	for _, a := range []struct {
		kind string
		x    float64
	}{{"down", 32}, {"move", 42}, {"up", 42}} {
		if err := r.SceneAct(64, 48, 1, a.x, 24, a.kind, 0); err != nil {
			t.Fatal(err)
		}
	}
	if r.number(attractor.CubeCameraY) == at {
		t.Error("a drag does not move the camera")
	}
	set(t, r, attractor.CubeCameraScreen, "room")
	if got := shown(); !turnsAlike(got, room) {
		t.Errorf("that drag turned the cube to %v", got)
	}
}

func TestALinkPlacesTheCamera(t *testing.T) {
	r, _, _ := cubeCameraBench(t)
	link := attractor.VideoCubeModel + "&ivm=globe&ar=0&p.faces=4&" + attractor.LinkCubeCamera + "=-25,35,0&rot=335,80,0"
	if _, skipped, _, err := r.LinkLoad(link, false); err != nil || len(skipped) > 0 {
		t.Fatal(skipped, err)
	}
	if now := r.LinkNow(); !strings.Contains(now, attractor.LinkCubeCamera+"=-25,35,0") {
		t.Errorf("the link is %s", now)
	}
}
