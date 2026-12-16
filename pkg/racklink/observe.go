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
// the stop, and every time is on its audio clock.
const (
	OpObserveStart = "observestart"
	OpObserveClock = "observeclock"
	OpObserveFrame = "observeframe"
	OpObserveStop  = "observestop"
)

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
	// ObserveStop stops keeping the sound and answers it: its rate, the
	// clock time of its first sample, and its samples as 16-bit stereo,
	// little-endian and interleaved.
	ObserveStop() (rate int, start float64, pcm []byte, err error)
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

type observeStopAnswer struct {
	Rate  int     `json:"rate"`
	Start float64 `json:"start"`
	PCM   string  `json:"pcm"` // base64
}

// observeWait is how long the stop waits for the page, which sends up to
// observeSecondsMax seconds of sound.
const observeWait = 60 * time.Second

// answerObserver answers the observing calls, and reports false for any
// other op.
func answerObserver(rack PageRack, r Request) (json.RawMessage, bool, error) {
	switch r.Op {
	case OpObserveStart, OpObserveClock, OpObserveFrame, OpObserveStop:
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
		finite := map[string]float64{}
		for k, v := range m {
			if !math.IsNaN(v) && !math.IsInf(v, 0) {
				finite[k] = v
			}
		}
		b, err := json.Marshal(observeFrameAnswer{Scene: json.RawMessage(scene), At: at, Measures: finite})
		return b, true, err
	default:
		rate, start, pcm, err := o.ObserveStop()
		if err != nil {
			return nil, true, err
		}
		b, err := json.Marshal(observeStopAnswer{Rate: rate, Start: start, PCM: base64.StdEncoding.EncodeToString(pcm)})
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
	return CaptureOfPCM(a.Rate, a.Start, pcm), nil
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
