package rackhost

import (
	"bytes"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// videoSolidRack is a rack on the Video Solids with a channel on each face, and with the
// knobs that its catalog may not have yet.
func videoSolidRack(t *testing.T, pairs ...string) *Rack {
	t.Helper()
	r := insideRack(t, "globe")
	for _, k := range attractor.ModelOf(attractor.VideoCubeModel).Knobs {
		if i, ok := r.byID[k.ID]; ok {
			r.ctls[i].Max = max(r.ctls[i].Max, float64(k.Max)) // CHAN went to 6
			continue
		}
		r.byID[k.ID] = len(r.ctls)
		r.ctls = append(r.ctls, racktui.Control{ControlInfo: controlspec.ControlInfo{ID: k.ID, Module: modelModule, Min: float64(k.Min), Max: float64(k.Max), Step: float64(k.Step), Def: float64(k.Def)}, Value: strconv.FormatFloat(float64(k.Def), 'f', -1, 32)})
	}
	r.grid.offline = true
	set(t, r, append([]string{"mode-select", attractor.VideoCubeModel, "auto-rotate", "0", attractor.VideoCubeFaces, "3"}, pairs...)...)
	return r
}

func videoSolidShow(t *testing.T, r *Rack, name string) *rackpic.Image {
	t.Helper()
	var m *rackpic.Image
	for range 3 {
		m = scenePicture(t, r, 900, 700)
	}
	if dir := os.Getenv("CUBE_OUT"); dir != "" {
		pictureKeep(t, dir+"/"+name+".png", m)
	}
	return m
}

// Every position of SOLID looks different, its knobs do something there, and the
// cameras and the window are on the faces of each solid.
func TestTheVideoSolidsInTheWindow(t *testing.T) {
	r := videoSolidRack(t)
	before := videoSolidShow(t, r, "solid-0")
	differ := func(name string) {
		now := videoSolidShow(t, r, name)
		if bytes.Equal(now.Px, before.Px) {
			t.Errorf("%s looks as the one before", name)
		}
		before = now
	}
	for _, kind := range []string{"1", "2", "3", "4", "5"} {
		set(t, r, attractor.VideoCubeSolid, kind, attractor.VideoCubeFaces, "3")
		differ("solid-" + kind)
		set(t, r, attractor.VideoCubeFaces, "1")
		differ("solid-" + kind + "-cameras")
		set(t, r, attractor.VideoCubeFaces, "2")
		differ("solid-" + kind + "-window")
	}
	set(t, r, attractor.VideoCubeFaces, "3", attractor.VideoCubeOpen, "0.5")
	differ("solid-5-open")
	set(t, r, attractor.VideoCubeOpen, "0", attractor.VideoCubeShatter, "0.5")
	differ("solid-5-shatter")
	set(t, r, attractor.VideoCubeShatter, "0")
	for _, kind := range []string{"6", "7", "8"} {
		set(t, r, attractor.VideoCubeSolid, kind, attractor.VideoCubeCount, "3")
		differ("free-" + kind + "-3")
		set(t, r, attractor.VideoCubeCount, "6")
		differ("free-" + kind + "-6")
	}
	set(t, r, attractor.VideoCubeShatter, "0.4")
	differ("free-8-shatter")
}

// A press on a channel that stands free puts it at the knobs, and with LAYER on inner the
// drag turns its model.
func TestAPressTakesAChannelThatStandsFree(t *testing.T) {
	r := videoSolidRack(t, attractor.VideoCubeSolid, "6", attractor.VideoCubeCount, "3")
	r.scene.mu.Lock()
	r.scene.angle = [3]float64{}
	r.scene.mu.Unlock()
	videoSolidShow(t, r, "press")
	act := func(x, y float64, kind string) {
		if err := r.SceneAct(900, 700, 1, x, y, kind, 0); err != nil {
			t.Fatal(err)
		}
	}
	r.mu.Lock()
	at := make([][2]float64, 3)
	for x := 0.; x < 900; x += 5 {
		if press, on := r.videoChannelPressed(900, 700, x, 350); on {
			at[r.videoChannels.at] = [2]float64{x + press.Away[0], 350 + press.Away[1]}
		}
	}
	r.mu.Unlock()
	for _, want := range []int{2, 0, 1} {
		act(at[want][0], at[want][1], "down")
		act(at[want][0], at[want][1], "up")
		r.mu.Lock()
		if now := r.videoChannels.at; now != want || r.videoIn.inside.model != attractor.VideoChannelsStart[want] {
			t.Errorf("a press at %v takes channel %d with %s", at[want], now+1, r.videoIn.inside.model)
		}
		r.mu.Unlock()
	}
	if _, ok := r.byID[attractor.InsideLayer]; !ok {
		t.Skip("no LAYER in this catalog")
	}
	set(t, r, attractor.InsideLayer, attractor.InsideLayerInner)
	act(at[2][0], at[2][1], "down")
	act(at[2][0]+20, at[2][1], "move")
	act(at[2][0]+20, at[2][1], "up")
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.videoChannels.at != 2 || r.value(attractor.InsideY) == "0" {
		t.Errorf("the drag left channel %d with Y at %s", r.videoChannels.at+1, r.value(attractor.InsideY))
	}
}

// Going out with SHATTER and back leaves the faces with the next channels, and a link
// says so. In the other positions of FACES it is the channel at the knobs that changes.
func TestShatterIsATransition(t *testing.T) {
	r := videoSolidRack(t)
	out := func() {
		for _, v := range []string{"0.5", "1", "0.5", "0"} {
			set(t, r, attractor.VideoCubeShatter, v)
			scenePicture(t, r, 90, 70)
		}
	}
	scenePicture(t, r, 90, 70)
	out()
	r.mu.Lock()
	if c := r.videoChannels.faces.Channels; len(c) != 6 || c[0] != 1 || c[5] != 0 {
		t.Errorf("the faces have %v", c)
	}
	r.mu.Unlock()
	if link := r.LinkNow(); !strings.Contains(link, "&"+attractor.LinkVideoPassed+"=1") {
		t.Errorf("the link is %s", link)
	}
	set(t, r, attractor.VideoCubeFaces, "1")
	scenePicture(t, r, 90, 70)
	out()
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.videoChannels.at != 1 || r.videoIn.inside.model != attractor.VideoChannelsStart[1] {
		t.Errorf("the faces show channel %d with %s", r.videoChannels.at+1, r.videoIn.inside.model)
	}
}

// Only the channels that are on a face are drawn, and one that is asked for.
func TestOnlyTheVideoChannelsShownAreDrawn(t *testing.T) {
	r := videoSolidRack(t, attractor.VideoCubeSolid, "6", attractor.VideoCubeCount, "2")
	for range 3 {
		scenePicture(t, r, 90, 70)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for i, k := range r.videoChannels.kept {
		if k != nil && (k.feed.inside.shown != nil) != (i < 2) {
			t.Errorf("channel %d: drawn is %v", i+1, k.feed.inside.shown != nil)
		}
	}
	if r.videoChannelPicture(4) != nil {
		t.Error("a channel that was not drawn has a picture")
	}
	r.videoChannelsAdvance()
	if r.videoChannelPicture(4) == nil || r.videoChannelPicture(15) != nil {
		t.Error("one that is asked for is not drawn, or one with nothing on is")
	}
}

// A route of the Mod matrix turns SHATTER, and Reset All puts the solid's knobs back.
func TestTheVideoSolidsKnobsAreTheRacks(t *testing.T) {
	_, recorded := newRack(t).byID[attractor.VideoCubeShatter]
	r := videoSolidRack(t, attractor.VideoCubeSolid, "4", attractor.VideoCubeEndless, "1")
	if err := r.Route(attractor.VideoCubeShatter, "wx~1,1,1,1,1,1,1,1~1"); err != nil && recorded {
		t.Error(err)
	}
	for _, id := range []string{attractor.VideoCubeSolid, attractor.VideoCubeEndless} {
		r.calib[id] = "0"
	}
	if err := r.ResetAll(); err != nil {
		t.Fatal(err)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if s := attractor.VideoSolidOf(r.number); s.Kind != 0 || s.Shatter != 0 || r.value(attractor.VideoCubeEndless) != "0" {
		t.Errorf("after Reset All it is %+v", s)
	}
}

// The channels are kept and changed by their number with any model on the screen, and a
// link has them there too.
func TestTheChannelsWorkWithAnyModel(t *testing.T) {
	r := newRack(t)
	set(t, r, r.selector, "globe")
	r.mu.Lock()
	defer r.mu.Unlock()
	now := func() string { return r.videoIn.inside.model }
	r.videoChannelsFollow()
	if s := r.videoChannelsSay(); s != "" {
		t.Errorf("with nothing on the link says %q", s)
	}
	r.videoChannelsFill(attractor.VideoChannelSources{2: "torus", 9: "lorenz"})
	for _, c := range []struct {
		at    int
		model string
	}{{2, "torus"}, {9, "lorenz"}, {0, ""}, {2, "torus"}} {
		r.videoChannelChoose(c.at)
		r.videoChannelsFollow()
		if r.videoChannels.at != c.at || now() != c.model {
			t.Errorf("channel %d is asked for, and %d is there with %q", c.at+1, r.videoChannels.at+1, now())
		}
	}
	if s, want := r.videoChannelsSay(), "3.,,torus,,,,,,,lorenz"; s != want {
		t.Errorf("the link says %q and not %q", s, want)
	}
}

// With FACES on models each face has one of its own, and its beam moves on. The ball has
// as many faces as SIZE says.
func TestTheFacesHaveModelsInTheWindow(t *testing.T) {
	r := videoSolidRack(t, attractor.VideoCubeFaces, strconv.Itoa(attractor.VideoCubeModels))
	before := videoSolidShow(t, r, "models-cube")
	for _, pair := range [][]string{
		{attractor.VideoCubeSolid, "3"},
		{attractor.VideoCubeSolid, strconv.Itoa(attractor.VideoSolidSphere), attractor.VideoCubeSize, "60"},
		{attractor.VideoCubeSize, "271"},
	} {
		set(t, r, pair...)
		for range 2 {
			videoSolidShow(t, r, "models-"+pair[1])
		}
		now := videoSolidShow(t, r, "models-"+pair[len(pair)-1])
		if bytes.Equal(now.Px, before.Px) {
			t.Errorf("%v looks as the one before", pair)
		}
		before = now
	}
	var lines attractor.FaceFigures
	knob := r.knobs()
	edges := attractor.Figure{Kind: attractor.FigureLines}
	if f := lines.On(edges, knob, attractor.Turn(poseOf([3]float64{})), 0); len(f.Points) < 500 || len(f.Points) > 1<<16 || len(f.Colors) != len(f.Points) {
		t.Errorf("%d points and %d colors on the faces", len(f.Points), len(f.Colors))
	}
}
