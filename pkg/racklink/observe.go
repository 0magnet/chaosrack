package racklink

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/listen"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The calls an agent observes a page with (pkg/rackmcp's perform_observe
// and listen): the page keeps what its speakers play from the start until
// the stop, and every time is on its audio clock. A snap takes a frame on
// the GPU and reads it back only once the window is over.
const (
	OpObserveStart = "observestart"
	OpObserveClock = "observeclock"
	OpObserveFrame = "observeframe"
	OpObserveStop  = "observestop"
	OpObserveSnap  = "observesnap"
	OpObserveSnaps = "observesnaps"
	OpObserveTap   = "observetap"
)

// PageTapObserver is a page that can hear a point inside the rack instead
// of its speakers (listen.Taps). A page built before taps answers "no
// operation".
type PageTapObserver interface {
	// ObserveTap has the next observation hear tap, until its stop.
	ObserveTap(tap string) error
}

// PageSound is what a page heard over an observation: its rate, the clock
// time of its first sample, and its samples as 16-bit stereo,
// little-endian and interleaved; each source on its own as 16-bit mono,
// as long; and the voices it started.
type PageSound struct {
	Rate    int
	Start   float64
	PCM     []byte
	Sources map[string][]byte
	Played  []listen.Played
}

// PageObserver is what a page offers to be observed. A page built before
// these were added answers them "no operation".
type PageObserver interface {
	// ObserveStart starts keeping what the speakers play and plays notes,
	// their times from the audio clock time it answers.
	ObserveStart(notes []notesched.Note) (float64, error)
	// ObserveClock is the audio clock now.
	ObserveClock() (float64, error)
	// ObserveFrameJSON is the scene read now, w by h, as the picture
	// script writes it, the audio clock time it was read at, and the
	// measures then.
	ObserveFrameJSON(w, h int) (scene string, at float64, measures map[string]float64, err error)
	// ObserveSnap snaps the scene now, w by h, without reading it back,
	// and says the audio clock time and the measures then.
	ObserveSnap(w, h int) (at float64, measures map[string]float64, err error)
	// ObserveSnapsJSON reads back every snap since the start, in order, as
	// the picture script writes a scene.
	ObserveSnapsJSON() ([]string, error)
	// ObserveStop stops keeping the sound and answers it.
	ObserveStop() (PageSound, error)
}

type observeStartAnswer struct {
	Anchor float64 `json:"anchor"`
}

type observeFrameArgs struct {
	W int `json:"w"`
	H int `json:"h"`
}

type observeFrameAnswer struct {
	Scene    json.RawMessage    `json:"scene"`
	At       float64            `json:"at"`
	Measures map[string]float64 `json:"measures"`
}

type observeSnapAnswer struct {
	At       float64            `json:"at"`
	Measures map[string]float64 `json:"measures"`
}

type observeStopAnswer struct {
	Rate    int               `json:"rate"`
	Start   float64           `json:"start"`
	PCM     string            `json:"pcm"`               // base64
	Sources map[string]string `json:"sources,omitempty"` // base64, 16-bit mono
	Played  []listen.Played   `json:"played,omitempty"`
}

// observeWait is how long the stop waits for the page, which sends up to
// observeSecondsMax seconds of sound.
const observeWait = 60 * time.Second

// finiteOnly is m without its NaN and infinite values, which JSON cannot
// carry.
func finiteOnly(m map[string]float64) map[string]float64 {
	out := map[string]float64{}
	for k, v := range m {
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			out[k] = v
		}
	}
	return out
}

// answerObserver answers the observing calls, and reports false for any
// other op.
func answerObserver(rack PageRack, r Request) (json.RawMessage, bool, error) {
	switch r.Op {
	case OpObserveStart, OpObserveClock, OpObserveFrame, OpObserveStop, OpObserveSnap, OpObserveSnaps:
	case OpObserveTap:
		t, ok := rack.(PageTapObserver)
		if !ok {
			return nil, true, fmt.Errorf("racklink: no operation %q", r.Op)
		}
		var tap string
		if err := json.Unmarshal(r.Args, &tap); err != nil {
			return nil, true, err
		}
		return json.RawMessage("true"), true, t.ObserveTap(tap)
	default:
		return nil, false, nil
	}
	o, ok := rack.(PageObserver)
	if !ok {
		return nil, true, fmt.Errorf("racklink: no operation %q", r.Op)
	}
	switch r.Op {
	case OpObserveStart:
		var notes []notesched.Note
		if len(r.Args) > 0 {
			if err := json.Unmarshal(r.Args, &notes); err != nil {
				return nil, true, err
			}
		}
		anchor, err := o.ObserveStart(notes)
		if err != nil {
			return nil, true, err
		}
		b, err := json.Marshal(observeStartAnswer{Anchor: anchor})
		return b, true, err
	case OpObserveClock:
		at, err := o.ObserveClock()
		if err != nil {
			return nil, true, err
		}
		b, err := json.Marshal(at)
		return b, true, err
	case OpObserveFrame:
		var a observeFrameArgs
		if err := json.Unmarshal(r.Args, &a); err != nil {
			return nil, true, err
		}
		scene, at, m, err := o.ObserveFrameJSON(a.W, a.H)
		if err != nil {
			return nil, true, err
		}
		if !json.Valid([]byte(scene)) {
			return nil, true, errors.New("racklink: the page's scene is not JSON")
		}
		b, err := json.Marshal(observeFrameAnswer{Scene: json.RawMessage(scene), At: at, Measures: finiteOnly(m)})
		return b, true, err
	case OpObserveSnap:
		var a observeFrameArgs
		if err := json.Unmarshal(r.Args, &a); err != nil {
			return nil, true, err
		}
		at, m, err := o.ObserveSnap(a.W, a.H)
		if err != nil {
			return nil, true, err
		}
		b, err := json.Marshal(observeSnapAnswer{At: at, Measures: finiteOnly(m)})
		return b, true, err
	case OpObserveSnaps:
		scenes, err := o.ObserveSnapsJSON()
		if err != nil {
			return nil, true, err
		}
		raw := make([]json.RawMessage, len(scenes))
		for i, s := range scenes {
			if !json.Valid([]byte(s)) {
				return nil, true, errors.New("racklink: the page's scene is not JSON")
			}
			raw[i] = json.RawMessage(s)
		}
		b, err := json.Marshal(raw)
		return b, true, err
	default:
		snd, err := o.ObserveStop()
		if err != nil {
			return nil, true, err
		}
		a := observeStopAnswer{Rate: snd.Rate, Start: snd.Start, PCM: base64.StdEncoding.EncodeToString(snd.PCM), Played: snd.Played}
		if len(snd.Sources) > 0 {
			a.Sources = map[string]string{}
			for k, v := range snd.Sources {
				a.Sources[k] = base64.StdEncoding.EncodeToString(v)
			}
		}
		b, err := json.Marshal(a)
		return b, true, err
	}
}

// playWaiting is play, waiting up to wait.
func (cl *Client) playWaiting(op string, args, out any, wait time.Duration) error {
	err := cl.callWaiting(op, args, out, wait)
	if err != nil && strings.Contains(err.Error(), "racklink: no operation") {
		return fmt.Errorf("%s: %w", op, ErrPageOld)
	}
	return err
}

// ObserveStart starts keeping what the page's speakers play and plays
// notes, their times from the audio clock time it answers.
func (cl *Client) ObserveStart(notes []notesched.Note) (float64, error) {
	var a observeStartAnswer
	err := cl.play(OpObserveStart, notes, &a)
	return a.Anchor, err
}

// ObserveTap has the page's next observation hear tap (listen.Taps).
func (cl *Client) ObserveTap(tap string) error {
	return cl.playWaiting(OpObserveTap, tap, nil, shotWait)
}

// ObserveClock is the page's audio clock now.
func (cl *Client) ObserveClock() (float64, error) {
	var at float64
	err := cl.play(OpObserveClock, nil, &at)
	return at, err
}

// ObserveFrame is the page's scene read now, w by h, the audio clock time
// it was read at, and the measures then.
func (cl *Client) ObserveFrame(w, h int) (*rackpic.Image, float64, map[string]float64, error) {
	var a observeFrameAnswer
	if err := cl.playWaiting(OpObserveFrame, observeFrameArgs{W: w, H: h}, &a, shotWait); err != nil {
		return nil, 0, nil, err
	}
	var m rackpic.Image
	if err := json.Unmarshal(a.Scene, &m); err != nil {
		return nil, 0, nil, err
	}
	if m.Err != "" {
		return nil, a.At, a.Measures, errors.New(m.Err)
	}
	return &m, a.At, a.Measures, nil
}

// ObserveSnap snaps the page's scene now, w by h, read back later, and
// says the audio clock time and the measures then.
func (cl *Client) ObserveSnap(w, h int) (float64, map[string]float64, error) {
	var a observeSnapAnswer
	err := cl.play(OpObserveSnap, observeFrameArgs{W: w, H: h}, &a)
	return a.At, a.Measures, err
}

// ObserveSnapsRead reads back every snap since the start, in order.
func (cl *Client) ObserveSnapsRead() ([]*rackpic.Image, error) {
	var raw []json.RawMessage
	if err := cl.playWaiting(OpObserveSnaps, nil, &raw, observeWait); err != nil {
		return nil, err
	}
	out := make([]*rackpic.Image, len(raw))
	for i, r := range raw {
		var m rackpic.Image
		if err := json.Unmarshal(r, &m); err != nil {
			return nil, err
		}
		if m.Err != "" {
			return nil, fmt.Errorf("snap %d: %s", i+1, m.Err)
		}
		out[i] = &m
	}
	return out, nil
}

// ObserveStop stops keeping the page's sound and answers it.
func (cl *Client) ObserveStop() (listen.Capture, error) {
	var a observeStopAnswer
	if err := cl.playWaiting(OpObserveStop, nil, &a, observeWait); err != nil {
		return listen.Capture{}, err
	}
	pcm, err := base64.StdEncoding.DecodeString(a.PCM)
	if err != nil {
		return listen.Capture{}, err
	}
	c := CaptureOfPCM(a.Rate, a.Start, pcm)
	for k, v := range a.Sources {
		b, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			return listen.Capture{}, err
		}
		if c.Sources == nil {
			c.Sources = map[string][]float32{}
		}
		s := make([]float32, len(b)/2)
		for i := range s {
			s[i] = float32(int16(binary.LittleEndian.Uint16(b[2*i:]))) / 32768 //nolint:gosec // 16-bit PCM is two's complement
		}
		c.Sources[k] = s
	}
	c.Played = a.Played
	return c, nil
}

// CaptureOfPCM is 16-bit stereo, little-endian and interleaved, as a
// capture.
func CaptureOfPCM(rate int, start float64, pcm []byte) listen.Capture {
	n := len(pcm) / 4
	c := listen.Capture{Rate: rate, Start: start, L: make([]float32, n), R: make([]float32, n)}
	for i := range n {
		c.L[i] = float32(int16(binary.LittleEndian.Uint16(pcm[4*i:]))) / 32768   //nolint:gosec // 16-bit PCM is two's complement
		c.R[i] = float32(int16(binary.LittleEndian.Uint16(pcm[4*i+2:]))) / 32768 //nolint:gosec // as above
	}
	return c
}

// PCMOfCapture is the samples l and r as 16-bit stereo, little-endian and
// interleaved, clipped to full scale.
func PCMOfCapture(l, r []float32) []byte {
	out := make([]byte, 4*len(l))
	for i := range l {
		rv := l[i]
		if i < len(r) {
			rv = r[i]
		}
		binary.LittleEndian.PutUint16(out[4*i:], uint16(pcm16(l[i]))) //nolint:gosec // 16-bit PCM is two's complement
		binary.LittleEndian.PutUint16(out[4*i+2:], uint16(pcm16(rv))) //nolint:gosec // as above
	}
	return out
}

func pcm16(v float32) int16 {
	return int16(min(max(math.Round(float64(v)*32768), -32768), 32767))
}

// PCMOfMono is the samples x as 16-bit mono, little-endian, clipped to full
// scale.
func PCMOfMono(x []float32) []byte {
	out := make([]byte, 2*len(x))
	for i, v := range x {
		binary.LittleEndian.PutUint16(out[2*i:], uint16(pcm16(v))) //nolint:gosec // 16-bit PCM is two's complement
	}
	return out
}
