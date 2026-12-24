package rackmcp

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"sort"
	"strconv"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/listen"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/observepic"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// OfflineRack is a rack drawn a frame at a time off the clock, faster than
// real time: *rackhost.Offline is one.
type OfflineRack interface {
	Set(id, value string) error
	SelectModel(key string) error
	LinkLoad(link string, merge bool) (applied, skipped, reset []string, err error)
	Route(id, spec string) error
	SeedSet(seed uint64)
	NotesPlay(notes []notesched.Note) error
	Samples(i int) int
	SampleRate() int
	Frame(w, h int, l, r []float32) (img *rackpic.Image, spkL, spkR []float32, err error)
	Measures() map[string]float64
}

// OfflineNew makes a rack to render a passage on at fps frames a second.
// A native rack's server sets it (chaosrack mcp); with it unset, and on a
// page, render_passage and compare_passages say they are native only.
var OfflineNew func(fps int) (OfflineRack, error)

// What a render may ask for.
const (
	renderSecondsMax = 30
	renderFPSDef     = 30
	renderFPSMax     = 60
	compareFramesDef = 8
	compareMax       = 3
)

// errNativeOnly is render_passage's answer on a page.
var errNativeOnly = errors.New("render_passage and compare_passages render off the clock in a native rack only: " +
	"run the headless rack, chaosrack mcp, for them (docs/mcp.md)")

func renderTools(s *mcp.Server, p player) {
	mcp.AddTool(s, &mcp.Tool{Name: "render_passage", Description: "Render a passage off the clock, faster than real time, on a fresh rack of its own (native only): " +
		"a permalink (link), a model, controls set at its start (set), Mod matrix routes (routes, row id to source~bands~depth[~shape]), notes or a MIDI file, controls turned at times, a seed and a duration (duration_ms, up to 30000). " +
		"The same seed and input always render the same. Answers the report perform_observe does, on the render's own clock."}, p.renderPassage)
	mcp.AddTool(s, &mcp.Tool{Name: "compare_passages", Description: "Render 2 or 3 passages (variants, each as render_passage takes it, with an optional name) and answer one filmstrip with a row for each, " +
		"one picture of their spectrograms one above the other, and each one's report (native only)."}, p.comparePassages)
}

// PassageArgs is render_passage's input, and one variant of
// compare_passages.
type PassageArgs struct {
	Name       string            `json:"name,omitempty" jsonschema:"what compare_passages calls this variant"`
	Link       string            `json:"link,omitempty" jsonschema:"a chaosrack permalink to start from"`
	Model      string            `json:"model,omitempty" jsonschema:"the model, from models_list"`
	Set        map[string]any    `json:"set,omitempty" jsonschema:"controls set at the start, by id"`
	Routes     map[string]string `json:"routes,omitempty" jsonschema:"Mod matrix routes, row id to source~bands~depth[~shape], as a link's m. keys"`
	Tempo      float64           `json:"tempo,omitempty" jsonschema:"beats per minute, 120 unless given"`
	Notes      []NoteSent        `json:"notes,omitempty" jsonschema:"notes to play, as notes_play takes them"`
	MIDI       string            `json:"midi,omitempty" jsonschema:"a Standard MIDI File to play instead, base64"`
	Controls   []ControlAt       `json:"controls,omitempty" jsonschema:"controls turned at times"`
	Seed       uint64            `json:"seed,omitempty" jsonschema:"what the rack picks at random starts from this"`
	DurationMS float64           `json:"duration_ms,omitempty" jsonschema:"the passage in milliseconds, up to 30000"`
	Frames     int               `json:"frames,omitempty" jsonschema:"frames in the filmstrip, 8 to 16"`
	Width      int               `json:"width,omitempty" jsonschema:"each frame's width, 320 unless given, at most 640"`
	Height     int               `json:"height,omitempty" jsonschema:"each frame's height, 180 unless given, at most 360"`
	FPS        int               `json:"fps,omitempty" jsonschema:"frames a second the rack is drawn at, 30 unless given, at most 60"`
	Detail     string            `json:"detail,omitempty" jsonschema:"summary (the default) or full, as perform_observe takes it"`
}

// CompareArgs is compare_passages's input.
type CompareArgs struct {
	Variants []PassageArgs `json:"variants" jsonschema:"2 or 3 passages"`
}

// Rendered is a passage rendered: its report and its frames.
type Rendered struct {
	Report Report
	frames []observepic.Frame
	sound  listen.Capture
	ps     passage
}

// Render renders a passage on a fresh offline rack.
func Render(ctx context.Context, a PassageArgs, framesDef int) (Rendered, error) {
	if OfflineNew == nil {
		return Rendered{}, errNativeOnly
	}
	ps, err := passageOf(a.Tempo, a.Notes, a.MIDI, a.Controls, a.DurationMS, renderSecondsMax)
	if err != nil {
		return Rendered{}, err
	}
	if a.Frames == 0 {
		a.Frames = framesDef
	}
	if err := ps.framesSized(a.Frames, a.Width, a.Height); err != nil {
		return Rendered{}, err
	}
	if ps.detail, err = detailOf(a.Detail); err != nil {
		return Rendered{}, err
	}
	fps := a.FPS
	if fps == 0 {
		fps = renderFPSDef
	}
	if fps < 1 || fps > renderFPSMax {
		return Rendered{}, fmt.Errorf("%d frames a second; 1 to %d", fps, renderFPSMax)
	}
	o, err := OfflineNew(fps)
	if err != nil {
		return Rendered{}, err
	}
	if err := offlineSet(o, a); err != nil {
		return Rendered{}, err
	}
	total := max(int(ps.seconds*float64(fps)+0.5), 1)
	// The frames shown are the ones drawn nearest each of ps.frames even
	// steps through the passage.
	shown := map[int]bool{}
	for k := range ps.frames {
		shown[min(k*total/ps.frames, total-1)] = true
	}
	// A few frames are drawn before the passage, as a live observation
	// hears a moment before its start, so a note at its start is heard
	// against what came before it.
	pre := max(int(observePreroll*float64(fps)+0.999), 1)
	rate := o.SampleRate()
	snd := listen.Capture{Rate: rate}
	var shots []shot
	var applied []ControlApplied
	ctlNext := 0
	for i := -pre; i < total; i++ {
		if err := ctx.Err(); err != nil {
			return Rendered{}, err
		}
		if i == 0 {
			snd.Start = -float64(len(snd.L)) / float64(rate)
			if len(ps.notes) > 0 {
				if err := o.NotesPlay(ps.notes); err != nil {
					return Rendered{}, err
				}
			}
		}
		t := float64(i) / float64(fps)
		for ; i >= 0 && ctlNext < len(ps.controls) && ps.controls[ctlNext].at <= t; ctlNext++ {
			tc := ps.controls[ctlNext]
			ca := ControlApplied{ID: tc.id, Value: tc.value, At: t}
			if err := o.Set(tc.id, tc.value); err != nil {
				ca.Err = err.Error()
			}
			applied = append(applied, ca)
		}
		img, l, r, err := o.Frame(ps.w, ps.h, nil, nil)
		if err != nil {
			return Rendered{}, err
		}
		snd.L, snd.R = append(snd.L, l...), append(snd.R, r...)
		if i >= 0 && shown[i] && img != nil {
			// What frame i shows is the rack once its stretch of sound was
			// made: at the frame's end.
			kept := *img
			kept.Px = append([]byte(nil), img.Px...)
			shots = append(shots, shot{img: &kept, at: float64(i+1) / float64(fps), measures: o.Measures()})
		}
	}
	rep, _, _, err := reportOf("render", float64(pre)/float64(fps), ps, shots, applied, snd)
	if err != nil {
		return Rendered{}, err
	}
	var frames []observepic.Frame
	for i, s := range shots {
		frames = append(frames, observepic.Frame{Px: s.img.Px, W: s.img.W, H: s.img.H, Label: frameLabel(i, s.at, 60/ps.tempo)})
	}
	return Rendered{Report: rep, frames: frames, sound: snd, ps: ps}, nil
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// renderable says whether this rack may render, which a page may not.
func (p player) renderable() error {
	if _, ok := p.r.(PageRack); ok || OfflineNew == nil {
		return errNativeOnly
	}
	return nil
}

func (p player) renderPassage(ctx context.Context, _ *mcp.CallToolRequest, a PassageArgs) (*mcp.CallToolResult, any, error) {
	if err := p.renderable(); err != nil {
		return nil, nil, err
	}
	rd, err := Render(ctx, a, observeFramesDef)
	if err != nil {
		return nil, nil, err
	}
	strip, spec, err := rd.pictures()
	if err != nil {
		return nil, nil, err
	}
	res, err := reportResult(rd.Report, strip, spec)
	return res, nil, err
}

// pictures are a rendered passage's filmstrip and spectrogram.
func (rd Rendered) pictures() (strip, spec []byte, err error) {
	if strip, err = pngEncode(observepic.Filmstrip([][]observepic.Frame{rd.frames}, nil, observepic.Columns(len(rd.frames)), observepic.WidthMax)); err != nil {
		return nil, nil, err
	}
	spec, err = pngEncode(rd.spectrogram())
	return strip, spec, err
}

// spectrogram is a rendered passage's spectrogram, marked.
func (rd Rendered) spectrogram() *image.NRGBA {
	marks := observepic.Marks{Heard: append([]float64(nil), rd.Report.onsets...)}
	for _, n := range rd.ps.notes {
		marks.Sent = append(marks.Sent, n.Start)
	}
	for _, f := range rd.Report.Frames {
		marks.Frames = append(marks.Frames, f.At)
	}
	sp := listen.SpectrogramOf(rd.sound, 0, rd.ps.seconds, observepic.WidthMax-52, spectrogramRows)
	return observepic.Spectrogram(sp, marks, observepic.WidthMax)
}

// Compared is compare_passages's JSON: each variant's name and report.
type Compared struct {
	Variants []ComparedVariant `json:"variants"`
}

// ComparedVariant is one variant's name and report.
type ComparedVariant struct {
	Name   string `json:"name"`
	Report Report `json:"report"`
}

func (p player) comparePassages(ctx context.Context, _ *mcp.CallToolRequest, a CompareArgs) (*mcp.CallToolResult, any, error) {
	if err := p.renderable(); err != nil {
		return nil, nil, err
	}
	if len(a.Variants) < 2 || len(a.Variants) > compareMax {
		return nil, nil, fmt.Errorf("%d variants; 2 or 3", len(a.Variants))
	}
	var rows [][]observepic.Frame
	var names []string
	var specs []*image.NRGBA
	out := Compared{}
	for i, v := range a.Variants {
		name := v.Name
		if name == "" {
			name = string(rune('A' + i))
		}
		rd, err := Render(ctx, v, compareFramesDef)
		if err != nil {
			return nil, nil, fmt.Errorf("variant %s: %w", name, err)
		}
		rows = append(rows, rd.frames)
		names = append(names, name)
		specs = append(specs, rd.spectrogram())
		out.Variants = append(out.Variants, ComparedVariant{Name: name, Report: rd.Report})
	}
	cols := 0
	for _, r := range rows {
		cols = max(cols, min(len(r), 8))
	}
	strip, err := pngEncode(observepic.Filmstrip(rows, names, cols, observepic.WidthMax))
	if err != nil {
		return nil, nil, err
	}
	stack := image.NewNRGBA(image.Rect(0, 0, observepic.WidthMax, observepic.SpectrogramHeight*len(specs)))
	for i, s := range specs {
		r := image.Rect(0, i*observepic.SpectrogramHeight, observepic.WidthMax, (i+1)*observepic.SpectrogramHeight)
		draw.Draw(stack, r, s, image.Point{}, draw.Src)
		observepic.Label(stack, 50, r.Min.Y+28, names[i]+" ("+strconv.Itoa(i+1)+")")
	}
	spec, err := pngEncode(stack)
	if err != nil {
		return nil, nil, err
	}
	res, err := reportResult(out, strip, spec)
	return res, nil, err
}

// offlineSet sets a fresh rack as a passage starts: its seed, its link, its
// model, its controls and its routes.
func offlineSet(o OfflineRack, a PassageArgs) error {
	o.SeedSet(a.Seed)
	if a.Link != "" {
		if _, _, _, err := o.LinkLoad(a.Link, false); err != nil {
			return fmt.Errorf("link: %w", err)
		}
	}
	if a.Model != "" {
		if err := o.SelectModel(a.Model); err != nil {
			return err
		}
	}
	for _, id := range sortedKeys(a.Set) {
		v, err := valueText(a.Set[id])
		if err != nil {
			return fmt.Errorf("set %s: %w", id, err)
		}
		if err := o.Set(id, v); err != nil {
			return err
		}
	}
	for _, id := range sortedKeys(a.Routes) {
		if err := o.Route(id, a.Routes[id]); err != nil {
			return err
		}
	}
	return nil
}
