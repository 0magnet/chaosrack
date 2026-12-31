package rackhost

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	"runtime"
	"sync"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/soundraster"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// The camera natively (docs/camera.md): CAM opens the device or the file
// CameraSet named (pkg/videoin), and the rack reads its newest frame as a
// picture, behind the model and in a shader, as the page reads its video.

// CameraSwitch is CAM, on the Console.
const CameraSwitch = "cam-sw"

// camFeed is CAM's camera and what was last read off it.
type camFeed struct {
	mu   sync.Mutex
	spec string // the camera CAM opens: a device or a file, "" the default
	src  videoin.Source
	on   bool
	err  error
	// behind is BEHIND's last picture, kept while the frame and the size
	// are the same.
	behind    *image.RGBA
	behindSeq uint64
	// test is the picture Video and Rutt-Etra have while CAM is off, and
	// lines its last scan.
	test  *videoin.Frame
	lines videoin.RuttEtraLines
	// sound is what it draws instead with SRC on the sound.
	sound      *soundraster.Raster
	soundRead  int
	soundClock followClock
	// past is the sound's color with HEIGHT on color, and pastClock when it last heard.
	past      attractor.RuttPast
	pastClock followClock
	// meter measures the frames for the camera's modulation sources.
	meter videoin.Meter
	// picture is the effects on it (pictureeffects.go).
	picture pictureBank
	clouds  pictureClouds
	// magnetHeld is that a hand has the magnet (magnet.go). The rack's lock guards it.
	magnetHeld bool
}

// errCamAndroid is CAM's answer on Android, which this round leaves out.
var errCamAndroid = errors.New("the camera: not read on Android yet; CAM is off again")

// CameraSet names the camera CAM opens: a V4L2 device (/dev/videoN), a
// y4m file, a picture, or another video file through ffmpeg. "" is the
// default device. A camera open already is opened again on the new one.
func (r *Rack) CameraSet(spec string) {
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	if spec == c.spec {
		return
	}
	c.spec = spec
	c.closeLocked()
}

// closeLocked lets the camera go. Called with c.mu held.
func (c *camFeed) closeLocked() {
	if c.src != nil {
		c.src.Close() //nolint:errcheck,gosec // let go; nothing to say about it
	}
	c.src, c.on, c.behind = nil, false, nil
}

// camSync opens or closes the camera as CAM says, and puts CAM back off
// with the reason when it cannot open or it stops. Called with r.mu held,
// once a frame.
func (r *Rack) camSync() {
	r.videoSync()
	if r.videoIn.camera {
		return
	}
	want := r.number(CameraSwitch) > 0.5 && r.powered()
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	if !want {
		if c.on {
			c.closeLocked()
		}
		return
	}
	if c.on {
		if err := c.src.Err(); err != nil {
			c.closeLocked()
			c.err = fmt.Errorf("the camera stopped: %w; CAM is off again", err)
			r.switchOffQuiet(CameraSwitch)
		}
		return
	}
	if runtime.GOOS == "android" {
		c.err = errCamAndroid
		r.switchOffQuiet(CameraSwitch)
		return
	}
	src, err := videoin.Open(c.spec)
	if err != nil {
		c.err = fmt.Errorf("the camera: %w; CAM is off again", err)
		r.switchOffQuiet(CameraSwitch)
		return
	}
	c.src, c.on, c.err = src, true, nil
}

// camErr is why CAM went back off, nil while it has not.
func (r *Rack) camErr() error {
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

// camFrame is the camera's newest frame with the effects on it, nil while CAM is off
// or before the first.
func (r *Rack) camFrame() *videoin.Frame {
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	r.videoIn.inside.asked = true
	if f := r.camRaw(); f == nil || c.picture.shown == nil {
		return f
	}
	return c.picture.shown
}

// camRaw is the frame as it came. Called with the camera's lock held.
func (r *Rack) camRaw() *videoin.Frame {
	c := &r.cam
	if tv := r.television.playing; tv != nil {
		return tv.Frame()
	}
	if r.videoIn.screen.on {
		return r.videoIn.screen.frame()
	}
	if f := r.videoIn.test.frame(); f != nil {
		return f
	}
	if r.videoIn.inside.on {
		return r.videoIn.inside.shown
	}
	if r.videoIn.src != nil {
		return r.videoIn.src.Frame()
	}
	if !c.on {
		return nil
	}
	return c.src.Frame()
}

// camBehind is BEHIND's camera: the newest frame cut to w by h's shape and
// filling it, nil while there is none.
func (r *Rack) camBehind(w, h int) *image.RGBA {
	f := r.camFrame()
	if f == nil || w <= 0 || h <= 0 {
		return nil
	}
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.behind != nil && c.behindSeq == f.Seq && c.behind.Rect.Dx() == w && c.behind.Rect.Dy() == h {
		return c.behind
	}
	c.behind, c.behindSeq = videoin.Cover(f, w, h), f.Seq
	if f.Holes {
		solid := image.NewRGBA(c.behind.Rect)
		draw.Draw(solid, solid.Rect, image.NewUniform(sceneBack), image.Point{}, draw.Src)
		draw.Draw(solid, solid.Rect, c.behind, image.Point{}, draw.Over)
		c.behind = solid
	}
	return c.behind
}

// Close finishes the takes running and lets go what the rack holds outside itself, the
// camera and the song on air, for a front end that is done with it.
func (r *Rack) Close() {
	r.recordClose()
	r.cameraClose()
	r.songsClose()
	r.midiClose()
}

func (r *Rack) cameraClose() {
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closeLocked()
	c.videoClose(&r.videoIn)
	r.videoIn.screen.stop()
}

// ruttFigure is the Rutt-Etra model's lines from the camera's newest
// frame, or the test picture while CAM is off, and the box they fit in.
// Called with r.mu held.
func (r *Rack) ruttFigure() (attractor.Figure, [][3]float64) {
	return r.ruttColoredBy(ruttColors{
		src: int(r.number("gradient-source")), gradient: func() rasterview.Gradient { return r.look().gradient }, inside: r.insideColored(),
	})
}

// ruttColors is what the lines are colored by: SRC and its gradient, or with inside the
// picture, of a model that has those colors.
type ruttColors struct {
	src      int
	gradient func() rasterview.Gradient
	inside   bool
}

// ruttColoredBy is ruttFigure in the colors given. Called with r.mu held.
func (r *Rack) ruttColoredBy(colors ruttColors) (attractor.Figure, [][3]float64) {
	c, src := &r.cam, colors.src
	if attractor.RuttListens(r.number) {
		if c.sound == nil {
			c.sound = soundraster.New()
		}
		attractor.RuttRasterSet(c.sound, r.number)
		l, rt, next := r.sound.since(c.soundRead)
		c.soundRead = next
		c.sound.Hear(attractor.FoldChan(0, l, rt), sampleRate)
		c.sound.Advance(float64(c.soundClock.frames(r.sound.now())) / 60)
		scan := r.ruttScan(src, false, colors.gradient)
		c.lines = *c.sound.Scan(scan, &c.lines)
		return attractor.RuttEtraFigure(&c.lines, float64(scan.Displace), src, true)
	}
	src = attractor.RuttLineSource(src, colors.inside)
	deep, sheet := attractor.RuttDeep(r.number), r.insideSheet()
	scan := r.ruttScan(src, deep && sheet == nil, colors.gradient)
	if sheet != nil {
		c.lines = *sheet.Scan(scan, deep, &c.lines)
	} else {
		c.lines = *scan.Scan(r.camPicture(), &c.lines)
	}
	return attractor.RuttEtraFigure(&c.lines, float64(scan.Displace), src, false)
}

// ruttScan is the scan the knobs ask for with SRC at src and its gradient, deep one of the
// depth of the model inside. Called with r.mu held.
func (r *Rack) ruttScan(src int, deep bool, gradient func() rasterview.Gradient) videoin.RuttEtra {
	scan := attractor.RuttEtraOf(r.number)
	if !attractor.RuttColored(r.number, src) {
		if n := &r.videoIn.inside; deep && n.on && n.shown != nil {
			n.bend.Take(r.cam.picture.as.Bend(attractor.InsideWide, attractor.InsideHigh))
			scan.Rise = attractor.RuttRelief(r.number, &n.depth, &n.bend)
		}
		return scan
	}
	scan.Placed = true
	c := &r.cam
	if attractor.IsAudioSource(src) {
		m := attractor.RuttMoment{
			Source: src, Rate: sampleRate, Centroid: r.color.centroid, Level: r.color.amp,
			Locked: r.value("color-lock") == "1", Seconds: float64(c.pastClock.frames(r.sound.now())) / 60,
		}
		m.Left, m.Right = r.sound.window(attractor.RuttPastWindow)
		c.past.Hear(m, r.number)
	}
	scan.Rise = attractor.RuttRise(r.number, src, gradient(), &c.past)
	return scan
}

// camSkin is bd with SKIN's camera drawn under the model: the newest frame
// on model key's surface (skinMesh), posed and framed as fig is
// under o. bd as it was while there is no frame or no surface.
func (r *Rack) camSkin(key string, fig attractor.Figure, o attractor.DrawOptions, bd *image.RGBA, w, h int, roll float64) *image.RGBA {
	f := r.skinCamera(key)
	if f == nil {
		return bd
	}
	o.View.Holes = f.Holes
	return r.skinPaint(key, fig, o, bd, f.RGBA(), w, h, roll)
}

// camMeasures are the camera's modulation sources this frame
// (attractor.CameraModValue), at rest while there is no frame.
func (r *Rack) camMeasures() videoin.Measures {
	f := r.camFrame()
	if f == nil {
		return videoin.Measures{X: 0.5, Y: 0.5}
	}
	c := &r.cam
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.meter.Measure(f)
}
