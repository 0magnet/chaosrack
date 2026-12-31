package rackhost

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// loaderMade is a person who chooses files or not.
type loaderMade struct {
	files FileList
	err   error
	asked []bool // for videos, for a folder, in turn
}

func (l *loaderMade) Load(_ context.Context, videos, folder bool) (FileList, error) {
	l.asked = append(l.asked, videos, folder)
	return l.files, l.err
}

func (l *loaderMade) FilesOf(paths []string, videos bool) FileList {
	level := float32(0.1)
	if videos {
		level = 0.2
	}
	return filesMade(level, paths...)
}

// cameraMade is a picture that stands.
type cameraMade struct {
	frame  *videoin.Frame
	err    error
	closed bool
}

func (c *cameraMade) Frame() *videoin.Frame { return c.frame }
func (c *cameraMade) Err() error            { return c.err }
func (c *cameraMade) Close() error          { c.closed = true; return nil }

func cameraOf(w, h int) *cameraMade {
	return &cameraMade{frame: &videoin.Frame{W: w, H: h, Seq: uint64(w), Pix: make([]byte, 4*w*h)}} //nolint:gosec // a small number
}

// filesMade are files that sound at level.
func filesMade(level float32, names ...string) FileList {
	return FileList{
		Names:   names,
		Sound:   func(string, float64) SongPlaying { return &songMade{level: level, length: 9, left: 9 * sampleRate} },
		Picture: func(string, float64) (videoin.Source, error) { return cameraOf(8, 6), nil },
	}
}

func (r *Rack) loaded(t *testing.T) {
	t.Helper()
	r.settles(t, func() bool { return !r.loader.asking })
}

func TestLOADPutsSongsOnAirInPlaceOfAStation(t *testing.T) {
	r, p, _ := stationsOn(t)
	radioTurn(t, r, radioPower, "1")
	fill(r, 0.1)
	l := &loaderMade{}
	r.LoaderSet(l)
	pressed(r, radioLoadSongs)
	r.loaded(t)
	if len(p.sounding()) != 1 {
		t.Error("choosing nothing takes the station off")
	}
	l.err = errors.New("no files here")
	pressed(r, radioLoadSongs)
	r.loaded(t)
	if _, said, _ := looked(t, r, receiverRadio); said != onDisplay("no files here") {
		t.Errorf("a chooser that fails says %q", said)
	}
	l.files, l.err = filesMade(0.1, "/a/one.wav", "/a/two.wav"), nil
	pressed(r, radioLoadFolder)
	r.loaded(t)
	if peak := peakOf(fill(r, 0.1)); math.Abs(peak-0.1) > 1e-3 || len(p.sounding()) != 0 {
		t.Errorf("it peaks at %g with %v open", peak, p.sounding())
	}
	if name, _, _ := looked(t, r, receiverRadio); name != "one" || r.value(radioBand) != "FILE" || r.value(radioPower) != "1" {
		t.Errorf("the dial says %q on %s", name, r.value(radioBand))
	}
	if !l.asked[5] || l.asked[1] || l.asked[4] {
		t.Errorf("it was asked for %v", l.asked)
	}
}

func TestLOADAndHOSTKeepTheirOwnVideos(t *testing.T) {
	r, _, _ := stationsOn(t)
	host := filesMade(0.3, "h1.mp4", "h2.mp4", "h3.mp4")
	r.VideosSet(host.Names, host.Sound, host.Picture)
	r.LoaderSet(&loaderMade{files: filesMade(0.2, "/v/mine.mp4", "/v/yours.mp4")})
	radioTurn(t, r, videoPower, "1")
	pressed(r, "video-next")
	if peak := peakOf(fill(r, 0.1)); math.Abs(peak-0.3) > 1e-3 {
		t.Fatalf("HOST peaks at %g", peak)
	}
	pressed(r, videoLoadFiles)
	r.loaded(t)
	if peak := peakOf(fill(r, 0.1)); math.Abs(peak-0.2) > 1e-3 {
		t.Errorf("what was loaded peaks at %g", peak)
	}
	if name, _, _ := looked(t, r, receiverVideo); name != "mine" || r.value(videoBand) != videodeck.BandFile {
		t.Errorf("it is %q on %s", name, r.value(videoBand))
	}
	radioTurn(t, r, videoBand, videodeck.BandHost)
	if name, _, _ := looked(t, r, receiverVideo); name != "mine" || r.value(videoTune) != "2" {
		t.Errorf("as BAND turns %q is on, and TUNE stands at %s", name, r.value(videoTune))
	}
	pressed(r, "video-next")
	if name, _, _ := looked(t, r, receiverVideo); name != "h2" {
		t.Errorf("HOST goes on with %q", name)
	}
	if peak := peakOf(fill(r, 0.1)); math.Abs(peak-0.3) > 1e-3 {
		t.Errorf("then it peaks at %g", peak)
	}
}

// screenMade is a screen with windows.
type screenMade struct {
	views  []ScreenView
	opened []uint32
	cams   []*cameraMade
}

func (s *screenMade) Views() ([]ScreenView, error) { return s.views, nil }
func (s *screenMade) Open(id uint32) (videoin.Source, error) {
	s.opened, s.cams = append(s.opened, id), append(s.cams, cameraOf(16, 9))
	return s.cams[len(s.cams)-1], nil
}

func TestOnlySHAREShowsTheScreen(t *testing.T) {
	r, _, _ := stationsOn(t)
	s := &screenMade{views: []ScreenView{{0, "whole screen"}, {7, "Editor"}, {9, "Mail"}}}
	r.ScreenSet(s)
	shown := func() bool {
		r.cam.mu.Lock()
		defer r.cam.mu.Unlock()
		return r.videoIn.screen.src != nil
	}
	radioTurn(t, r, videoBand, videodeck.BandScreen)
	r.settles(t, func() bool { return len(r.videoIn.screen.views) == 3 })
	looked(t, r, receiverVideo)
	radioTurn(t, r, videoTune, "2")
	radioTurn(t, r, videoPower, "1")
	looked(t, r, receiverVideo)
	if len(s.opened) != 0 || r.value(videoPower) != "0" {
		t.Fatal("a control shows the screen")
	}
	pressed(r, videoShare)
	r.settles(t, shown)
	name, said, _ := looked(t, r, receiverVideo)
	if name != "Editor" || said != onDisplay("shown at 16x9") || s.opened[0] != 7 || r.value(videoPower) != "1" || r.camFrame() == nil {
		t.Errorf("it says %q %q, and %v are open", name, said, s.opened)
	}
	radioTurn(t, r, radioPower, "1")
	if peakOf(fill(r, 0.1)) == 0 {
		t.Error("the Radio is quiet with a screen on")
	}
	radioTurn(t, r, videoTune, "3")
	looked(t, r, receiverVideo)
	if len(s.opened) != 1 {
		t.Error("TUNE shows another window")
	}
	s.views = []ScreenView{{0, "whole screen"}, {9, "Mail"}}
	radioTurn(t, r, videoBand, videodeck.BandTest)
	radioTurn(t, r, videoBand, videodeck.BandScreen)
	r.settles(t, func() bool { return len(r.videoIn.screen.views) == 2 })
	looked(t, r, receiverVideo)
	if r.value(videoTune) != "2" {
		t.Errorf("TUNE stands at %s once a window has gone", r.value(videoTune))
	}
	s.cams[0].err = errors.New("gone")
	if _, said, _ := looked(t, r, receiverVideo); said != onDisplay("the window went or changed its size") {
		t.Errorf("a window that goes says %q", said)
	}
	radioTurn(t, r, videoPower, "0")
	looked(t, r, receiverVideo)
	if !s.cams[0].closed || r.value(CameraSwitch) != "0" {
		t.Error("it goes on with the power off")
	}
	// A pattern takes its place, and so does the rack's power.
	pressed(r, videoShare)
	r.settles(t, shown)
	radioTurn(t, r, videoBand, videodeck.BandTest)
	radioTurn(t, r, videoPower, "0")
	radioTurn(t, r, videoPower, "1")
	looked(t, r, receiverVideo)
	if !s.cams[1].closed {
		t.Error("it goes on under a test pattern")
	}
}
