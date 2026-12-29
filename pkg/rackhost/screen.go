package rackhost

import (
	"fmt"
	"slices"

	"github.com/0magnet/chaosrack/pkg/videodeck"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The Video bay's SCREEN band on this rack. TUNE chooses among the whole screen and the
// windows, and only SHARE shows one: no control does, as controls are turned by links
// and by agents too.

const videoShare = "video-share"

// ScreenView is something on the screen that can be shown.
type ScreenView struct {
	ID   uint32
	Name string
}

// ScreenSource shows the screen of this machine.
type ScreenSource interface {
	Views() ([]ScreenView, error)
	Open(id uint32) (videoin.Source, error)
}

// screenFeed is what is shown. The camera's lock guards on, src and failed.
type screenFeed struct {
	source ScreenSource
	views  []ScreenView
	at     int   // the one TUNE stands on
	why    error // why there are none
	asking bool

	on     bool
	view   ScreenView
	src    videoin.Source
	failed error
	shares int
}

// ScreenSet gives the band SCREEN what it shows.
func (r *Rack) ScreenSet(s ScreenSource) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.videoIn.screen.source = s
}

// screenLook lists what there is to show, anew. Called with r.mu held.
func (r *Rack) screenLook() {
	v := &r.videoIn.screen
	if v.source == nil || v.asking {
		return
	}
	v.asking = true
	source := v.source
	go func() {
		views, err := source.Views()
		r.mu.Lock()
		defer r.mu.Unlock()
		v.asking, v.why = false, err
		at := 0
		if v.at < len(v.views) {
			id := v.views[v.at].ID
			at = max(slices.IndexFunc(views, func(w ScreenView) bool { return w.ID == id }), 0)
		}
		v.views, v.at = views, at
		r.videoIn.listed, r.videoIn.shown = "", ""
	}()
}

// screenShare is SHARE pressed: it turns to the band, and there it shows what TUNE
// stands on. Called with r.mu held.
func (r *Rack) screenShare() {
	v := &r.videoIn.screen
	if r.value(videoBand) != videodeck.BandScreen {
		_ = r.set(videoBand, videodeck.BandScreen) //nolint:errcheck // a position it has
		return
	}
	if v.source == nil || !r.powered() || v.at >= len(v.views) {
		r.screenLook()
		return
	}
	s := r.sound
	s.mu.Lock()
	s.video.stop()
	s.tv.stop()
	r.videoTestStop()
	r.insideStop()
	s.mu.Unlock()
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	v.on, v.view = true, v.views[v.at]
	v.shares++
	share, view, source := v.shares, v.view, v.source
	go func() { // ffmpeg takes a moment to say what the picture is
		src, err := source.Open(view.ID)
		c.mu.Lock()
		defer c.mu.Unlock()
		if !v.on || v.shares != share {
			if err == nil {
				src.Close() //nolint:errcheck,gosec // too late to be wanted
			}
			return
		}
		if v.failed = err; err == nil {
			v.src = src
		}
	}()
}

// stop takes it off. Called with the camera's lock held.
func (v *screenFeed) stop() {
	if v.src != nil {
		v.src.Close() //nolint:errcheck,gosec // let go
	}
	v.src, v.on, v.failed = nil, false, nil
}

// frame is its newest frame, nil with none on. Called with the camera's lock held.
func (v *screenFeed) frame() *videoin.Frame {
	if v.src == nil {
		return nil
	}
	return v.src.Frame()
}

// screenSync takes the screen off once CAM is turned off under it or the rack has no
// power, and reports whether it is on. Called with r.mu held, once a frame.
func (r *Rack) screenSync() bool {
	c, v := &r.cam, &r.videoIn.screen
	c.mu.Lock()
	defer c.mu.Unlock()
	if v.on && (!r.powered() || r.videoIn.camera && r.value(CameraSwitch) == "0") {
		v.stop()
	}
	return v.on
}

// screenSaid is the name and the status of what is shown, and whether anything is.
// Called with r.mu held.
func (r *Rack) screenSaid() (title, said, note string, lit, on bool) {
	c, v := &r.cam, &r.videoIn.screen
	c.mu.Lock()
	defer c.mu.Unlock()
	if !v.on {
		return "", "", "", false, false
	}
	switch {
	case v.failed != nil:
		return v.view.Name, v.failed.Error(), "", false, true
	case v.src == nil || v.src.Frame() == nil:
		return v.view.Name, "tuning", "", lampBlink(r.sound.now()), true
	case v.src.Err() != nil:
		return v.view.Name, "the window went or changed its size", "SHARE shows it again", false, true
	}
	f := v.src.Frame()
	return v.view.Name, fmt.Sprintf("shown at %dx%d", f.W, f.H), "its sound stays where it is", true, true
}

// screenIdle is what the band says with nothing shown.
func (r *Rack) screenIdle() string {
	switch v := &r.videoIn.screen; {
	case v.source == nil:
		return "SCREEN is on the page alone"
	case v.why != nil:
		return v.why.Error()
	}
	return "TUNE chooses and SHARE shows it"
}
