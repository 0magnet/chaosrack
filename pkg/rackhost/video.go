package rackhost

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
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

// videoSourceLabel is what the panel calls the knob videoBand.
const videoSourceLabel = "source"

// The Video bay's controls, as the page has them.
const (
	videoBand  = "video-band"
	videoKind  = "video-kind"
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
	test videoTest
	// inside is the model that is the picture (inside.go).
	inside insideFeed
	shown  string
	// listed is what TUNE was last filled from.
	listed string
	// screen is the band SCREEN (screen.go), and lists what HOST and FILE have,
	// from being the band whose the bay plays (load.go).
	screen screenFeed
	lists  map[string]*videoList
	from   string
}

// VideosSet puts videos, and still pictures by their endings, on the Video bay's HOST
// band, by their paths in order. sound starts reading the sound of a video, percent of
// the way through it, and picture the picture of either, from seconds into it.
func (r *Rack) VideosSet(names []string, sound func(name string, percent float64) SongPlaying, picture func(name string, seconds float64) (videoin.Source, error)) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.videoListPut(videodeck.BandHost, FileList{Names: names, Sound: sound, Picture: picture})
	r.sound.mu.Lock()
	r.videoListTake(videodeck.BandHost)
	r.sound.mu.Unlock()
	if _, ok := r.byID[videoBand]; ok {
		_ = r.set(videoBand, videodeck.BandHost) //nolint:errcheck // a position it has
	}
}

// videoIdle is what the bay says of band with nothing on.
func (r *Rack) videoIdle(band string, videos int) string {
	switch {
	case band == videodeck.BandScreen:
		return r.screenIdle()
	case band == videodeck.BandFile && r.loader.from != nil && videos == 0:
		return "LOAD puts videos or pictures here"
	case band == videodeck.BandHost && r.videoIn.lists[band] == nil:
		return "start with --videos FOLDER"
	case band == videodeck.BandTest:
		return "NEXT or POWER puts a pattern on"
	case band == videodeck.BandModel:
		return "NEXT or POWER puts a model on"
	case band == videodeck.BandHost && videos == 0:
		return "no videos or pictures in the folder"
	case videos > 0 || band == videodeck.BandCamera:
		return "off"
	}
	return band + " is on the page alone"
}

// videoTuneFollow has TUNE list what the band has, i the one on: names of n things.
func (r *Rack) videoTuneFollow(band string, n, i int) {
	if band == videodeck.BandTV || r.tuner.player == nil {
		r.videoIn.listed = ""
		return
	}
	if listed := fmt.Sprint(band, n); listed != r.videoIn.listed {
		r.videoIn.listed = listed
		labels := make([]string, 0, n)
		switch band {
		case videodeck.BandTest:
			for p := range testpattern.Count {
				labels = append(labels, p.Name())
			}
		case videodeck.BandScreen:
			for _, w := range r.videoIn.screen.views {
				labels = append(labels, w.Name)
			}
		default:
			names, _ := r.videoListAt(band)
			for k, name := range names {
				labels = append(labels, strconv.Itoa(k+1)+"  "+songdeck.Title(name))
			}
		}
		r.videoTuneFill(labels, i)
	}
	r.videoIn.showing = true
	_ = r.set(videoTune, strconv.Itoa(i+1)) //nolint:errcheck // the knob is the rack's own
	r.videoIn.showing = false
}

// videoTuneFill puts labels on TUNE, standing at i.
func (r *Rack) videoTuneFill(labels []string, i int) {
	options := make([]string, max(len(labels), 1))
	for k := range options {
		options[k] = strconv.Itoa(k + 1)
	}
	if len(labels) == 0 {
		labels = []string{""}
	}
	r.receiverKnob("Video", videoTune, "tune", "Tune", options, labels, options[min(max(i, 0), len(options)-1)], "1")
	r.videoIn.shown = ""
}

// videoSet puts control id of the bay into it. Called with r.mu and the sound's
// lock held.
func (r *Rack) videoSet(id string) (more [][2]string) {
	b := &r.sound.video
	if r.videoIn.showing {
		return nil
	}
	if id == videoBand {
		r.television.told = ""
		if r.value(id) == videodeck.BandScreen {
			r.screenLook()
		}
	}
	if more, done := r.televisionSet(id); done {
		return more
	}
	switch {
	case id == videoTune:
		i, err := strconv.Atoi(r.value(id))
		switch band := r.value(videoBand); {
		case err != nil:
		case band == videodeck.BandTest && i <= int(testpattern.Count):
			r.videoTestStart(testpattern.Pattern(i - 1))
		case band == videodeck.BandScreen:
			r.videoIn.screen.at = i - 1
		case videoListed(band):
			r.videoListTake(band)
			if i <= len(b.names) {
				r.videoStart(func() { b.tune(i-1, r.sound.nowMS()) })
			}
		}
	case id == videoLoop:
		b.loop = r.value(id) == "1"
		r.sound.tv.loop = b.loop
	case id == videoSound:
		b.mute = r.value(id) != "1"
		if b.on && !b.mute && !b.pictureOn() {
			r.radioQuiet()
		}
	case id == videoPos && len(b.names) > 0 && !b.pictureOn():
		share := r.number(id)
		if b.on {
			b.seek.Turn(share, r.sound.nowMS())
		} else {
			b.from = share
		}
	case id == videoPower && r.value(id) != "1":
		b.stop()
		r.videoTestStop()
		r.insideStop()
		r.videoIn.camera = false // what is next on is not put out by CAM, which goes off here
		return [][2]string{{CameraSwitch, "0"}}
	case id == videoPower && r.sound.unpowered:
	case id == videoPower:
		switch band := r.value(videoBand); {
		case band == videodeck.BandCamera:
			b.stop()
			r.sound.tv.stop()
			r.videoTestStop()
			r.insideStop()
			return [][2]string{{CameraSwitch, "1"}}
		case band == videodeck.BandModel:
			if !r.videoIn.inside.on {
				r.insideStep(0)
			}
		case band == videodeck.BandTest:
			if !r.videoIn.test.on {
				r.videoTestStart(r.videoIn.test.pattern)
			}
		case videoListed(band) && r.videoIn.lists[band] != nil && len(r.videoIn.lists[band].Names) > 0:
			r.videoListTake(band)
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
	r.videoIn.failed = nil
	r.videoTestStop()
	r.insideStop()
	r.sound.tv.stop()
	start()
	if b := &r.sound.video; !b.mute && !b.pictureOn() {
		r.radioQuiet()
	}
}

// videoQuiet is a song starting: a video that is on goes on unheard, and its
// SOUND says so.
func (r *Rack) videoQuiet() {
	for _, b := range []*songBank{&r.sound.video, &r.sound.tv} {
		if b.playing() && !b.mute && !b.pictureOn() {
			b.mute = true
			r.switchOffQuiet(videoSound)
		}
	}
}

// videoPress is key id of the bay pressed, and whether it is one. Called with
// r.mu held.
func (r *Rack) videoPress(id string) bool {
	if !strings.HasPrefix(id, attractor.VideoControls) {
		return false
	}
	if r.televisionPress(id) {
		return true
	}
	switch id {
	case videoLoadFiles, videoLoadFolder:
		r.loadAsk(true, id == videoLoadFolder)
		return true
	case videoShare:
		r.screenShare()
		return true
	}
	by := map[string]int{"video-prev": -1, "video-next": 1}[id]
	s := r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	if by != 0 && r.videoOnTest() {
		r.videoTestStep(by)
	}
	if by != 0 && r.value(videoBand) == videodeck.BandModel {
		r.insideStep(by)
	}
	if band := r.value(videoBand); by != 0 && videoListed(band) && r.videoIn.lists[band] != nil {
		r.videoListTake(band)
		if len(s.video.names) > 0 {
			r.videoStart(func() { s.video.step(by) })
		}
	}
	if n := len(r.videoIn.screen.views); by != 0 && r.value(videoBand) == videodeck.BandScreen && n > 0 {
		r.videoIn.screen.at = (r.videoIn.screen.at + by + n) % n
	}
	return true
}

// airTake reads the next n samples of what is on the air, a song or a video,
// and reports whether there are any. Called with the sound's lock held.
func (s *sound) airTake(n int) bool {
	if s.facesTake(n) {
		return true
	}
	s.air = &s.songs
	if s.stations.playing() {
		s.air = &s.stations
	}
	for _, b := range s.videoKept {
		b.rest(s.nowMS())
		if b.on {
			b.pass(s.nowMS(), n)
		}
	}
	for _, b := range []*songBank{&s.video, &s.tv} {
		switch {
		case b.playing() && !b.mute && !b.pictureOn():
			s.air = b
		case b.on:
			b.pass(s.nowMS(), n)
		}
	}
	return s.air.take(s.effects.Effects, s.nowMS(), n)
}

// pass is n samples of a video going by whose sound is not on the air by itself, and how
// many it had.
func (b *songBank) pass(now float64, n int) (got int) {
	if share, rested := b.seek.Rested(now); rested && !b.live {
		b.start(b.at, share)
	}
	b.l, b.r = grown(b.l, n), grown(b.r, n)
	got = b.song.Take(b.l, b.r)
	b.taken += got
	if b.live {
		b.stationNext(now)
		return got
	}
	b.next(n)
	return got
}

// videoSync opens the picture of the video whose sound is on, and lets go of the
// one before. Its picture is the camera's, so CAM is on with it, and a hand that
// turns CAM off turns the video off. Called with r.mu held, once a frame.
func (r *Rack) videoSync() {
	r.videoChannelsFollow()
	r.revealFollow()
	r.colorsModelFollow()
	r.videoChannelsAdvance()
	r.faceSoundsFollow()
	test := r.videoTestSync() || r.insideSync()
	test = r.televisionSync() || test
	test = r.screenSync() || test
	s, v := r.sound, &r.videoIn
	s.mu.Lock()
	b := &s.video
	b.rest(s.nowMS())
	if v.camera && b.on && r.value(CameraSwitch) == "0" {
		b.stop()
	}
	on, starts, name, at := b.pictureWanted()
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
	c.pictureOpen(v, starts, name, at)
}

// pictureWanted is the video whose picture goes with the sound on, the start it is of,
// and where it begins, in seconds. Called with the sound's lock held.
func (b *songBank) pictureWanted() (on bool, starts int, name string, at float64) {
	if on = b.on && b.failed == nil; !on {
		return on, b.starts, "", 0
	}
	if length, start := b.song.Length(); length > 0 {
		at = start + float64(b.taken)/sampleRate
	} else if b.from > 0 {
		on = false // until its length says where that is
	}
	return on, b.starts, b.names[b.at], at
}

// pictureOpen opens the picture of name for v, at seconds into it. Called with the
// camera's lock held.
func (c *camFeed) pictureOpen(v *videoFeed, starts int, name string, at float64) {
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
	on, i, n, failed := b.playing(), b.at, len(b.names), b.failed
	at, length := b.place()
	hand := b.seek.On(s.nowMS())
	share := b.from
	if on {
		share = songdeck.Share(at, length)
	}
	tv := s.tv.playing()
	band := r.value(videoBand)
	listed, stood := r.videoListAt(band)
	test, pattern := v.test.on, v.test.pattern // written under r.mu alone
	inside, model := v.inside.on, v.inside.model
	title, still := "", b.pictureOn()
	if on {
		title = songdeck.Title(b.names[i])
	}
	s.mu.Unlock()
	r.cam.mu.Lock()
	camera, camErr := r.cam.on, r.cam.err
	pictured := v.pictureSaid()
	if failed == nil {
		failed = v.failed
	}
	r.cam.mu.Unlock()

	if !inside {
		model = attractor.InsideOff
	}
	if hand || n == 0 {
		share = -1
	}
	name, tells, under, lit, sharing := r.screenSaid()
	r.videoControlsTurn(on || camera || test || tv || inside || sharing, share, model)

	said := r.videoIdle(band, len(listed))
	switch {
	case on && failed != nil:
		said = failed.Error()
	case on && still:
		said = pictured
	case on:
		said = songdeck.Clock(at) + " of " + songdeck.Clock(length)
	case test:
		title, said = pattern.Name(), pattern.Brief()
	case inside:
		title, said = r.modelName(model), "a model of the rack"
	case camera:
		title, said = "Camera", "on"
	case band == videodeck.BandCamera && camErr != nil:
		said = camErr.Error()
	}
	note, lamp := "", camera || test || inside || on && failed == nil
	has := sharing
	if !has {
		name, tells, under, lit, has = r.televisionSaid()
		has = has && !on && !test && !camera && (r.tuner.player != nil || r.television.told != "")
	}
	if has {
		title, said, note, lamp = name, tells, under, lit
	}
	count, i, tune := r.videoDial(band, len(listed), stood)
	r.videoTuneFollow(band, count, i)
	if shown := fmt.Sprint(on, i, count, title, said, note, lamp, band, test, inside); shown != v.shown {
		v.shown = shown
		r.receiverSay(receiverVideo, attractor.ReceiverNameChars, title)
		r.receiverTell(receiverVideo, said, note)
		if count > 0 {
			r.receiverKnobText("Video", "tune", tune)
		} else if r.tuner.player != nil {
			r.receiverKnobText("Video", "tune", "")
		}
		r.receiverKnobText("Video", videoSourceLabel, band)
		r.receiverLamp("Video", lamp)
		r.receiverKnobText("Video", "pos", songdeck.Clock(at))
		r.receiverCount("Video", count)
	}
}

// videoControlsTurn turns the bay's own controls to what is on it: POWER, POS to
// share percent unless that is under 0, and the model inside. Called with r.mu held.
func (r *Rack) videoControlsTurn(on bool, share float64, model string) {
	r.videoIn.showing = true
	defer func() { r.videoIn.showing = false }()
	if power := map[bool]string{true: "1", false: "0"}[on]; r.value(videoPower) != power {
		_ = r.set(videoPower, power) //nolint:errcheck // the switch is the rack's own
	}
	if share >= 0 {
		_ = r.set(videoPos, strconv.Itoa(int(math.Round(share)))) //nolint:errcheck // the knob is the rack's own
	}
	if _, ok := r.byID[attractor.InsideModel]; ok && r.value(attractor.InsideModel) != model {
		_ = r.set(attractor.InsideModel, model) //nolint:errcheck // a position it has
	}
}

// videoDial is how many TUNE has on band, the one it stands on and what its display
// says, listed and stood being those of a band of files.
func (r *Rack) videoDial(band string, listed, stood int) (count, i int, tune string) {
	switch band {
	case videodeck.BandTV:
		if count, i = len(r.television.shown), r.televisionStood(); count > 0 {
			tune = r.television.shown[min(i, count-1)].Name
		}
	case videodeck.BandHost, videodeck.BandFile:
		count, i, tune = listed, stood, strconv.Itoa(stood+1)
	case videodeck.BandScreen:
		if count, i = len(r.videoIn.screen.views), r.videoIn.screen.at; count > 0 {
			tune = r.videoIn.screen.views[min(i, count-1)].Name
		}
	case videodeck.BandTest:
		pattern := r.videoIn.test.pattern
		count, i, tune = int(testpattern.Count), int(pattern), pattern.Name()
	case videodeck.BandModel:
		models, inside := r.insideModels(), &r.videoIn.inside
		if count = len(models); !inside.on {
			return count, 0, "1"
		}
		i, tune = max(slices.Index(models, inside.model), 0), r.modelName(inside.model)
	}
	return count, i, tune
}

// videoFrame is the bay's monitor w by h: the camera's newest frame, whole, or dark
// with MONITOR off. Called with r.mu held.
func (r *Rack) videoFrame(w, h int) *image.RGBA {
	return r.videoScreenFrame(w, h, r.value(attractor.VideoMonitor) != "0")
}

// inputFrame is the same of bay 2's Monitor, which has a switch of its own.
func (r *Rack) inputFrame(w, h int) *image.RGBA {
	return r.videoScreenFrame(w, h, r.value("view-mon-on") != "0")
}

func (r *Rack) videoScreenFrame(w, h int, on bool) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(m, m.Rect, image.NewUniform(color.RGBA{5, 7, 10, 255}), image.Point{}, draw.Src)
	if !on {
		return m
	}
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
