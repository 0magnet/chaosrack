package rackmcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/listen"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/observepic"
	"github.com/0magnet/chaosrack/pkg/picturemeasure"
	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/smf"
)

// Observer is a rack an agent can watch and hear over a stretch of time,
// every time on one clock: the audio clock in a page, the samples made in
// a native rack. *rackhost.Rack and PageRack are.
type Observer interface {
	// ObserveStart starts keeping what the speakers play and plays notes,
	// their times from the clock time it answers.
	ObserveStart(notes []notesched.Note) (float64, error)
	ObserveClock() (float64, error)
	// ObserveFrame is the scene drawn now, w by h, the clock time it was
	// drawn at, and the measures then.
	ObserveFrame(w, h int) (*rackpic.Image, float64, map[string]float64, error)
	// ObserveStop stops keeping the sound and answers it.
	ObserveStop() (listen.Capture, error)
}

// TapObserver is an Observer that can hear a point inside the rack instead
// of the speakers. *rackhost.Rack and PageRack are.
type TapObserver interface {
	// ObserveTap has the next observation hear tap, one of listen.Taps,
	// until its ObserveStop.
	ObserveTap(tap string) error
}

// What an observation may ask for.
const (
	observeSecondsMax   = 16
	observeFramesMin    = 8
	observeFramesMax    = 16
	observeFramesDef    = 12
	observeFrameWDef    = 320
	observeFrameHDef    = 180
	observeFrameWMax    = 640
	observeFrameHMax    = 360
	observeTail         = 0.5 // seconds heard after the last note, unless a duration is given
	observeClockStalled = 2 * time.Second
	observePoll         = 2 * time.Millisecond
	observePollMost     = 200 * time.Millisecond
	spectrogramRows     = 160
)

// observeTools adds the tools that watch and hear the rack.
func observeTools(s *mcp.Server, p player) {
	mcp.AddTool(s, &mcp.Tool{Name: "perform_observe", Description: "Play and watch: plays notes (the notes_play format) or a MIDI file (base64), turns controls at given times, " +
		"and over that window answers one report: a filmstrip PNG of the frames (8 to 16, 12 unless given), each labeled with its time in ms and beats (fit: true crops them to the lit part of the picture); " +
		"a spectrogram PNG of what the rack played, its time along the bottom in ms, the frames marked as numbered green lines, the notes sent as blue ticks under it and the onsets heard as white ticks over it; " +
		"and JSON. Its critic says in plain words and numbers what a listener would notice: dropouts, clicks, lumps and late notes, clipping, timing and swing against the notes sent, " +
		"the chord of each bar, the keys against the drums in dB, low end, harshness and roughness, loudness and dynamic range; and the notes sent, the voices the rack started for them, and the notes heard, counted. " +
		"Each frame has its sound level, bass, treble and centroid and the picture's lit share and change; each source (keys, drums) its level, loudness and onsets, heard on its own. " +
		"detail: full adds every measure, onset, note and voice. " +
		"Times are seconds from the window's start. duration_ms is the window, up to 16000; unless given it ends half a second after the last note. " +
		"source is the point heard, the speakers unless given: " + listen.TapsSaid() + "."}, p.performObserve)
	mcp.AddTool(s, &mcp.Tool{Name: "listen", Description: "Hear the rack for duration_ms (up to 16000, 2000 unless given), playing notes or a MIDI file as perform_observe does if given, " +
		"and answer a spectrogram PNG and the JSON perform_observe answers, without frames: the critic, the sources heard on their own, and the notes sent, played and heard. " +
		"source is the point heard, as perform_observe takes it: any signal inside the rack, whether or not it reaches the speakers."}, p.listen)
	mcp.AddTool(s, &mcp.Tool{Name: "audio_capture", Description: "Hear the rack as listen does and answer the sound itself, as a WAV file (16-bit PCM, mono unless stereo, at the rack's rate) in an embedded resource, " +
		"for an agent's own analysis: the speakers, or any point inside the rack named by source as perform_observe takes it. A rack given --recordings keeps the file there too and says where."}, p.audioCapture)
	mcp.AddTool(s, &mcp.Tool{Name: "picture_measures", Description: "Measure the scene now: the lit fraction, the change over the last 100 ms, color diversity (hue entropy), the clipped-white fraction, " +
		"the centroid and spread of the light, and an edge or detail measure, each 0 to 1."}, p.pictureMeasures)
}

// ControlAt is a control turned at a time in the window.
type ControlAt struct {
	ID      string   `json:"id" jsonschema:"the control's id, from controls_list"`
	Value   any      `json:"value" jsonschema:"as control_set takes it"`
	AtMS    *float64 `json:"at_ms,omitempty" jsonschema:"when, in milliseconds from the window's start"`
	AtBeats *float64 `json:"at_beats,omitempty" jsonschema:"when, in beats at tempo from the window's start"`
}

// ObserveArgs is perform_observe's input.
type ObserveArgs struct {
	Tempo      float64     `json:"tempo,omitempty" jsonschema:"beats per minute for the notes, the controls' beats and the labels, 120 unless given"`
	Notes      []NoteSent  `json:"notes,omitempty" jsonschema:"notes to play, as notes_play takes them"`
	MIDI       string      `json:"midi,omitempty" jsonschema:"a Standard MIDI File to play instead, base64"`
	Controls   []ControlAt `json:"controls,omitempty" jsonschema:"controls to turn during the window"`
	DurationMS float64     `json:"duration_ms,omitempty" jsonschema:"the window in milliseconds, up to 16000"`
	Frames     int         `json:"frames,omitempty" jsonschema:"how many frames, 8 to 16, 12 unless given"`
	Width      int         `json:"width,omitempty" jsonschema:"each frame's width, 320 unless given, at most 640"`
	Height     int         `json:"height,omitempty" jsonschema:"each frame's height, 180 unless given, at most 360"`
	Detail     string      `json:"detail,omitempty" jsonschema:"summary (the default): the critic, a few numbers a frame, the sources and notes counted; full: every measure, onset, note and voice"`
	Fit        bool        `json:"fit,omitempty" jsonschema:"crop every frame to the lit part of the picture, so the model's detail shows"`
	Source     string      `json:"source,omitempty" jsonschema:"the point heard: speakers (the default), rack, mod, capture, gen1 to gen4, model-x, model-y, model-z, keys, drums, matrix, sounds or scene"`
}

// ListenArgs is listen's input.
type ListenArgs struct {
	Tempo      float64    `json:"tempo,omitempty" jsonschema:"beats per minute for the notes, 120 unless given"`
	Notes      []NoteSent `json:"notes,omitempty" jsonschema:"notes to play, as notes_play takes them"`
	MIDI       string     `json:"midi,omitempty" jsonschema:"a Standard MIDI File to play instead, base64"`
	DurationMS float64    `json:"duration_ms,omitempty" jsonschema:"how long to listen in milliseconds, up to 16000, 2000 unless given"`
	Detail     string     `json:"detail,omitempty" jsonschema:"summary (the default) or full, as perform_observe takes it"`
	Source     string     `json:"source,omitempty" jsonschema:"the point heard, as perform_observe takes it: speakers (the default), rack, mod, capture, gen1 to gen4, model-x, model-y, model-z, keys, drums, matrix, sounds or scene"`
}

// passage is what an observation plays and how it is watched, in seconds
// from its start.
type passage struct {
	tempo    float64
	notes    []notesched.Note
	controls []timedControl
	seconds  float64
	frames   int
	detail   string // summary or full
	fit      bool   // frames cropped to what is lit
	tap      string // the point heard (listen.Taps)
	w, h     int
}

type timedControl struct {
	at        float64
	id, value string
}

// passageOf reads what an observation plays: notes or a MIDI file, controls
// at times, and the window, which unless given ends observeTail after the
// last note.
func passageOf(tempo float64, notes []NoteSent, midi string, controls []ControlAt, durMS float64, secondsMax float64) (passage, error) {
	if tempo == 0 {
		tempo = tempoDefault
	}
	if tempo < 1 || tempo > 1000 {
		return passage{}, fmt.Errorf("tempo %g is not 1 to 1000 beats per minute", tempo)
	}
	ps := passage{tempo: tempo}
	end := 0.0
	switch {
	case len(notes) > 0 && midi != "":
		return passage{}, errors.New("give notes or midi, not both")
	case len(notes) > 0:
		ns, e, err := notesOf(NotesPlayArgs{Tempo: tempo, Notes: notes})
		if err != nil {
			return passage{}, err
		}
		ps.notes, end = ns, e
	case midi != "":
		ns, e, err := midiNotes(midi)
		if err != nil {
			return passage{}, err
		}
		ps.notes, end = ns, e
	}
	beat := 60 / tempo
	for i, c := range controls {
		var at float64
		switch {
		case c.AtMS != nil && c.AtBeats != nil:
			return passage{}, fmt.Errorf("control %d: give at_ms or at_beats, not both", i)
		case c.AtMS != nil:
			at = *c.AtMS / 1000
		case c.AtBeats != nil:
			at = *c.AtBeats * beat
		}
		v, err := valueText(c.Value)
		if err != nil {
			return passage{}, fmt.Errorf("control %d: %w", i, err)
		}
		if at < 0 {
			return passage{}, fmt.Errorf("control %d: its time is before the window", i)
		}
		ps.controls = append(ps.controls, timedControl{at: at, id: c.ID, value: v})
		end = max(end, at)
	}
	sort.SliceStable(ps.controls, func(i, j int) bool { return ps.controls[i].at < ps.controls[j].at })
	ps.seconds = durMS / 1000
	if durMS == 0 {
		ps.seconds = end + observeTail
		if end == 0 {
			ps.seconds = 2
		}
	}
	if ps.seconds <= 0 || ps.seconds > secondsMax {
		return passage{}, fmt.Errorf("the window is %.0f ms; it must be more than 0 and at most %.0f", ps.seconds*1000, secondsMax*1000)
	}
	return ps, nil
}

// midiNotes is a MIDI file's notes and its length.
func midiNotes(b64 string) ([]notesched.Note, float64, error) {
	if base64.StdEncoding.DecodedLen(len(b64)) > midiBytesMax {
		return nil, 0, fmt.Errorf("the file is over %d bytes", midiBytesMax)
	}
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, 0, fmt.Errorf("midi is not base64: %w", err)
	}
	f, err := smf.Parse(data)
	if err != nil {
		return nil, 0, err
	}
	song := f.Song()
	if len(song.Notes) > notesMax {
		return nil, 0, fmt.Errorf("%d notes; at most %d at once", len(song.Notes), notesMax)
	}
	out := make([]notesched.Note, len(song.Notes))
	for i, n := range song.Notes {
		out[i] = notesched.Note{Start: n.Start, Dur: n.Dur, Channel: n.Channel, Key: n.Key, Velocity: n.Velocity}
	}
	return out, song.Length, nil
}

// framesSized reads the frame count and size, as perform_observe takes
// them.
func (ps *passage) framesSized(frames, w, h int) error {
	ps.frames, ps.w, ps.h = frames, w, h
	if ps.frames == 0 {
		ps.frames = observeFramesDef
	}
	if ps.frames < observeFramesMin || ps.frames > observeFramesMax {
		return fmt.Errorf("%d frames; 8 to 16", ps.frames)
	}
	if ps.w <= 0 {
		ps.w = observeFrameWDef
	}
	if ps.h <= 0 {
		ps.h = observeFrameHDef
	}
	ps.w, ps.h = min(ps.w, observeFrameWMax), min(ps.h, observeFrameHMax)
	return nil
}

// sent is the notes as listen compares them, in seconds from the start.
func (ps passage) sent() []listen.Sent {
	out := make([]listen.Sent, len(ps.notes))
	for i, n := range ps.notes {
		out[i] = listen.Sent{At: n.Start, Key: n.Key, Drum: n.Channel == notesched.DrumChannel}
	}
	return out
}

// shot is one frame observed.
type shot struct {
	img      *rackpic.Image
	at       float64 // seconds from the start
	measures map[string]float64
}

// Report is what perform_observe, listen and render_passage answer as JSON.
// Its detail is "summary" unless "full" was asked for: a summary keeps the
// critic, a few numbers a frame, and the sources, voices and notes heard
// counted; full adds every measure, onset, note and voice.
type Report struct {
	// Clock is the clock every time was read from: "audio" in a page,
	// "samples" in a native rack, "render" off the clock.
	Clock string `json:"clock"`
	// Anchor is that clock's time at the window's start, in seconds.
	Anchor  float64 `json:"anchor"`
	Seconds float64 `json:"seconds"`
	Tempo   float64 `json:"tempo"`
	Detail  string  `json:"detail"`
	// Source is the point heard, when it is not the speakers (listen.Taps).
	Source string `json:"source,omitempty"`
	// Critic is what a listener would notice, in plain words and numbers.
	Critic listen.Critique `json:"critic"`
	// Stale says the page was not drawing while a frame was taken, so the
	// frames show an old picture (rackpic.Image.Stale).
	Stale    string           `json:"stale,omitempty"`
	Frames   []FrameReport    `json:"frames,omitempty"`
	Controls []ControlApplied `json:"controls,omitempty"`
	Sources  []SourceBrief    `json:"sources,omitempty"`
	// Heard is what the ear heard of the whole mix; HeardFull only with
	// full detail.
	Heard     HeardBrief     `json:"heard"`
	HeardFull *listen.Report `json:"heard_full,omitempty"`
	// SourcesFull and Played (the voice log) only with full detail.
	SourcesFull []listen.Source `json:"sources_full,omitempty"`
	Played      []listen.Played `json:"played,omitempty"`
	// onsets are the heard onsets, for the spectrogram's marks.
	onsets []float64
}

// FrameReport is one frame's time and a few numbers: the sound then (from
// what the rack played, the 43 ms before the frame) and the picture's lit
// share and change. Full detail adds every measure.
type FrameReport struct {
	N          int     `json:"n"`
	At         float64 `json:"at"`
	Beats      float64 `json:"beats"`
	LevelDB    float64 `json:"level_db"`
	BassDB     float64 `json:"bass_db"`
	TrebleDB   float64 `json:"treble_db"`
	CentroidHz float64 `json:"centroid_hz"`
	Lit        float64 `json:"lit"`
	Change     float64 `json:"change"`
	// FrameMS and FrameMSMax are the mean and longest of the page's or the
	// native rack's recent frame times, and Dropped the vsyncs they missed
	// (the measures' frame/ms_mean, frame/ms_max and frame/dropped).
	FrameMS    float64                  `json:"frame_ms,omitempty"`
	FrameMSMax float64                  `json:"frame_ms_max,omitempty"`
	Dropped    int                      `json:"dropped,omitempty"`
	Sound      map[string]float64       `json:"sound,omitempty"`
	Picture    *picturemeasure.Measures `json:"picture,omitempty"`
}

// SourceBrief is a source heard on its own, in brief.
type SourceBrief struct {
	Name   string  `json:"name"`
	RMSDB  float64 `json:"rms_db"`
	PeakDB float64 `json:"peak_db"`
	LUFS   float64 `json:"lufs"`
	Onsets int     `json:"onsets"`
	Chord  string  `json:"chord,omitempty"`
}

// HeardBrief is what was heard of the whole mix, in brief: how many onsets,
// the chord and tempo, and the notes sent that were not heard.
type HeardBrief struct {
	Onsets   int           `json:"onsets"`
	Chord    string        `json:"chord,omitempty"`
	TempoBPM float64       `json:"tempo_bpm"`
	Missing  []listen.Sent `json:"missing,omitempty"`
	// Extra is the times of onsets no note was sent for.
	Extra []float64 `json:"extra,omitempty"`
}

// ControlApplied is a control turned in the window, and when.
type ControlApplied struct {
	ID    string  `json:"id"`
	Value string  `json:"value"`
	At    float64 `json:"at"`
	Err   string  `json:"err,omitempty"`
}

// The details a report may be given in.
const (
	detailSummary = "summary"
	detailFull    = "full"
)

// detailOf is the detail asked for, summary unless full.
func detailOf(d string) (string, error) {
	switch d {
	case "", detailSummary:
		return detailSummary, nil
	case detailFull:
		return detailFull, nil
	}
	return "", fmt.Errorf("detail %q is not summary or full", d)
}

// SnapObserver is an Observer that can snap a frame without reading it back
// during the window, so the reading does not hold up the rack: a page's
// GPU snapshot, read back once the window is over.
type SnapObserver interface {
	// ObserveSnap snaps the scene now, w by h, and says the clock time and
	// the measures then.
	ObserveSnap(w, h int) (float64, map[string]float64, error)
	// ObserveSnapsRead reads back every snap since ObserveStart, in order.
	ObserveSnapsRead() ([]*rackpic.Image, error)
}

// sec is s seconds.
func sec(s float64) time.Duration { return time.Duration(s * float64(time.Second)) }

// observation runs an observation of ps on o, turning controls with set.
func observation(ctx context.Context, o Observer, set func(id, value string) error, ps passage) (shots []shot, applied []ControlApplied, c listen.Capture, anchor float64, err error) {
	if err := observeTapSet(o, ps.tap); err != nil {
		return nil, nil, c, 0, err
	}
	anchor, err = o.ObserveStart(ps.notes)
	if err != nil {
		return nil, nil, c, 0, err
	}
	stopped := false
	defer func() {
		if !stopped {
			_, _ = o.ObserveStop() //nolint:errcheck // the observation's own error is the one said
		}
	}()
	type event struct {
		at    float64
		frame bool
		ctl   timedControl
	}
	var events []event
	for k := range ps.frames {
		events = append(events, event{at: float64(k) * ps.seconds / float64(ps.frames), frame: true})
	}
	for _, tc := range ps.controls {
		events = append(events, event{at: tc.at, ctl: tc})
	}
	events = append(events, event{at: ps.seconds})
	sort.SliceStable(events, func(i, j int) bool { return events[i].at < events[j].at })
	fw, fh := ps.w, ps.h
	if ps.fit {
		// Read larger, so the crop keeps detail.
		fw, fh = min(2*ps.w, observeFrameWMax), min(2*ps.h, observeFrameHMax)
	}
	snapper, snapping := o.(SnapObserver)
	snaps := 0
	last, lastMoved := anchor, time.Now()
	for _, ev := range events {
		for {
			now, err := o.ObserveClock()
			if err != nil {
				return nil, nil, c, anchor, err
			}
			if now >= anchor+ev.at {
				break
			}
			if now != last {
				last, lastMoved = now, time.Now()
			} else if time.Since(lastMoved) > observeClockStalled {
				return nil, nil, c, anchor, errors.New("the rack's clock stopped: its sound is not running (a page tab needs a click before it may play)")
			}
			select {
			case <-ctx.Done():
				return nil, nil, c, anchor, ctx.Err()
			case <-time.After(min(max(sec(anchor+ev.at-now)/2, observePoll), observePollMost)):
			}
		}
		switch {
		case ev.frame && snapping:
			at, m, err := snapper.ObserveSnap(fw, fh)
			if errors.Is(err, racklink.ErrPageOld) {
				snapping = false
				img, at, m, err := o.ObserveFrame(fw, fh)
				if err != nil {
					return nil, nil, c, anchor, err
				}
				shots = append(shots, shot{img: img, at: at - anchor, measures: m})
				continue
			}
			if err != nil {
				return nil, nil, c, anchor, err
			}
			snaps++
			shots = append(shots, shot{at: at - anchor, measures: m})
		case ev.frame:
			img, at, m, err := o.ObserveFrame(fw, fh)
			if err != nil {
				return nil, nil, c, anchor, err
			}
			shots = append(shots, shot{img: img, at: at - anchor, measures: m})
		case ev.ctl.id != "":
			now, _ := o.ObserveClock() //nolint:errcheck // read a moment ago
			a := ControlApplied{ID: ev.ctl.id, Value: ev.ctl.value, At: now - anchor}
			if err := set(ev.ctl.id, ev.ctl.value); err != nil {
				a.Err = err.Error()
			}
			applied = append(applied, a)
		}
	}
	stopped = true
	c, err = o.ObserveStop()
	if err != nil {
		return shots, applied, c, anchor, err
	}
	if snaps > 0 {
		imgs, err := snapper.ObserveSnapsRead()
		if err != nil {
			return shots, applied, c, anchor, err
		}
		k := 0
		for i := range shots {
			if shots[i].img == nil && k < len(imgs) {
				shots[i].img = imgs[k]
				k++
			}
		}
	}
	if ps.fit {
		shotsFitted(shots, ps.w, ps.h)
	}
	return shots, applied, c, anchor, nil
}

// observeTapSet has o hear tap. A rack that hears only its speakers, or a
// page built before taps, may still be observed on the speakers.
func observeTapSet(o Observer, tap string) error {
	if tap == "" {
		tap = listen.TapSpeakers
	}
	t, ok := o.(TapObserver)
	if !ok {
		if tap != listen.TapSpeakers {
			return fmt.Errorf("source %q: this rack hears only its speakers", tap)
		}
		return nil
	}
	err := t.ObserveTap(tap)
	if err != nil && tap == listen.TapSpeakers && errors.Is(err, racklink.ErrPageOld) {
		return nil
	}
	return err
}

// observePreroll is how much of the sound before the window's start is
// heard with it, so a note at its very start has silence before it to be
// heard against.
const observePreroll = 0.05

// window is c from a moment before the start to seconds, on the window's
// own time, its sources and voices with it.
func window(c listen.Capture, anchor, seconds float64) listen.Capture {
	c.Start -= anchor
	if c.Played != nil {
		played := make([]listen.Played, len(c.Played))
		for i, p := range c.Played {
			p.Due -= anchor
			p.At -= anchor
			if p.StolenAt != nil {
				t := *p.StolenAt - anchor
				p.StolenAt = &t
			}
			played[i] = p
		}
		c.Played = played
	}
	if c.Rate <= 0 {
		return c
	}
	cut := func(from, to int) {
		c.L, c.R = c.L[from:to], c.R[min(from, len(c.R)):min(to, len(c.R))]
		srcs := map[string][]float32{}
		for k, s := range c.Sources {
			if len(s) >= to {
				srcs[k] = s[from:to]
			}
		}
		c.Sources = srcs
	}
	if skip := int(math.Round((-observePreroll - c.Start) * float64(c.Rate))); skip > 0 {
		skip = min(skip, len(c.L))
		cut(skip, len(c.L))
		c.Start += float64(skip) / float64(c.Rate)
	}
	if keep := int(math.Round((seconds - c.Start) * float64(c.Rate))); keep >= 0 && keep < len(c.L) {
		cut(0, keep)
	}
	return c
}

// sourcesHeard is each of c's sources heard on its own, in name order.
func sourcesHeard(c listen.Capture) []listen.Source {
	var out []listen.Source
	for _, name := range sortedKeys(c.Sources) {
		out = append(out, listen.HearSource(name, c.Sources[name], c.Rate, c.Start))
	}
	return out
}

// reportOf assembles the report and its two pictures. A passage with no
// frames has no filmstrip.
func reportOf(clock string, anchor float64, ps passage, shots []shot, applied []ControlApplied, c listen.Capture) (Report, []byte, []byte, error) {
	rep := Report{Clock: clock, Anchor: anchor, Seconds: ps.seconds, Tempo: ps.tempo, Controls: applied, Detail: ps.detail}
	if ps.tap != "" && ps.tap != listen.TapSpeakers {
		rep.Source = ps.tap
	}
	sent := ps.sent()
	heard := listen.Hear(c, sent)
	srcs := sourcesHeard(c)
	rep.Critic = listen.Critic(listen.CriticArgs{Capture: c, Heard: heard, Sources: srcs, Sent: sent, Played: c.Played, Tempo: ps.tempo})
	rep.Heard = HeardBrief{Onsets: len(heard.Onsets), Chord: heard.Chord, TempoBPM: heard.TempoBPM}
	if heard.Compared != nil {
		rep.Heard.Missing = heard.Compared.Missing
		for _, e := range heard.Compared.Extra {
			rep.Heard.Extra = append(rep.Heard.Extra, e.At)
		}
	}
	for _, s := range srcs {
		rep.Sources = append(rep.Sources, SourceBrief{Name: s.Name, RMSDB: s.RMSDB, PeakDB: s.PeakDB, LUFS: s.LUFS, Onsets: len(s.Onsets), Chord: s.Chord})
	}
	if ps.detail == detailFull {
		rep.HeardFull, rep.SourcesFull, rep.Played = &heard, srcs, c.Played
	}
	beat := 60 / ps.tempo
	var frames []observepic.Frame
	var prev []byte
	marks := observepic.Marks{}
	for _, o := range heard.Onsets {
		rep.onsets = append(rep.onsets, o.At)
	}
	marks.Heard = rep.onsets
	for _, n := range ps.notes {
		marks.Sent = append(marks.Sent, n.Start)
	}
	for i, s := range shots {
		var pm picturemeasure.Measures
		if s.img != nil {
			if prev != nil && len(prev) != len(s.img.Px) {
				prev = nil
			}
			if note := s.img.Stale(); note != "" && rep.Stale == "" {
				rep.Stale = "Frame " + strconv.Itoa(i+1) + ": " + note
			}
			pm = picturemeasure.Of(s.img.Px, s.img.W, s.img.H, prev)
			prev = s.img.Px
			frames = append(frames, observepic.Frame{Px: s.img.Px, W: s.img.W, H: s.img.H, Label: frameLabel(i, s.at, beat)})
		}
		m := listen.MomentAt(c, s.at)
		fr := FrameReport{N: i + 1, At: s.at, Beats: s.at / beat, LevelDB: m.LevelDB, BassDB: m.BassDB, TrebleDB: m.TrebleDB, CentroidHz: m.CentroidHz, Lit: pm.Lit, Change: pm.Change}
		fr.FrameMS, fr.FrameMSMax, fr.Dropped = s.measures["frame/ms_mean"], s.measures["frame/ms_max"], int(s.measures["frame/dropped"])
		if ps.detail == detailFull {
			fr.Sound, fr.Picture = s.measures, &pm
		}
		rep.Frames = append(rep.Frames, fr)
		marks.Frames = append(marks.Frames, s.at)
	}
	var strip []byte
	if len(frames) > 0 {
		var err error
		if strip, err = pngEncode(observepic.Filmstrip([][]observepic.Frame{frames}, nil, observepic.Columns(len(frames)), observepic.WidthMax)); err != nil {
			return rep, nil, nil, err
		}
	}
	sp := listen.SpectrogramOf(c, 0, ps.seconds, observepic.WidthMax-52, spectrogramRows)
	spec, err := pngEncode(observepic.Spectrogram(sp, marks, observepic.WidthMax))
	return rep, strip, spec, err
}

// frameLabel is frame i's label: its number, as the spectrogram marks it,
// and its time in milliseconds and beats.
func frameLabel(i int, at, beat float64) string {
	return "#" + strconv.Itoa(i+1) + " " + strconv.Itoa(int(math.Round(at*1000))) + " ms  " + strconv.FormatFloat(at/beat, 'f', 2, 64) + " b"
}

func pngEncode(m image.Image) ([]byte, error) {
	var b bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	err := enc.Encode(&b, m)
	return b.Bytes(), err
}

// reportResult is a report as a tool's answer: its pictures, then its JSON
// with numbers kept to four places.
func reportResult(rep any, pics ...[]byte) (*mcp.CallToolResult, error) {
	b, err := compactJSON(rep)
	if err != nil {
		return nil, err
	}
	res := &mcp.CallToolResult{}
	for _, p := range pics {
		if len(p) > 0 {
			res.Content = append(res.Content, &mcp.ImageContent{Data: p, MIMEType: "image/png"})
		}
	}
	res.Content = append(res.Content, &mcp.TextContent{Text: string(b)})
	return res, nil
}

// compactJSON is v as JSON with every number that is not whole kept to four
// decimal places.
func compactJSON(v any) ([]byte, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var x any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if err := d.Decode(&x); err != nil {
		return nil, err
	}
	return json.Marshal(rounded(x))
}

func rounded(x any) any {
	switch v := x.(type) {
	case map[string]any:
		for k, e := range v {
			v[k] = rounded(e)
		}
	case []any:
		for i, e := range v {
			v[i] = rounded(e)
		}
	case json.Number:
		if _, err := v.Int64(); err == nil {
			return v
		}
		f, err := v.Float64()
		if err != nil {
			return v
		}
		return json.Number(strconv.FormatFloat(math.Round(f*1e4)/1e4, 'f', -1, 64))
	}
	return x
}

func (p player) observer() (Observer, error) {
	o, ok := p.r.(Observer)
	if !ok {
		return nil, errors.New("this rack cannot be observed")
	}
	return o, nil
}

// clockName is what the rack's clock is called in a report.
func (p player) clockName() string {
	if _, ok := p.r.(PageRack); ok {
		return "audio"
	}
	return "samples"
}

func (p player) performObserve(ctx context.Context, _ *mcp.CallToolRequest, a ObserveArgs) (*mcp.CallToolResult, any, error) {
	o, err := p.observer()
	if err != nil {
		return nil, nil, err
	}
	ps, err := passageOf(a.Tempo, a.Notes, a.MIDI, a.Controls, a.DurationMS, observeSecondsMax)
	if err != nil {
		return nil, nil, err
	}
	if err := ps.framesSized(a.Frames, a.Width, a.Height); err != nil {
		return nil, nil, err
	}
	if ps.detail, err = detailOf(a.Detail); err != nil {
		return nil, nil, err
	}
	ps.fit = a.Fit
	if ps.tap, err = listen.TapNamed(a.Source); err != nil {
		return nil, nil, err
	}
	shots, applied, c, anchor, err := observation(ctx, o, p.r.Set, ps)
	if err != nil {
		return nil, nil, err
	}
	rep, strip, spec, err := reportOf(p.clockName(), anchor, ps, shots, applied, window(c, anchor, ps.seconds))
	if err != nil {
		return nil, nil, err
	}
	res, err := reportResult(rep, strip, spec)
	return res, nil, err
}

// listenPassage is the passage listen and audio_capture hear.
func listenPassage(tempo float64, notes []NoteSent, midi string, durMS float64, source string) (passage, error) {
	if durMS == 0 && len(notes) == 0 && midi == "" {
		durMS = 2000
	}
	ps, err := passageOf(tempo, notes, midi, nil, durMS, observeSecondsMax)
	if err != nil {
		return ps, err
	}
	ps.tap, err = listen.TapNamed(source)
	return ps, err
}

func (p player) listen(ctx context.Context, _ *mcp.CallToolRequest, a ListenArgs) (*mcp.CallToolResult, any, error) {
	o, err := p.observer()
	if err != nil {
		return nil, nil, err
	}
	ps, err := listenPassage(a.Tempo, a.Notes, a.MIDI, a.DurationMS, a.Source)
	if err != nil {
		return nil, nil, err
	}
	if ps.detail, err = detailOf(a.Detail); err != nil {
		return nil, nil, err
	}
	_, _, c, anchor, err := observation(ctx, o, p.r.Set, ps)
	if err != nil {
		return nil, nil, err
	}
	rep, _, spec, err := reportOf(p.clockName(), anchor, ps, nil, nil, window(c, anchor, ps.seconds))
	if err != nil {
		return nil, nil, err
	}
	res, err := reportResult(rep, spec)
	return res, nil, err
}

// CapturesDir is where audio_capture keeps its WAV files: the directory
// given as --recordings. Empty, a capture is only answered.
var CapturesDir string

// CaptureArgs is audio_capture's input.
type CaptureArgs struct {
	Tempo      float64    `json:"tempo,omitempty" jsonschema:"beats per minute for the notes, 120 unless given"`
	Notes      []NoteSent `json:"notes,omitempty" jsonschema:"notes to play, as notes_play takes them"`
	MIDI       string     `json:"midi,omitempty" jsonschema:"a Standard MIDI File to play instead, base64"`
	DurationMS float64    `json:"duration_ms,omitempty" jsonschema:"how long to listen in milliseconds, up to 16000, 2000 unless given"`
	Stereo     bool       `json:"stereo,omitempty" jsonschema:"two channels; one, the two averaged, unless given"`
	Source     string     `json:"source,omitempty" jsonschema:"the point heard, as perform_observe takes it: speakers (the default, also called master), rack, mod, capture, gen1 to gen4, model-x, model-y, model-z, keys, drums, matrix, sounds or scene"`
}

// Captured is audio_capture's JSON.
type Captured struct {
	URI      string  `json:"uri"`
	File     string  `json:"file,omitempty"`
	Source   string  `json:"source"`
	Rate     int     `json:"rate"`
	Channels int     `json:"channels"`
	Seconds  float64 `json:"seconds"`
	Bytes    int     `json:"bytes"`
	// Start is the clock time of the first sample, in seconds from the
	// window's start (a moment before it).
	Start float64 `json:"start"`
}

// captureSeq numbers the captures a server answers.
var captureSeq atomic.Int64

func (p player) audioCapture(ctx context.Context, _ *mcp.CallToolRequest, a CaptureArgs) (*mcp.CallToolResult, any, error) {
	o, err := p.observer()
	if err != nil {
		return nil, nil, err
	}
	ps, err := listenPassage(a.Tempo, a.Notes, a.MIDI, a.DurationMS, a.Source)
	if err != nil {
		return nil, nil, err
	}
	src := ps.tap
	_, _, c, anchor, err := observation(ctx, o, p.r.Set, ps)
	if err != nil {
		return nil, nil, err
	}
	c = window(c, anchor, ps.seconds)
	wav := listen.WAV(c, !a.Stereo)
	out := Captured{Source: src, Rate: c.Rate, Channels: 2, Seconds: c.Seconds(), Bytes: len(wav), Start: c.Start}
	if !a.Stereo {
		out.Channels = 1
	}
	name := fmt.Sprintf("capture-%s-%d-%s.wav", time.Now().Format("20060102-150405"), captureSeq.Add(1), src)
	out.URI = "chaosrack://captures/" + name
	if CapturesDir != "" {
		f := filepath.Join(CapturesDir, name)
		if err := os.WriteFile(f, wav, 0o644); err != nil { //nolint:gosec // the user's recordings
			return nil, nil, err
		}
		out.File = f
	}
	b, err := compactJSON(out)
	if err != nil {
		return nil, nil, err
	}
	res := &mcp.CallToolResult{Content: []mcp.Content{
		&mcp.TextContent{Text: string(b)},
		&mcp.EmbeddedResource{Resource: &mcp.ResourceContents{URI: out.URI, MIMEType: "audio/wav", Blob: wav}},
	}}
	return res, nil, nil
}

// PictureArgs is picture_measures's input.
type PictureArgs struct {
	Width  int `json:"width,omitempty" jsonschema:"pixels across measured, 480 unless given, at most 960"`
	Height int `json:"height,omitempty" jsonschema:"pixels down, 270 unless given, at most 540"`
}

// pictureChangeOver is how long apart the two pictures picture_measures
// compares are.
const pictureChangeOver = 100 * time.Millisecond

func (p player) pictureMeasures(ctx context.Context, _ *mcp.CallToolRequest, a PictureArgs) (*mcp.CallToolResult, any, error) {
	w, h := a.Width, a.Height
	if w <= 0 {
		w = 480
	}
	if h <= 0 {
		h = 270
	}
	w, h = min(w, 960), min(h, 540)
	before, err := p.r.Scene(w, h, 1)
	if err != nil {
		return nil, nil, err
	}
	select {
	case <-ctx.Done():
		return nil, nil, ctx.Err()
	case <-time.After(pictureChangeOver):
	}
	now, err := p.r.Scene(w, h, 1)
	if err != nil {
		return nil, nil, err
	}
	if now == nil || before == nil {
		return nil, nil, errors.New("the scene drew nothing")
	}
	prev := before.Px
	if before.W != now.W || before.H != now.H {
		prev = nil
	}
	res, err := reportResult(picturemeasure.Of(now.Px, now.W, now.H, prev))
	return res, nil, err
}
