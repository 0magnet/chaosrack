package rackhost

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/songdeck"
	"github.com/0magnet/chaosrack/pkg/testpattern"
	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Video bay on this rack: the videos of a folder, from chaosrack tui
// --videos, and the camera. A video's sound is played as a song is, by a bank of
// its own (songs.go), and its picture is what CAM's is (camera.go), as a test pattern is
// (videotest.go). The other bands are the page's, in a browser.

// The Video bay's controls, as the page has them.
const (
	videoBand  = "video-band"
	videoPower = "video-power"
	videoLoop  = "video-loop"
	videoSound = "video-sound"
	videoPos   = "video-pos"
)

// videoFeed is the picture of the video on, and what the bay shows. The camera's
// lock guards src, on and starts.
type videoFeed struct {
	open func(name string, seconds float64) (videoin.Source, error)
	src  videoin.Source
	on   bool
	// starts is the start of the sound the picture was opened for.
	starts int
	failed error
	// showing is set while the rack turns the bay's own controls to where the
	// video is, and camera while CAM is on for its picture.
	showing, camera bool
	// test is the test pattern (videotest.go).
	test  videoTest
	shown string
}

// VideosSet puts videos on the Video bay's HOST band, by their paths in order.
// sound starts reading the sound of one, percent of the way through it, and
// picture its picture, from seconds into it.
func (r *Rack) VideosSet(names []string, sound func(name string, percent float64) SongPlaying, picture func(name string, seconds float64) (videoin.Source, error)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.sound
	s.mu.Lock()
	s.video.names, s.video.open = names, sound
	s.mu.Unlock()
	r.videoIn.open = picture
	if _, ok := r.byID[videoBand]; ok {
		_ = r.set(videoBand, videodeck.BandHost) //nolint:errcheck // a position it has
	}
}

// videoNamed is the item of the bay's whose title begins, after its number, with
// name, or -1.
func (r *Rack) videoNamed(name string) int {
	for i, it := range r.pic.Items[:r.outside] {
		if it == nil {
			continue
		}
		if _, title, ok := strings.Cut(it.Title, " · "); ok && strings.HasPrefix(title, name) {
			return i
		}
	}
	return -1
}

// The bay's dot displays by how many characters they hold (panelhtml_js.go
// data-chars), the status above the note, and what its other parts are titled.
const (
	videoNameChars   = 26
	videoStatusChars = 50
	videoCountTitle  = "Video / LED readout / How many"
	videoResetTitle  = "Video / %s / reset"
)

// videoFace is what the titles of the monitor's part of the bay begin with, "" on
// a rack without one.
func (r *Rack) videoFace() string {
	count := r.videoNamed(videoCountTitle)
	if count < 0 {
		return ""
	}
	place, _, _ := strings.Cut(r.pic.Items[count].Title, " · ")
	return place + " · "
}

// videoDisplay is the first dot display of the bay that holds chars, or -1.
func (r *Rack) videoDisplay(chars int) int {
	face := r.videoFace()
	if face == "" {
		return -1
	}
	for i, it := range r.pic.Items[:r.outside] {
		if it != nil && it.DotChars == chars && strings.HasPrefix(it.Title, face) {
			return i
		}
	}
	return -1
}

// videoDots writes text on the bay's display that holds chars.
func (r *Rack) videoDots(chars int, text string) {
	if i := r.videoDisplay(chars); i >= 0 {
		shown := *r.pic.Items[i]
		shown.Text = attractor.DisplayText(text)
		r.setItemAlways(i, &shown)
	}
}

// videoKnobText writes on the display of the bay's knob.
func (r *Rack) videoKnobText(knob, text string) {
	if i := r.videoNamed(fmt.Sprintf(videoResetTitle, knob)); i >= 0 {
		r.radioText(r.pic.Items[i].Title, text)
	}
}

// videoIdle is what the bay says of band with nothing on.
func (r *Rack) videoIdle(band string, videos int) string {
	switch {
	case band == videodeck.BandHost && r.videoIn.open == nil:
		return "start with --videos FOLDER"
	case band == videodeck.BandTest:
		return "NEXT or POWER puts a pattern on"
	case band == videodeck.BandHost && videos == 0:
		return "no videos in the folder"
	case band == videodeck.BandHost || band == videodeck.BandCamera:
		return "off"
	}
	return band + " is on the page alone"
}

// videoSet puts control id of the bay into it. Called with r.mu and the sound's
// lock held.
func (r *Rack) videoSet(id string) (more [][2]string) {
	b := &r.sound.video
	switch {
	case r.videoIn.showing:
	case id == videoLoop:
		b.loop = r.value(id) == "1"
	case id == videoSound:
		b.mute = r.value(id) != "1"
		if b.on && !b.mute {
			r.sound.songs.stop()
		}
	case id == videoPos && len(b.names) > 0:
		share := r.number(id)
		if b.on {
			b.seek.Turn(share, r.sound.nowMS())
		} else {
			b.from = share
		}
	case id == videoPower && r.value(id) != "1":
		b.stop()
		r.videoTestStop()
		return [][2]string{{CameraSwitch, "0"}}
	case id == videoPower && r.sound.unpowered:
	case id == videoPower:
		switch band := r.value(videoBand); {
		case band == videodeck.BandCamera:
			b.stop()
			r.videoTestStop()
			return [][2]string{{CameraSwitch, "1"}}
		case band == videodeck.BandTest:
			if !r.videoIn.test.on {
				r.videoTestStart(r.videoIn.test.pattern)
			}
		case band == videodeck.BandHost && len(b.names) > 0:
			if !b.on {
				r.videoStart(func() { b.start(b.at, b.from) })
			}
		default:
			return [][2]string{{id, "0"}}
		}
	}
	return nil
}

// videoStart starts a video by start, its sound in place of a song's.
func (r *Rack) videoStart(start func()) {
	if !r.sound.video.mute {
		r.sound.songs.stop()
	}
	r.videoIn.failed = nil
	r.videoTestStop()
	start()
}

// videoQuiet is a song starting: a video that is on goes on unheard, and its
// SOUND says so.
func (r *Rack) videoQuiet() {
	if b := &r.sound.video; b.on && !b.mute {
		b.mute = true
		r.switchOffQuiet(videoSound)
	}
}

// videoPress is key id of the bay pressed, and whether it is one. Called with
// r.mu held.
func (r *Rack) videoPress(id string) bool {
	if !strings.HasPrefix(id, attractor.VideoControls) {
		return false
	}
	by := map[string]int{"video-prev": -1, "video-next": 1}[id]
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	if by != 0 && r.videoOnTest() {
		r.videoTestStep(by)
	}
	if by != 0 && len(s.video.names) > 0 && r.value(videoBand) == videodeck.BandHost {
		r.videoStart(func() { s.video.step(by) })
	}
	return true
}

// airTake reads the next n samples of what is on the air, a song or a video,
// and reports whether there are any. Called with the sound's lock held.
func (s *sound) airTake(n int) bool {
	s.air = &s.songs
	if s.video.on {
		if !s.video.mute {
			s.air = &s.video
		} else {
			s.video.pass(s.nowMS(), n)
		}
	}
	return s.air.take(s.effects.Effects, s.nowMS(), n)
}

// pass is n samples of a muted video going by.
func (b *songBank) pass(now float64, n int) {
	if share, rested := b.seek.Rested(now); rested {
		b.start(b.at, share)
	}
	b.l, b.r = grown(b.l, n), grown(b.r, n)
	b.taken += b.song.Take(b.l, b.r)
	b.next(n)
}

// videoSync opens the picture of the video whose sound is on, and lets go of the
// one before. Its picture is the camera's, so CAM is on with it, and a hand that
// turns CAM off turns the video off. Called with r.mu held, once a frame.
func (r *Rack) videoSync() {
	test := r.videoTestSync()
	s, v := r.sound, &r.videoIn
	s.mu.Lock()
	b := &s.video
	if v.camera && b.on && r.value(CameraSwitch) == "0" {
		b.stop()
	}
	on, starts, name := b.on && b.failed == nil, b.starts, ""
	at := 0.0
	if on {
		name = b.names[b.at]
		if length, start := b.song.Length(); length > 0 {
			at = start + float64(b.taken)/sampleRate
		} else if b.from > 0 {
			on = false // until its length says where that is
		}
	}
	playing := b.on || test
	s.mu.Unlock()

	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	if !playing {
		if v.on {
			c.videoClose(v)
		}
		if v.camera {
			v.camera = false
			r.switchOffQuiet(CameraSwitch)
		}
		return
	}
	if !v.camera {
		v.camera = true
		c.closeLocked()
		if i, ok := r.byID[CameraSwitch]; ok {
			r.ctls[i].Value = "1"
		}
	}
	if test && v.on {
		c.videoClose(v)
	}
	if !on || v.on && v.starts == starts || v.open == nil {
		return
	}
	v.on, v.starts = true, starts
	open := v.open
	go func() { // ffmpeg takes a moment to say what the picture is
		src, err := open(name, at)
		c.mu.Lock()
		defer c.mu.Unlock()
		if !v.on || v.starts != starts {
			if err == nil {
				src.Close() //nolint:errcheck,gosec // too late to be wanted
			}
			return
		}
		if v.src != nil {
			v.src.Close() //nolint:errcheck,gosec // let go
			v.src = nil
		}
		if v.failed = err; err == nil {
			v.src = src
		}
	}()
}

// videoClose lets the picture go. Called with c.mu held.
func (c *camFeed) videoClose(v *videoFeed) {
	if v.src != nil {
		v.src.Close() //nolint:errcheck,gosec // let go
	}
	v.src, v.on, c.behind = nil, false, nil
}

// showVideo writes how the bay is doing on it, and turns POS and POWER there.
// Called with r.mu held, each time the panel looks.
func (r *Rack) showVideo() {
	if _, ok := r.byID[videoPower]; !ok {
		return
	}
	s, v := r.sound, &r.videoIn
	s.mu.Lock()
	b := &s.video
	on, i, n, failed := b.on, b.at, len(b.names), b.failed
	at, length := b.place()
	hand := b.seek.On(s.nowMS())
	share := b.from
	if on {
		share = songdeck.Share(at, length)
	}
	test, pattern := v.test.on, v.test.pattern // written under r.mu alone
	title := ""
	if on {
		title = songdeck.Title(b.names[i])
	}
	s.mu.Unlock()
	r.cam.mu.Lock()
	camera, camErr := r.cam.on, r.cam.err
	if failed == nil {
		failed = v.failed
	}
	r.cam.mu.Unlock()

	v.showing = true
	if power := map[bool]string{true: "1", false: "0"}[on || camera || test]; r.value(videoPower) != power {
		_ = r.set(videoPower, power) //nolint:errcheck // the switch is the rack's own
	}
	if !hand && n > 0 {
		_ = r.set(videoPos, strconv.Itoa(int(math.Round(share)))) //nolint:errcheck // the knob is the rack's own
	}
	v.showing = false

	band := r.value(videoBand)
	said := r.videoIdle(band, n)
	switch {
	case on && failed != nil:
		said = failed.Error()
	case on:
		said = songdeck.Clock(at) + " of " + songdeck.Clock(length)
	case test:
		title, said = pattern.Name(), pattern.Brief()
	case camera:
		title, said = "Camera", "on"
	case band == videodeck.BandCamera && camErr != nil:
		said = camErr.Error()
	}
	count := 0
	switch band {
	case videodeck.BandHost:
		count = n
	case videodeck.BandTest:
		count, i = int(testpattern.Count), int(pattern)
	}
	if shown := fmt.Sprint(on, i, count, title, said, band, test); shown != v.shown {
		v.shown = shown
		r.videoDots(videoNameChars, title)
		r.videoDots(videoStatusChars, said)
		if count > 0 {
			tune := strconv.Itoa(i + 1)
			if band == videodeck.BandTest {
				tune = pattern.Name()
			}
			r.videoKnobText("tune", tune)
		}
		r.videoKnobText("band", band)
		if face := r.videoFace(); face != "" {
			r.lampLight(r.itemTitled(face+"Tuned"), camera || test || on && failed == nil)
		}
		r.videoKnobText("pos", songdeck.Clock(at))
		if i := r.videoNamed(videoCountTitle); i >= 0 {
			it := *r.pic.Items[i]
			it.Text = fmt.Sprintf("%3d", min(count, 999))
			r.setItemAlways(i, &it)
		}
	}
}

// videoFrame is the bay's monitor w by h: the camera's newest frame, whole.
// Called with r.mu held.
func (r *Rack) videoFrame(w, h int) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(m, m.Rect, image.NewUniform(color.RGBA{5, 7, 10, 255}), image.Point{}, draw.Src)
	f := r.camFrame()
	if f == nil || f.W <= 0 || f.H <= 0 {
		return m
	}
	k := min(float64(w)/float64(f.W), float64(h)/float64(f.H))
	dw, dh := int(float64(f.W)*k), int(float64(f.H)*k)
	if dw < 1 || dh < 1 {
		return m
	}
	fit := videoin.Cover(f, dw, dh)
	op := draw.Src
	if f.Holes {
		op = draw.Over
	}
	draw.Draw(m, fit.Rect.Add(image.Pt((w-dw)/2, (h-dh)/2)), fit, image.Point{}, op)
	return m
}
