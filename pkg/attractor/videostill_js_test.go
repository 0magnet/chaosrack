//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"testing"

	"github.com/0magnet/chaosrack/pkg/videochain"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// The feedback goes on over a still picture, which is given to the card once, until
// it has come to rest. From then on there is nothing to do.
func TestFeedbackGoesOnOverAStillPictureAndRests(t *testing.T) {
	was, wasMatrix := frameNowMs, effectsRoutes
	defer func() { frameNowMs, effectsRoutes = was, wasMatrix }()
	effectsRoutes = nil
	object := func() js.Value {
		return js.Global().Get("Function").New(`return {style: {}, width: 64, height: 48, set: function (k, v) { this[k] = v; }}`).Invoke()
	}
	calls, given, went := 0, 0, 0
	run := js.FuncOf(func(_ js.Value, a []js.Value) any {
		calls++
		if a[0].Truthy() {
			given++
		}
		if a[4].Bool() {
			went++
		}
		return true
	})
	defer run.Release()
	p := &pictureRack{canvas: object(), run: run.Value, floats: js.Global().Get("Float32Array").New(videochain.StepCount)}
	p.knobs = pictures.knobs
	p.knobs[videochain.FeedbackOn], p.knobs[videochain.FeedbackGain] = 1, 0.93
	c := &webcam{on: true, given: true, still: true, pattern: true, media: object()}
	set := p.settings()
	rest := int(set.StillSeconds() * 60)
	frames := func(n int) (ran int) {
		before := calls
		for range n {
			frameNowMs += 1000. / 60
			if got := p.of(c); !got.Equal(p.canvas) {
				t.Fatal("what reads the camera does not get the feedback")
			}
		}
		return calls - before
	}
	frameNowMs = 1e6
	if ran := frames(rest); ran < rest-2 || went < rest-2 {
		t.Errorf("of the first %d frames %d were made and %d went on", rest, ran, went)
	}
	if ran := frames(100); ran > 4 || given != 1 {
		t.Errorf("at rest %d frames of 100 were made, and the picture was given %d times", ran, given)
	}
	p.knobs[videochain.FeedbackTurn] = 30
	if ran := frames(60); ran != 60 || given != 1 {
		t.Errorf("after a knob %d frames of 60 were made, and the picture was given %d times", ran, given)
	}
	made := p.made
	p.knobs[videochain.FeedbackOn] = 0
	if got := p.of(c); !got.Equal(c.media) || p.made == made {
		t.Error("with the feedback off its last picture is taken for the one there is")
	}
}

func TestAMixedFolderIsPlayedPastItsPictures(t *testing.T) {
	b := &videoBay{band: videodeck.BandFile}
	b.loaded = []videoClip{{name: "1.jpg", picture: true}, {name: "2.mp4"}, {name: "3.jpg", picture: true}, {name: "4.mp4"}}
	b.playing.at = 3
	if next, ok := b.videoFollows(b.loaded, 1); !ok || next != 1 {
		t.Errorf("after the last video comes %d %t", next, ok)
	}
	b.loaded = b.loaded[:3]
	b.playing.at = 1
	if _, ok := b.videoFollows(b.loaded, 1); ok {
		t.Error("something follows the only video among pictures, which plays again")
	}
}

// Nothing of a picture is a video's: it has no length, and what drops a clip drops it.
func TestAPictureIsNoVideo(t *testing.T) {
	b := &videoBay{}
	b.playing.band = videodeck.BandFile
	b.player.el, b.player.still = js.ValueOf(map[string]any{"width": 2048}), true
	if got := b.lasting(); got != 0 {
		t.Errorf("it lasts %g s", got)
	}
	b.watch()
	b.timeShow()
	videoDrop(b.player.el)
	if got := b.player.el.Get("width").Int(); got != 0 {
		t.Errorf("its canvas is still %d wide", got)
	}
}

// What takes the picture as it is before the magnet does without the effects' picture
// while there is only a magnet.
func TestTheMagnetAloneLeavesTheStraightPicture(t *testing.T) {
	was := frameNowMs
	defer func() { frameNowMs = was }()
	frameNowMs = 1e6
	p := &pictureRack{knobs: pictures.knobs}
	p.knobs[videochain.MagnetStrength] = 40
	if !p.changes() {
		t.Error("the magnet leaves the picture as it is")
	}
	p.straightAt = frameNowMs - 20
	if p.changes() || !p.up() {
		t.Error("with only a magnet the straight picture is another one")
	}
	p.knobs[videochain.MirrorOn] = 1
	if !p.changes() {
		t.Error("the mirror is left out with the magnet")
	}
}

// A square route of 10 a second on INVERT, as the page has it, turns at most six times in
// a second.
func TestARoutedInvertIsHeldOnThePage(t *testing.T) {
	was := frameNowMs
	defer func() { frameNowMs = was }()
	frameNowMs = 1e6
	p := &pictureRack{knobs: pictures.knobs}
	p.settings()
	var turns []int
	at, way := 0.0, 0.0
	for i := range 240 {
		frameNowMs += 1000. / 60
		p.knobs[videochain.LevelsInvert] = float32(1 - i/3%2)
		s := p.settings()
		if by := s.Knobs[videochain.LevelsInvert] - at; by*way < 0 || way == 0 && by != 0 {
			turns, way = append(turns, i), by
		}
		at = s.Knobs[videochain.LevelsInvert]
	}
	if len(turns) < 5 {
		t.Fatalf("it turns %d times only", len(turns))
	}
	for i := 6; i < len(turns); i++ {
		if turns[i]-turns[i-6] < 60 {
			t.Errorf("more than three flashes in the second from picture %d on", turns[i-6])
		}
	}
}
