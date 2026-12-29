package rackhost

import (
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/testpattern"
	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Video bay's TEST band on this rack: the patterns of pkg/testpattern, which are
// what the camera reads while one is on.

// videoTestSeqs is what the numbers of the patterns' frames begin at, so that none is
// taken for one of the camera's or of the effects'.
const videoTestSeqs = 1 << 41

// videoTest is the pattern that TUNE stands on. The camera's lock guards it.
type videoTest struct {
	on, dark bool // dark while the rack has no power
	pattern  testpattern.Pattern

	card, shown *videoin.Frame // the pattern as it was drawn, and as it is now
	of          testpattern.Pattern
	motion      testpattern.Motion
	last        float64 // when shown was made, in seconds
	slid, level float64 // what it was made with
	made        uint64
}

// start puts pattern p on, round the list.
func (t *videoTest) start(p testpattern.Pattern) {
	const n = testpattern.Count
	*t = videoTest{on: true, pattern: (p%n + n) % n, made: t.made}
}

// advance has the frame be as it is at now, in seconds. What was given out is another's
// from then on, so each is a new one.
func (t *videoTest) advance(now, level, rate float64) {
	since := now - t.last
	if t.shown != nil && since < 1./videoin.FPS && level == t.level {
		return
	}
	if t.shown == nil {
		since = 0
	}
	t.last = now
	t.motion.Advance(t.pattern, rate, since)
	if t.card == nil || t.of != t.pattern || t.pattern.Moves() {
		w, h := t.pattern.Size()
		t.card, t.of, t.shown = testpattern.Draw(t.pattern, t.motion.Seconds, w, h, t.card), t.pattern, nil
	}
	if t.shown != nil && t.slid == t.motion.Slide && t.level == level {
		return
	}
	t.slid, t.level = t.motion.Slide, level
	t.shown = testpattern.Shown(t.card, t.slid, level, nil)
	t.made++
	t.shown.Seq = videoTestSeqs + t.made
}

// frame is the pattern as the camera's newest frame, nil with none on.
func (t *videoTest) frame() *videoin.Frame {
	if !t.on {
		return nil
	}
	return t.shown
}

// videoTestStart puts pattern p on in place of the video or the camera. Called with
// r.mu and the sound's lock held.
func (r *Rack) videoTestStart(p testpattern.Pattern) {
	r.sound.video.stop()
	r.insideStop()
	r.sound.tv.stop()
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	r.videoIn.screen.stop()
	r.videoIn.test.start(p)
}

// videoTestStop takes it off, and a screen that is shown.
func (r *Rack) videoTestStop() {
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	r.videoIn.test.on = false
	r.videoIn.screen.stop()
}

// videoTestSync has the pattern go on, while CAM is not turned off under it, and reports
// whether one is on. Called with r.mu held, once a frame.
func (r *Rack) videoTestSync() bool {
	level, rate := 100., 0.
	if _, ok := r.byID[attractor.VideoTestLevel]; ok {
		level, rate = r.number(attractor.VideoTestLevel), r.number(attractor.VideoTestRate)
	}
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	t := &r.videoIn.test
	if t.dark = !r.powered(); !t.dark && r.videoIn.camera && r.value(CameraSwitch) == "0" {
		t.on = false
	}
	if t.on && !t.dark {
		t.advance(float64(r.sound.now().UnixNano())/1e9, level/100, rate)
	}
	return t.on
}

// videoTestStep is Prev or Next on the band TEST, which puts a pattern on. Called with
// r.mu and the sound's lock held.
func (r *Rack) videoTestStep(by int) {
	t := &r.videoIn.test
	if !t.on {
		by = 0 // the one TUNE stands on
	}
	r.videoTestStart(t.pattern + testpattern.Pattern(by))
}

// videoOnTest reports whether BAND stands on TEST.
func (r *Rack) videoOnTest() bool { return r.value(videoBand) == videodeck.BandTest }
