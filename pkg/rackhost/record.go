package rackhost

import (
	"context"
	"errors"
	"fmt"
	"image"
	"runtime"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/videotake"
)

// The Record module, natively: RECORD starts a take of the scene, or of the region
// dragged on it (recordregion.go), and pressed again, or STOP, ends it. FORMAT says
// whether it is a WebM with what the speakers play, which takes ffmpeg, or a GIF. The
// file goes in the directory SaveDirSet names, the working directory by default.

const (
	recordSwitch    = "rec-sw"
	recordGIFSwitch = "rec-gif-sw"
)

const (
	recordWebM = "webm"
	recordGIF  = "gif"
)

// recordWideLeast is the least width of a take drawn on the CPU: a picture worth
// keeping, not a terminal's cells.
const recordWideLeast = 480

// recordSideLeast is the least side of a WebM. A codec works in blocks.
const recordSideLeast = 16

// recorder is the take running.
type recorder struct {
	on     bool
	start  time.Time
	format string
	area   recordArea
	// take is nil until the scene is drawn, whose size it has.
	take videotake.Take
}

// recordFormat is the format FORMAT stands at. Called with r.mu held.
func (r *Rack) recordFormat() string {
	if r.value(recordGIFSwitch) == "1" || runtime.GOOS == "js" { // a page has the browser's encoder, not this
		return recordGIF
	}
	return recordWebM
}

// recordTakeSize is the size of a take in format of a picture's part.
func recordTakeSize(format string, part image.Point) image.Point {
	if format == recordGIF {
		k := attractor.RecGIFScale(float64(part.X), float64(part.Y))
		return image.Pt(max(int(float64(part.X)*k), 1), max(int(float64(part.Y)*k), 1))
	}
	// Two pixels share a color, both ways.
	return image.Pt(max(part.X&^1, recordSideLeast), max(part.Y&^1, recordSideLeast))
}

// recordFit is how large a scene of whole is drawn for a take of size of its area, and
// which part of that is the take's. A window made another size since fits in it.
func recordFit(area recordArea, whole, size image.Point) (drawn image.Point, crop image.Rectangle) {
	part := area.on(whole)
	if d := part.Size().Sub(size); d.X >= 0 && d.X <= 1 && d.Y >= 0 && d.Y <= 1 {
		return whole, image.Rectangle{Min: part.Min, Max: part.Min.Add(size)}
	}
	k := min(float64(size.X)/float64(part.Dx()), float64(size.Y)/float64(part.Dy()))
	drawn = image.Pt(max(int(float64(whole.X)*k+0.5), 1), max(int(float64(whole.Y)*k+0.5), 1))
	crop = area.on(drawn)
	crop.Max = image.Pt(min(crop.Max.X, crop.Min.X+size.X), min(crop.Max.Y, crop.Min.Y+size.Y))
	return drawn, crop
}

// recordWholeCPU is the size a w by h scene of pixels shape times as tall as wide has
// for a take, drawn on the CPU.
func recordWholeCPU(w, h int, shape float64) image.Point {
	k := max(1, recordWideLeast/float64(max(w, 1)))
	return image.Pt(max(int(float64(w)*k+0.5), 1), max(int(float64(h)*k*shape+0.5), 1))
}

// recordBegin starts the take's file, if that waits for the first picture of the scene,
// which is whole. Called with r.mu held.
func (r *Rack) recordBegin(whole image.Point, at time.Time) bool {
	rc := &r.rec
	r.region.whole = whole
	if !rc.on || rc.take != nil {
		return rc.on
	}
	size := recordTakeSize(rc.format, rc.area.on(whole).Size())
	if rc.format == recordGIF {
		rc.take = videotake.GIFStart(r.saveDir, size, attractor.RecGIFRate, attractor.RecGIFFramesMost, at)
	} else {
		bits := attractor.RecBitrate(float64(size.X), float64(size.Y), attractor.RecVideoRate)
		t, err := videotake.WebMStart(r.saveDir, size, sampleRate, attractor.RecVideoRate, bits, at)
		if err != nil {
			r.recordFailed(err)
			return false
		}
		rc.take = t
	}
	s := r.sound
	s.mu.Lock()
	s.take = rc.take
	s.mu.Unlock()
	return true
}

// recordFrame is how the take is given the picture made at at of a scene of whole, or
// nil when it wants none. Called with r.mu held.
func (r *Rack) recordFrame(whole image.Point, at time.Time) *sceneframe.Take {
	if !r.recordBegin(whole, at) || !r.rec.take.FrameDue(at) {
		return nil
	}
	take := r.rec.take
	drawn, crop := recordFit(r.rec.area, whole, take.Size())
	if crop.Size() == take.Size() {
		return &sceneframe.Take{Size: drawn, Crop: crop, Into: take.FrameBuffer, Done: func(m *image.RGBA) { take.FrameTake(m, at) }}
	}
	return &sceneframe.Take{
		Size: drawn, Crop: crop, Into: func() *image.RGBA { return image.NewRGBA(image.Rectangle{Max: crop.Size()}) },
		Done: func(m *image.RGBA) {
			if to := take.FrameBuffer(); to != nil {
				recordCentered(to, m)
				take.FrameTake(to, at)
			}
		},
	}
}

// recordCentered lays m, no larger than to, in the middle of to on black.
func recordCentered(to, m *image.RGBA) {
	for i := range to.Pix {
		to.Pix[i] = 0
		if i%4 == 3 {
			to.Pix[i] = 255
		}
	}
	at := to.Rect.Size().Sub(m.Rect.Size()).Div(2)
	for y := range m.Rect.Dy() {
		copy(to.Pix[to.PixOffset(at.X, at.Y+y):], m.Pix[y*m.Stride:][:4*m.Rect.Dx()])
	}
}

// recordPicture gives t its part of m, a picture drawn on the CPU at its size.
func recordPicture(t *sceneframe.Take, m *rackpic.Image) {
	if t == nil || m == nil || m.W != t.Size.X || m.H != t.Size.Y {
		return
	}
	to := t.Into()
	if to == nil {
		return
	}
	for y := range t.Crop.Dy() {
		from := m.Px[3*((t.Crop.Min.Y+y)*m.W+t.Crop.Min.X):]
		row := to.Pix[y*to.Stride:]
		for x := range t.Crop.Dx() {
			row[4*x], row[4*x+1], row[4*x+2], row[4*x+3] = from[3*x], from[3*x+1], from[3*x+2], 255
		}
	}
	t.Done(to)
}

// recordPress is RECORD or STOP pressed. Called with r.mu held.
func (r *Rack) recordPress(id string) bool {
	to := "0"
	if id == "rec-btn" && !r.rec.on {
		to = "1"
	}
	_ = r.set(recordSwitch, to) //nolint:errcheck // recordFailed says it
	return true
}

// recordSwitched has the region or the take follow its switch id, which AREA, RECORD and
// STOP turn. Called with r.mu held.
func (r *Rack) recordSwitched(id string) error {
	if id == recordRegionSwitch {
		r.region.switched(r.value(id) == "1")
		return nil
	}
	on := r.value(recordSwitch) == "1"
	switch {
	case on == r.rec.on:
	case !on:
		r.recordEnd()
	case !r.powered():
		r.recordSwitchDown()
		return errUnpowered
	default:
		format := r.recordFormat()
		if format == recordWebM {
			if err := videotake.WebMReady(); err != nil {
				r.recordFailed(err)
				return err
			}
		}
		r.rec = recorder{on: true, start: r.sound.now(), format: format, area: r.region.at}
		r.recordSay("")
		r.showMeter([]attractor.Readout{{ID: "rec-status", Text: attractor.RecTimecode(0)}})
	}
	return nil
}

// recordSwitchDown puts the take's switch where no take leaves it. Called with r.mu held.
func (r *Rack) recordSwitchDown() {
	if i, ok := r.byID[recordSwitch]; ok {
		r.ctls[i].Value = "0"
	}
}

// recordFailed is no take, for err. Called with r.mu held.
func (r *Rack) recordFailed(err error) {
	r.rec = recorder{}
	r.recordSwitchDown()
	r.showMeter([]attractor.Readout{{ID: "rec-log", Text: "not saved: " + err.Error()}})
	r.recordSay(err.Error())
	if done := r.recDone; done != nil {
		r.recDone = nil
		done <- recordResult{err: err}
	}
}

// recordTrouble is what the status line says of a take until until.
type recordTrouble struct {
	said  string
	until time.Time
}

// recordTroubleFor is how long that is.
const recordTroubleFor = 30 * time.Second

func (r *Rack) recordSay(said string) {
	r.recTrouble.Store(&recordTrouble{said, r.sound.now().Add(recordTroubleFor)})
}

// recordErr is what the status line is to say of the last take, or nil.
func (r *Rack) recordErr(now time.Time) error {
	if t := r.recTrouble.Load(); t != nil && t.said != "" && now.Before(t.until) {
		return errors.New(t.said)
	}
	return nil
}

// recordEnd ends the take: its file is finished off the panel's turn. Called with r.mu
// held.
func (r *Rack) recordEnd() {
	rc := r.rec
	r.rec = recorder{}
	r.recordSwitchDown()
	s := r.sound
	s.mu.Lock()
	s.take = nil
	s.mu.Unlock()
	done := r.recDone
	r.recDone = nil
	at := s.now()
	r.showMeter([]attractor.Readout{{ID: "rec-log", Text: "saving…"}})
	r.recSaving.Go(func() {
		w := videotake.Written{Err: videotake.ErrNoFrames}
		if rc.take != nil {
			w = rc.take.End(at)
		}
		line := attractor.RecLogLine(rc.format, int(w.Length.Seconds()), w.Bytes)
		switch {
		case w.Err != nil && w.File == "":
			line = "not saved: " + w.Err.Error()
		case w.Err != nil:
			w.Err = fmt.Errorf("the take ended early: %w. What it had is in %s", w.Err, w.File)
		}
		if done != nil {
			done <- recordResult{file: w.File, err: w.Err}
		}
		r.mu.Lock()
		defer r.mu.Unlock()
		if w.File != "" {
			r.recSaved = w.File
		}
		if w.Err != nil {
			r.recordSay(w.Err.Error())
		}
		r.showMeter([]attractor.Readout{{ID: "rec-log", Text: line}})
	})
}

// recordLook runs the counter, and ends a take that has ended by itself. Called with r.mu
// held, each time the panel looks.
func (r *Rack) recordLook() {
	if !r.rec.on {
		r.wavLook(true)
		return
	}
	r.wavLook(false)
	now := r.sound.now()
	r.showMeter([]attractor.Readout{{ID: "rec-status", Text: attractor.RecTimecode(int(now.Sub(r.rec.start).Seconds()))}})
	if r.rec.take == nil {
		return
	}
	r.rec.take.Look(now)
	select {
	case <-r.rec.take.Ended():
		r.recordEnd()
	default:
	}
}

// recordClose ends the takes running and waits for their files.
func (r *Rack) recordClose() {
	r.mu.Lock()
	if r.rec.on {
		r.recordEnd()
	}
	r.wavEnd()
	r.mu.Unlock()
	r.recSaving.Wait()
}

// recordResult is where an ended take went, or why it went nowhere.
type recordResult struct {
	file string
	err  error
}

// SaveDirSet names the directory takes and exports are written to; "" is
// the working directory.
func (r *Rack) SaveDirSet(dir string) {
	r.mu.Lock()
	r.saveDir = dir
	r.mu.Unlock()
}

// RecordStart starts a take of the scene, as RECORD does. The scene must be
// drawn for the take to keep frames.
func (r *Rack) RecordStart() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.rec.on {
		return errors.New("a take is already running")
	}
	return r.set(recordSwitch, "1")
}

// RecordStop ends the take, as STOP does, and reports the file it was
// written to once it has been.
func (r *Rack) RecordStop(ctx context.Context) (string, error) {
	r.mu.Lock()
	if !r.rec.on {
		r.mu.Unlock()
		return "", errors.New("no take is running")
	}
	done := make(chan recordResult, 1)
	r.recDone = done
	r.recordEnd()
	r.mu.Unlock()
	select {
	case res := <-done:
		return res.file, res.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

// recordScreen is what the recorder's monitor has over its picture.
type recordScreen struct {
	area              recordArea
	time, tally, foot string
}

// recordScreenNow is that now. Called with r.mu held.
func (r *Rack) recordScreenNow() *recordScreen {
	s, now := r.sound, r.sound.now()
	s.mu.Lock()
	wav, wavStart := s.wav.on, s.wav.start
	s.mu.Unlock()
	scr := &recordScreen{area: r.region.at, time: attractor.RecTimecode(0)}
	format, frames := r.recordFormat(), -1
	since := func(start time.Time) string { return attractor.RecTimecode(int(now.Sub(start).Seconds())) }
	switch {
	case r.rec.on:
		format, scr.area = r.rec.format, r.rec.area
		scr.time, scr.tally = since(r.rec.start), "REC"
		if format == recordGIF {
			scr.tally, frames = "REC GIF", 0
			if r.rec.take != nil {
				frames = r.rec.take.Frames()
			}
		}
	case wav:
		scr.time, scr.tally = since(wavStart), "REC WAV"
	}
	size := scr.area.on(r.region.whole).Size()
	scr.foot = strings.TrimSpace(attractor.RecMonitorFoot(format, size.X, size.Y, scr.area.chosen(), frames))
	return scr
}

// shrink is m resampled to w by h, nearest pixel.
func shrink(m *rackpic.Image, w, h int) *rackpic.Image {
	out := &rackpic.Image{W: w, H: h, Px: make([]byte, 3*w*h)}
	for y := range h {
		sy := min(y*m.H/h, m.H-1)
		for x := range w {
			sx := min(x*m.W/w, m.W-1)
			copy(out.Px[3*(y*w+x):3*(y*w+x)+3], m.Px[3*(sy*m.W+sx):3*(sy*m.W+sx)+3])
		}
	}
	return out
}
