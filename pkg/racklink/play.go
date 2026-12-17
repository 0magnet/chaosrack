package racklink

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The calls an agent plays a page with (pkg/rackmcp), beside the panel's.
const (
	OpMeasures     = "measures"
	OpModelControl = "modelcontrol"
	OpLinkLoad     = "linkload"
	OpRecordStart  = "recordstart"
	OpRecordStop   = "recordstop"
)

// PagePlayer is what a page offers an agent beyond the panel's calls. A page
// built before these were added answers them "no operation".
type PagePlayer interface {
	Measures() map[string]float64
	ModelControl() string
	LinkLoad(link string, merge bool) (applied, skipped, reset []string, err error)
	RecordStart() error
	RecordStop() (string, error)
}

type linkArgs struct {
	Link  string `json:"link"`
	Merge bool   `json:"merge,omitempty"`
}

type linkAnswer struct {
	Applied []string `json:"applied"`
	Skipped []string `json:"skipped"`
	Reset   []string `json:"reset"`
}

type recordAnswer struct {
	File string `json:"file"`
}

// answerPlayer answers the agent's calls, and reports false for any other op.
func answerPlayer(rack PageRack, r Request) (json.RawMessage, bool, error) {
	switch r.Op {
	case OpMeasures, OpModelControl, OpLinkLoad, OpRecordStart, OpRecordStop:
	default:
		return nil, false, nil
	}
	p, ok := rack.(PagePlayer)
	if !ok {
		return nil, true, fmt.Errorf("racklink: no operation %q", r.Op)
	}
	switch r.Op {
	case OpMeasures:
		m := map[string]float64{}
		for k, v := range p.Measures() {
			if !math.IsNaN(v) && !math.IsInf(v, 0) {
				m[k] = v
			}
		}
		b, err := json.Marshal(m)
		return b, true, err
	case OpModelControl:
		b, err := json.Marshal(p.ModelControl())
		return b, true, err
	case OpLinkLoad:
		var a linkArgs
		if err := json.Unmarshal(r.Args, &a); err != nil {
			return nil, true, err
		}
		applied, skipped, reset, err := p.LinkLoad(a.Link, a.Merge)
		if err != nil {
			return nil, true, err
		}
		b, err := json.Marshal(linkAnswer{Applied: applied, Skipped: skipped, Reset: reset})
		return b, true, err
	case OpRecordStart:
		return nil, true, p.RecordStart()
	default:
		file, err := p.RecordStop()
		if err != nil {
			return nil, true, err
		}
		b, err := json.Marshal(recordAnswer{File: file})
		return b, true, err
	}
}

// ErrPageOld is the answer of a page built before a call was added to the
// link: it is an older chaosrack, and reloading it fetches the new one.
var ErrPageOld = errors.New("the page is an older chaosrack that does not have this call; reload it")

// play makes a call of the agent's, and names an older page's refusal.
func (cl *Client) play(op string, args, out any) error {
	err := cl.call(op, args, out)
	if err != nil && strings.Contains(err.Error(), "racklink: no operation") {
		return fmt.Errorf("%s: %w", op, ErrPageOld)
	}
	return err
}

// Measures is what the page hears and sees now, by the names the native
// rack's measures have (sound/level, camera/motion and the rest).
func (cl *Client) Measures() (map[string]float64, error) {
	m := map[string]float64{}
	err := cl.play(OpMeasures, nil, &m)
	return m, err
}

// ModelControl is the id of the control that chooses the page's model.
func (cl *Client) ModelControl() (string, error) {
	var id string
	err := cl.play(OpModelControl, nil, &id)
	return id, err
}

// LinkLoad sets the page as permalink link says, and says which of its keys
// were taken, which were skipped and which controls went back to their
// defaults. With merge only the link's keys are set.
func (cl *Client) LinkLoad(link string, merge bool) (applied, skipped, reset []string, err error) {
	var a linkAnswer
	err = cl.play(OpLinkLoad, linkArgs{Link: link, Merge: merge}, &a)
	return a.Applied, a.Skipped, a.Reset, err
}

// RecordStart presses the page's RECORD.
func (cl *Client) RecordStart() error { return cl.play(OpRecordStart, nil, nil) }

// RecordStop presses the page's STOP, and says where the take goes.
func (cl *Client) RecordStop(context.Context) (string, error) {
	var a recordAnswer
	err := cl.play(OpRecordStop, nil, &a)
	return a.File, err
}

// shotWait is how long a screenshot waits for the page: a large one is
// read back from the GPU and sent as several megabytes of JSON.
const shotWait = 30 * time.Second

type shotArgs struct {
	W     int     `json:"w"`
	H     int     `json:"h"`
	Shape float64 `json:"shape"`
	Fresh bool    `json:"fresh"`
}

// SceneFresh is the scene as the page draws it this moment. Scene answers
// the sample read the time before, which a panel watching four times a
// second never sees but a single screenshot after a change would. A page
// built before fresh was asked for answers that sample.
func (cl *Client) SceneFresh(w, h int, shape float64) (*rackpic.Image, error) {
	var m rackpic.Image
	if err := cl.callWaiting(OpScene, shotArgs{W: w, H: h, Shape: shape, Fresh: true}, &m, shotWait); err != nil {
		return nil, err
	}
	if m.Err != "" {
		return nil, errors.New(m.Err)
	}
	return &m, nil
}
