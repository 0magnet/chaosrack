package racklink

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// The calls pkg/rackmcp's slow_motion records every frame a page draws with: a
// start, and a stop that answers them.
const (
	OpSlowMotionStart = "slowmotionstart"
	OpSlowMotionStop  = "slowmotionstop"
)

// SlowMotion is every frame a page drew for a while.
type SlowMotion struct {
	// Sheet is the frames as one picture, a data URL: Columns of them across,
	// each W by H in the top left of a cell PitchW by PitchH.
	Sheet   string `json:"sheet"`
	Columns int    `json:"columns"`
	W       int    `json:"w"`
	H       int    `json:"h"`
	PitchW  int    `json:"pitch_w"`
	PitchH  int    `json:"pitch_h"`
	// MS is each frame's time on the page's clock, Audio the audio clock as it
	// was drawn, and Camera how large the view showed a figure of size 1.
	MS     []float64 `json:"ms"`
	Audio  []float64 `json:"audio"`
	Camera []float64 `json:"camera"`
	// Pending says the frames are not packed yet: ask again.
	Pending bool `json:"pending,omitempty"`
}

// PageSlowMotioner is a page that can keep every frame it draws. A page built
// before it answers "no operation".
type PageSlowMotioner interface {
	SlowMotionStart(seconds float64, w, h int) error
	SlowMotionStop() (SlowMotion, error)
}

type slowMotionArgs struct {
	Seconds float64 `json:"seconds"`
	W       int     `json:"w"`
	H       int     `json:"h"`
}

// answerSlowMotioner answers the recording calls, and reports false for any
// other op.
func answerSlowMotioner(rack PageRack, r Request) (json.RawMessage, bool, error) {
	if r.Op != OpSlowMotionStart && r.Op != OpSlowMotionStop {
		return nil, false, nil
	}
	p, ok := rack.(PageSlowMotioner)
	if !ok {
		return nil, true, fmt.Errorf("racklink: no operation %q", r.Op)
	}
	if r.Op == OpSlowMotionStart {
		var a slowMotionArgs
		if err := json.Unmarshal(r.Args, &a); err != nil {
			return nil, true, err
		}
		return json.RawMessage("true"), true, p.SlowMotionStart(a.Seconds, a.W, a.H)
	}
	s, err := p.SlowMotionStop()
	if err != nil {
		return nil, true, err
	}
	b, err := json.Marshal(s)
	return b, true, err
}

// SlowMotionStart has the page keep every frame it draws for seconds.
func (cl *Client) SlowMotionStart(seconds float64, w, h int) error {
	return cl.playWaiting(OpSlowMotionStart, slowMotionArgs{Seconds: seconds, W: w, H: h}, nil, shotWait)
}

// slowMotionPoll is how often a page packing its frames is asked for them.
const slowMotionPoll = 100 * time.Millisecond

// SlowMotionStop ends the recording and answers its frames, once the page has
// packed them.
func (cl *Client) SlowMotionStop() (SlowMotion, error) {
	for until := time.Now().Add(observeWait); ; time.Sleep(slowMotionPoll) {
		var s SlowMotion
		err := cl.playWaiting(OpSlowMotionStop, nil, &s, observeWait)
		if err != nil || !s.Pending {
			return s, err
		}
		if time.Now().After(until) {
			return s, errors.New("the page did not pack its frames in time")
		}
	}
}
