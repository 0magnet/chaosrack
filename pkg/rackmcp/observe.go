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
	"sort"
	"strconv"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/listen"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/observepic"
	"github.com/0magnet/chaosrack/pkg/picturemeasure"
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
	spectrogramRows     = 160
)

// observeTools adds the tools that watch and hear the rack.
func observeTools(s *mcp.Server, p player) {
	mcp.AddTool(s, &mcp.Tool{Name: "perform_observe", Description: "Play and watch: plays notes (the notes_play format) or a MIDI file (base64), turns controls at given times, " +
		"and over that window answers one report: a filmstrip PNG of the frames (8 to 16, 12 unless given), each labeled with its time in ms and beats; " +
		"a spectrogram PNG of what the rack played, its time along the bottom in ms, the frames marked as numbered green lines, the notes sent as blue ticks under it and the onsets heard as white ticks over it; " +
		"and JSON with each frame's sound, camera and picture measures and what was heard (onsets, notes, chord, tempo, level every 50 ms, clipping, silence, and the notes sent against those heard). " +
		"Times are seconds from the window's start. duration_ms is the window, up to 16000; unless given it ends half a second after the last note."}, p.performObserve)
	mcp.AddTool(s, &mcp.Tool{Name: "listen", Description: "Hear the rack for duration_ms (up to 16000, 2000 unless given), playing notes or a MIDI file as perform_observe does if given, " +
		"and answer a spectrogram PNG and JSON of what was heard: onsets with times and strengths, notes and a chord name, tempo, the RMS and peak every 50 ms, clipping and silence spans, " +
		"and, for notes sent, which were missing, which onsets were extra, and how late each was in ms."}, p.listen)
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
}

// ListenArgs is listen's input.
type ListenArgs struct {
	Tempo      float64    `json:"tempo,omitempty" jsonschema:"beats per minute for the notes, 120 unless given"`
	Notes      []NoteSent `json:"notes,omitempty" jsonschema:"notes to play, as notes_play takes them"`
	MIDI       string     `json:"midi,omitempty" jsonschema:"a Standard MIDI File to play instead, base64"`
	DurationMS float64    `json:"duration_ms,omitempty" jsonschema:"how long to listen in milliseconds, up to 16000, 2000 unless given"`
}

// passage is what an observation plays and how it is watched, in seconds
// from its start.
type passage struct {
	tempo    float64
	notes    []notesched.Note
	controls []timedControl
	seconds  float64
	frames   int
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
type Report struct {
	// Clock is the clock every time was read from: "audio" in a page,
	// "samples" in a native rack, "render" off the clock.
	Clock string `json:"clock"`
	// Anchor is that clock's time at the window's start, in seconds.
	Anchor   float64          `json:"anchor"`
	Seconds  float64          `json:"seconds"`
	Tempo    float64          `json:"tempo"`
	Frames   []FrameReport    `json:"frames,omitempty"`
	Controls []ControlApplied `json:"controls,omitempty"`
	Heard    listen.Report    `json:"heard"`
}

// FrameReport is one frame's time and measures.
type FrameReport struct {
	N       int                     `json:"n"`
	At      float64                 `json:"at"`
	Beats   float64                 `json:"beats"`
	Sound   map[string]float64      `json:"sound,omitempty"`
	Picture picturemeasure.Measures `json:"picture"`
}

// ControlApplied is a control turned in the window, and when.
type ControlApplied struct {
	ID    string  `json:"id"`
	Value string  `json:"value"`
	At    float64 `json:"at"`
	Err   string  `json:"err,omitempty"`
}

// observation runs an observation of ps on o, turning controls with set.
func observation(ctx context.Context, o Observer, set func(id, value string) error, ps passage) (shots []shot, applied []ControlApplied, c listen.Capture, anchor float64, err error) {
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
			case <-time.After(observePoll):
			}
		}
		switch {
		case ev.frame:
			img, at, m, err := o.ObserveFrame(ps.w, ps.h)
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
	return shots, applied, c, anchor, err
}

// observePreroll is how much of the sound before the window's start is
// heard with it, so a note at its very start has silence before it to be
// heard against.
const observePreroll = 0.05

// window is c from a moment before the start to seconds, on the window's
// own time.
func window(c listen.Capture, anchor, seconds float64) listen.Capture {
	c.Start -= anchor
	if c.Rate <= 0 {
		return c
	}
	if skip := int(math.Round((-observePreroll - c.Start) * float64(c.Rate))); skip > 0 {
		skip = min(skip, len(c.L))
		c.L, c.R = c.L[skip:], c.R[min(skip, len(c.R)):]
		c.Start += float64(skip) / float64(c.Rate)
	}
	if keep := int(math.Round((seconds - c.Start) * float64(c.Rate))); keep >= 0 && keep < len(c.L) {
		c.L, c.R = c.L[:keep], c.R[:min(keep, len(c.R))]
	}
	return c
}

// reportOf assembles the report and its two pictures. A passage with no
// frames has no filmstrip.
func reportOf(clock string, anchor float64, ps passage, shots []shot, applied []ControlApplied, c listen.Capture) (Report, []byte, []byte, error) {
	rep := Report{Clock: clock, Anchor: anchor, Seconds: ps.seconds, Tempo: ps.tempo, Controls: applied}
	rep.Heard = listen.Hear(c, ps.sent())
	beat := 60 / ps.tempo
	var frames []observepic.Frame
	var prev []byte
	marks := observepic.Marks{Heard: make([]float64, len(rep.Heard.Onsets))}
	for i, o := range rep.Heard.Onsets {
		marks.Heard[i] = o.At
	}
	for _, n := range ps.notes {
		marks.Sent = append(marks.Sent, n.Start)
	}
	for i, s := range shots {
		var pm picturemeasure.Measures
		if s.img != nil {
			if prev != nil && len(prev) != len(s.img.Px) {
				prev = nil
			}
			pm = picturemeasure.Of(s.img.Px, s.img.W, s.img.H, prev)
			prev = s.img.Px
			frames = append(frames, observepic.Frame{Px: s.img.Px, W: s.img.W, H: s.img.H, Label: frameLabel(i, s.at, beat)})
		}
		rep.Frames = append(rep.Frames, FrameReport{N: i + 1, At: s.at, Beats: s.at / beat, Sound: s.measures, Picture: pm})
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

func (p player) listen(ctx context.Context, _ *mcp.CallToolRequest, a ListenArgs) (*mcp.CallToolResult, any, error) {
	o, err := p.observer()
	if err != nil {
		return nil, nil, err
	}
	if a.DurationMS == 0 && len(a.Notes) == 0 && a.MIDI == "" {
		a.DurationMS = 2000
	}
	ps, err := passageOf(a.Tempo, a.Notes, a.MIDI, nil, a.DurationMS, observeSecondsMax)
	if err != nil {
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
