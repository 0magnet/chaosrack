package rackhost

import (
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/acoustics"
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The Measure module here (attractor's modulemeasure.go).

// roomPath is this rack's own control for the calibration file to load, which the page
// has a file picker for.
const roomPath = "room-cal-path"

// roomRack is the module: what it measured and its display. All of it is under r.mu.
type roomRack struct {
	meter attractor.RoomMeter
	ready bool // what was kept is read

	pic   *image.RGBA
	face  attractor.RoomFace
	color int
}

// roomSweep is a sweep on its way to the speakers, after the effects. The sound's lock
// guards it.
type roomSweep struct {
	samples []float32
	at      int
	begins  func() // called as the first sample is made
}

// render adds the sweep to both speakers, and is false once it is over.
func (w *roomSweep) render(left, right []float32) bool {
	if w.at == 0 {
		w.begins()
	}
	rest := w.samples[w.at:]
	n := min(len(rest), len(left))
	for i, x := range rest[:n] {
		left[i] += x
		right[i] += x
	}
	w.at += n
	return n < len(rest)
}

// roomLine is a way out by the rack's speakers and in by the microphone.
type roomLine struct {
	s     *sound
	sweep *roomSweep

	mu          sync.Mutex
	stop        func()
	err         error
	since       time.Time // of the input being opened, or the sweep sent
	came, plays bool      // sound has come in, and the sweep gone out
	shut        bool
	left, right []float32
	needs       int
}

// roomSilentMost is how long an open input may bring nothing, and the speakers not begin.
const roomSilentMost = 4 * time.Second

// roomLineOpen opens the microphone, or the input that the rack was started with. Called
// with r.mu held.
func (r *Rack) roomLineOpen() (attractor.RoomLine, error) {
	s := r.sound
	s.mu.Lock()
	speaker, chosen := s.speaker, !s.mic.on && r.audioSource != "monitor"
	s.mu.Unlock()
	switch {
	case speaker == nil:
		return nil, errors.New("no speakers here")
	case r.fed:
		return nil, errors.New("no input here")
	}
	source := captureMic
	if chosen {
		source = r.audioSource
	}
	l := &roomLine{s: s}
	micPermissionMu.Lock()
	ask := micPermissionAsk
	micPermissionMu.Unlock()
	if ask == nil || source != captureMic {
		l.open(source)
		return l, nil
	}
	go ask(func(granted bool) {
		if !granted {
			l.fail(errors.New("microphone not allowed"))
			return
		}
		l.open(source)
	})
	return l, nil
}

func (l *roomLine) open(source string) {
	stop, err := startCapture(source, l.write)
	l.mu.Lock()
	defer l.mu.Unlock()
	switch {
	case errors.Is(err, errCaptureNone):
		l.err = errors.New("no input here")
	case err != nil:
		l.err = fmt.Errorf("input: %w", err)
	case l.shut:
		stop()
	default:
		l.stop, l.since = stop, time.Now()
	}
}

func (l *roomLine) fail(err error) {
	l.mu.Lock()
	l.err = err
	l.mu.Unlock()
}

// write takes a chunk of the input, interleaved left and right.
func (l *roomLine) write(p []float32) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.came = l.came || len(p) > 0
	if !l.plays {
		return nil
	}
	for i := 0; i+1 < len(p) && len(l.left) < l.needs; i += 2 {
		l.left, l.right = append(l.left, p[i]), append(l.right, p[i+1])
	}
	return nil
}

func (l *roomLine) Rates() (play, record int, err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	switch {
	case l.err != nil:
		return 0, 0, l.err
	case l.came:
		return sampleRate, sampleRate, nil
	case l.stop != nil && time.Since(l.since) > roomSilentMost:
		return 0, 0, errors.New("no sound comes in")
	}
	return sampleRate, 0, nil
}

func (l *roomLine) Play(s acoustics.LogSweep, seconds float64) error {
	l.mu.Lock()
	l.needs, l.since = int(seconds*sampleRate), time.Now()
	l.mu.Unlock()
	l.sweep = &roomSweep{samples: s.Samples(sampleRate), begins: func() {
		l.mu.Lock()
		l.plays = true
		l.mu.Unlock()
	}}
	l.s.mu.Lock()
	l.s.sweep = l.sweep
	l.s.mu.Unlock()
	return nil
}

func (l *roomLine) Heard() (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.plays && l.err == nil && time.Since(l.since) > roomSilentMost {
		return 0, errors.New("the speakers are off")
	}
	return len(l.left), l.err
}

func (l *roomLine) Take() (left, right []float32) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.left, l.right
}

func (l *roomLine) Close() {
	l.s.mu.Lock()
	if l.sweep != nil && l.s.sweep == l.sweep {
		l.s.sweep = nil
	}
	l.s.mu.Unlock()
	l.mu.Lock()
	stop := l.stop
	l.stop, l.shut = nil, true
	l.mu.Unlock()
	if stop != nil {
		stop()
	}
}

// roomMeter is the module's measurements, with what was kept. Called with r.mu held.
func (r *Rack) roomMeter() *attractor.RoomMeter {
	if !r.room.ready {
		r.room.ready = true
		r.room.meter.Load(r.looksStore())
	}
	return &r.room.meter
}

// roomSet is a press of one of the module's buttons or a turn of CAL, and handled is
// false for any other control. Called with r.mu held.
func (r *Rack) roomSet(id, v string) (handled bool) {
	m := r.roomMeter()
	if id == attractor.RoomCalibration {
		m.CalibrationOn(v == attractor.RoomCalibrationOn)
		return true
	}
	if !controlspec.HandOnly(id) {
		return false
	}
	if v == "0" {
		return true // springing back
	}
	switch id {
	case attractor.RoomMeasure:
		if r.powered() {
			m.Press(r.roomLineOpen, r.number(attractor.RoomLevel), r.roomNow())
		}
	case attractor.RoomKeep:
		m.Keep(r.number(attractor.RoomSlot), r.looksStore())
	case attractor.RoomClear:
		m.Clear(r.number(attractor.RoomSlot), r.looksStore())
	case attractor.RoomLoad:
		if roomFiles {
			r.prompt = roomPath
		} else {
			m.Refuse(errors.New("cal: no files here"))
		}
	}
	_ = r.set(id, "0") //nolint:errcheck // the switch's own value
	return true
}

func (r *Rack) roomNow() float64 { return float64(r.sound.now().UnixNano()) / 1e6 }

// roomStep runs the measurement on, and has the model show one that is done. Called with
// r.mu held, once a frame.
func (r *Rack) roomStep() {
	m := r.roomMeter()
	if !m.Busy() {
		return
	}

	if !r.powered() {
		m.Stop()
	}
	if !m.Step(r.roomNow()) {
		return
	}
	id, position, ok := attractor.RoomShown(r.model())
	if !ok {
		_ = r.playModel(attractor.RoomModel) //nolint:errcheck // a model there is
		id, position, _ = attractor.RoomShown(attractor.RoomModel)
	}
	_ = r.set(id, position) //nolint:errcheck // a position the knob has
}

// roomFrame is the module's display. Called with r.mu held.
func (r *Rack) roomFrame(w, h int) *image.RGBA {
	d, face, color := &r.room, r.roomMeter().Face(r.number(attractor.RoomSlot), r.roomNow()), r.ledColorIndex()
	if d.pic != nil && d.pic.Rect.Dx() == w && d.pic.Rect.Dy() == h && d.face == face && d.color == color {
		return d.pic
	}
	d.pic, d.face, d.color = image.NewRGBA(image.Rect(0, 0, w, h)), face, color
	lit, dark := attractor.LooksLEDColors(color)
	attractor.RoomDraw(d.pic, face, lit, dark)
	return d.pic
}

// roomFileSet is Set for roomPath: the calibration is read with no lock held.
func (r *Rack) roomFileSet(path string) error {
	if path == "" {
		return nil
	}
	text, err := roomFileRead(path)
	r.mu.Lock()
	defer r.mu.Unlock()
	m := r.roomMeter()
	if err != nil {
		m.Refuse(errors.New("cal: no such file"))
		return fmt.Errorf("%s: %w", roomPath, err)
	}
	if err := m.CalibrationLoad(filepath.Base(path), text, r.looksStore()); err != nil {
		return fmt.Errorf("%s: %w", roomPath, err)
	}
	if i, ok := r.byID[roomPath]; ok {
		r.ctls[i].Value = path
	}
	if _, ok := r.byID[attractor.RoomCalibration]; ok {
		return r.set(attractor.RoomCalibration, attractor.RoomCalibrationOn)
	}
	return nil
}

// roomFileRead is the text of the file at path, one byte over the most at most.
func roomFileRead(path string) (string, error) {
	f, err := fileOpen(path)
	if err != nil {
		return "", err
	}
	defer f.Close() //nolint:errcheck // only read
	b, err := io.ReadAll(io.LimitReader(f, acoustics.CalibrationBytesMost+1))
	return string(b), err
}

// fileOpen opens a regular file: a pipe or a device can hold a read for good.
func fileOpen(path string) (*os.File, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", path)
	}
	return os.Open(path) //nolint:gosec // a file the person at the panel named
}

// roomPathControl is roomPath as a surface shows it.
var roomPathControl = racktui.Control{ControlInfo: controlspec.ControlInfo{ID: roomPath, Label: "calibration", IsText: true, Module: attractor.RoomModule}}
