// Package frametrace records a timeline of a front end's frames and of what
// happened between them (a model switched, a scene's layer changed its
// model or shader, a control set, a shader loaded), and finds the frames that
// stuttered and what came before each. pkg/rackmcp's smoothness_probe
// reads it from a page and from a native rack alike.
package frametrace

import (
	"slices"
	"sort"
)

// The kinds of event.
const (
	KindModel   = "model"   // the model switched
	KindLayer   = "layer"   // a scene's layer changed its model or its shader
	KindControl = "control" // a control was set to a new value
	KindShader  = "shader"  // a shader was loaded
)

// Event is something that happened at AtMS, of a kind, What it was, and
// how long the work it did there and then took, when that was timed.
type Event struct {
	AtMS float64 `json:"at_ms"`
	Kind string  `json:"kind"`
	What string  `json:"what"`
	MS   float64 `json:"ms,omitempty"`
}

// Frame is a frame drawn at AtMS, MS after the one before it. Hidden says
// the front end was hidden or in the background for some of that time.
type Frame struct {
	AtMS   float64 `json:"at_ms"`
	MS     float64 `json:"ms"`
	Hidden bool    `json:"hidden,omitempty"`
}

// Timeline is the frames and events recorded, their times in milliseconds
// from the start, and the display's interval when the front end knows it.
type Timeline struct {
	Seconds float64 `json:"seconds"`
	VsyncMS float64 `json:"vsync_ms,omitempty"`
	Frames  []Frame `json:"frames"`
	Events  []Event `json:"events"`
	// Dropped counts the events left out once eventsMax were kept.
	Dropped int `json:"dropped,omitempty"`
}

// The most a recording keeps.
const (
	framesMax = 60 * 240
	eventsMax = 20000
)

// Recorder records a timeline. The zero value is off; Start turns it on.
// It is not safe for concurrent use.
type Recorder struct {
	on      bool
	startMS float64
	lastMS  float64
	hidden  bool // the front end was hidden since the last frame
	tl      Timeline
}

// On reports whether the recorder records.
func (r *Recorder) On() bool { return r.on }

// Start starts a recording at nowMS, on the front end's clock.
func (r *Recorder) Start(nowMS float64) {
	*r = Recorder{on: true, startMS: nowMS, lastMS: -1}
	r.tl.Frames, r.tl.Events = []Frame{}, []Event{}
}

// Hidden says the front end was hidden or in the background at some time
// since the last frame.
func (r *Recorder) Hidden() {
	if r.on {
		r.hidden = true
	}
}

// Frame records a frame drawn at nowMS, hidden when the front end is not
// shown now.
func (r *Recorder) Frame(nowMS float64, hidden bool) {
	if !r.on || len(r.tl.Frames) >= framesMax {
		return
	}
	if r.lastMS >= 0 && nowMS > r.lastMS {
		r.tl.Frames = append(r.tl.Frames, Frame{AtMS: nowMS - r.startMS, MS: nowMS - r.lastMS, Hidden: hidden || r.hidden})
	}
	r.lastMS, r.hidden = nowMS, hidden
}

// Event records an event at nowMS.
func (r *Recorder) Event(nowMS float64, kind, what string) {
	if !r.on {
		return
	}
	if len(r.tl.Events) >= eventsMax {
		r.tl.Dropped++
		return
	}
	r.tl.Events = append(r.tl.Events, Event{AtMS: nowMS - r.startMS, Kind: kind, What: what})
}

// EventTimed records an event that started at startMS and whose work
// ended at endMS.
func (r *Recorder) EventTimed(startMS, endMS float64, kind, what string) {
	r.Event(startMS, kind, what)
	if n := len(r.tl.Events); r.on && n > 0 && r.tl.Events[n-1].AtMS == startMS-r.startMS {
		r.tl.Events[n-1].MS = endMS - startMS
	}
}

// Stop ends the recording at nowMS and answers it, with the display's
// interval vsyncMS, 0 for not known.
func (r *Recorder) Stop(nowMS, vsyncMS float64) Timeline {
	tl := r.tl
	// A timed event is kept when its work ends, after any it started.
	sort.SliceStable(tl.Events, func(i, j int) bool { return tl.Events[i].AtMS < tl.Events[j].AtMS })
	tl.Seconds = (nowMS - r.startMS) / 1000
	tl.VsyncMS = vsyncMS
	*r = Recorder{}
	return tl
}

// AfterMS is how long after an event the frames are counted as its.
const AfterMS = 500

// worstMax is how many of the longest frames a report names.
const worstMax = 12

// Report is what a timeline says about how smooth the frames were. A frame
// is late by 2 when it took over two of the display's intervals, and by 4
// over four. Frames while the front end was hidden are left out and
// counted apart.
type Report struct {
	Seconds  float64 `json:"seconds"`
	VsyncMS  float64 `json:"vsync_ms"`
	Frames   int     `json:"frames"`
	MeanMS   float64 `json:"mean_ms"`
	MedianMS float64 `json:"median_ms"`
	P95MS    float64 `json:"p95_ms"`
	MaxMS    float64 `json:"max_ms"`
	Over2    int     `json:"over_2_vsyncs"`
	Over4    int     `json:"over_4_vsyncs"`
	// HiddenFrames and HiddenMS are the frames left out, and Hidden says
	// in words that there were some.
	HiddenFrames int     `json:"hidden_frames,omitempty"`
	HiddenMS     float64 `json:"hidden_ms,omitempty"`
	Hidden       string  `json:"hidden,omitempty"`
	// Quiet is the frames more than AfterMS after any event but a control
	// set: how smooth the rack is on its own.
	Quiet Window `json:"quiet"`
	// Kinds is the frames within AfterMS after each kind of event.
	Kinds map[string]Window `json:"kinds"`
	// Events is each event but a control set with its own window, up to
	// the next such event or AfterMS, whichever comes first.
	Events []EventWindow `json:"events"`
	// Controls is each control set, how often and the frames after.
	Controls map[string]Window `json:"controls,omitempty"`
	// Worst is the longest frames, each with the events before it.
	Worst   []Worst `json:"worst"`
	Dropped int     `json:"events_dropped,omitempty"`
}

// Window is a stretch of frames: how many there were, how many events
// started it, its mean and longest frame, and how many were late.
type Window struct {
	Events int     `json:"events,omitempty"`
	Frames int     `json:"frames"`
	MeanMS float64 `json:"mean_ms"`
	MaxMS  float64 `json:"max_ms"`
	Over2  int     `json:"over_2_vsyncs"`
	Over4  int     `json:"over_4_vsyncs"`
}

// EventWindow is an event and its window.
type EventWindow struct {
	Event
	Window
}

// Worst is a long frame and what came before it: the newest event of any
// kind, and the newest that was not a control set, each with how long
// before the frame ended.
type Worst struct {
	AtMS       float64    `json:"at_ms"`
	MS         float64    `json:"ms"`
	Vsyncs     float64    `json:"vsyncs"`
	Before     *EventBack `json:"before,omitempty"`
	BeforeMain *EventBack `json:"before_main,omitempty"`
}

// EventBack is an event MSBefore a frame ended.
type EventBack struct {
	Event
	MSBefore float64 `json:"ms_before"`
}

// add counts frame f in w.
func (w *Window) add(f Frame, vsync float64) {
	w.MeanMS = (w.MeanMS*float64(w.Frames) + f.MS) / float64(w.Frames+1)
	w.Frames++
	w.MaxMS = max(w.MaxMS, f.MS)
	if f.MS > 2*vsync {
		w.Over2++
	}
	if f.MS > 4*vsync {
		w.Over4++
	}
}

// vsyncOf is the display's interval: the one the front end gave, or the
// shortest twentieth of the frames shown, no shorter than 4 ms. A front end
// that never kept up shows no frame as short as the display's, so the
// interval is taken as 60 a second's at the longest.
func vsyncOf(given float64, shown []float64) float64 {
	if given > 0 {
		return given
	}
	if len(shown) == 0 {
		return 1000.0 / 60
	}
	s := slices.Clone(shown)
	slices.Sort(s)
	return min(max(4, s[len(s)/20]), 1000.0/60)
}

// Report reads the timeline.
func (tl Timeline) Report() Report {
	var shown []Frame
	var ms []float64
	rep := Report{Seconds: tl.Seconds, Kinds: map[string]Window{}, Events: []EventWindow{}, Worst: []Worst{}, Dropped: tl.Dropped}
	for _, f := range tl.Frames {
		if f.Hidden {
			rep.HiddenFrames++
			rep.HiddenMS += f.MS
			continue
		}
		shown = append(shown, f)
		ms = append(ms, f.MS)
	}
	if rep.HiddenFrames > 0 {
		rep.Hidden = "The front end was hidden or in the background for some of the time: " +
			"the frames that span it are left out of every count."
	}
	vsync := vsyncOf(tl.VsyncMS, ms)
	rep.VsyncMS = vsync
	rep.Frames = len(shown)
	if len(ms) > 0 {
		s := slices.Clone(ms)
		slices.Sort(s)
		sum := 0.0
		for _, v := range s {
			sum += v
		}
		rep.MeanMS, rep.MedianMS = sum/float64(len(s)), s[len(s)/2]
		rep.P95MS, rep.MaxMS = s[min(len(s)-1, len(s)*95/100)], s[len(s)-1]
		for _, v := range s {
			if v > 2*vsync {
				rep.Over2++
			}
			if v > 4*vsync {
				rep.Over4++
			}
		}
	}
	var main []Event
	for _, e := range tl.Events {
		if e.Kind != KindControl {
			main = append(main, e)
		}
	}
	for i, e := range main {
		end := e.AtMS + AfterMS
		if i+1 < len(main) {
			end = min(end, main[i+1].AtMS)
		}
		ew := EventWindow{Event: e}
		for _, f := range shown {
			if f.AtMS > e.AtMS && f.AtMS <= end {
				ew.add(f, vsync)
			}
		}
		rep.Events = append(rep.Events, ew)
	}
	byKind := map[string][]Event{}
	for _, e := range tl.Events {
		byKind[e.Kind] = append(byKind[e.Kind], e)
	}
	for kind, es := range byKind {
		w := Window{Events: len(es)}
		for _, f := range shown {
			if after(es, f.AtMS) {
				w.add(f, vsync)
			}
		}
		rep.Kinds[kind] = w
	}
	if ctl := byKind[KindControl]; len(ctl) > 0 {
		byID := map[string][]Event{}
		for _, e := range ctl {
			byID[e.What] = append(byID[e.What], e)
		}
		rep.Controls = map[string]Window{}
		for id, es := range byID {
			w := Window{Events: len(es)}
			for _, f := range shown {
				if after(es, f.AtMS) {
					w.add(f, vsync)
				}
			}
			rep.Controls[id] = w
		}
	}
	for _, f := range shown {
		if !after(main, f.AtMS) {
			rep.Quiet.add(f, vsync)
		}
	}
	worst := slices.Clone(shown)
	sort.SliceStable(worst, func(i, j int) bool { return worst[i].MS > worst[j].MS })
	for _, f := range worst[:min(worstMax, len(worst))] {
		w := Worst{AtMS: f.AtMS, MS: f.MS, Vsyncs: f.MS / vsync}
		w.Before = newestBefore(tl.Events, f.AtMS)
		w.BeforeMain = newestBefore(main, f.AtMS)
		rep.Worst = append(rep.Worst, w)
	}
	return rep
}

// after reports whether a frame ending at at ended within AfterMS after one
// of es, which are in time order.
func after(es []Event, at float64) bool {
	i := sort.Search(len(es), func(i int) bool { return es[i].AtMS >= at })
	return i > 0 && at-es[i-1].AtMS <= AfterMS
}

// newestBefore is the newest of es before a frame ending at at, or nil.
func newestBefore(es []Event, at float64) *EventBack {
	i := sort.Search(len(es), func(i int) bool { return es[i].AtMS >= at })
	if i == 0 {
		return nil
	}
	return &EventBack{Event: es[i-1], MSBefore: at - es[i-1].AtMS}
}
