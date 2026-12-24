package rackmcp

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/jpeg" // a page's sheet too large for a PNG
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/0magnet/chaosrack/pkg/listen"
	"github.com/0magnet/chaosrack/pkg/observepic"
	"github.com/0magnet/chaosrack/pkg/racklink"
	"github.com/0magnet/chaosrack/pkg/rackmodel"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/slowmotion"
)

// SlowMotioner is a rack that keeps every frame it draws for a while. PageRack
// is: a native rack is recorded off the clock instead (OfflineNew).
type SlowMotioner interface {
	// SlowMotionStart keeps every frame drawn from now for seconds, w by h.
	SlowMotionStart(seconds float64, w, h int) error
	SlowMotionStop() (racklink.SlowMotion, error)
}

// What slow_motion may ask for.
const (
	slowSecondsMax   = 6
	slowSecondsDef   = 2
	slowFPSDef       = 60
	slowFramesDef    = 24
	slowFramesMin    = 8
	slowFramesMax    = 48
	slowColumns      = 6
	slowSaidMost     = 3 // of a kind, in words
	slowSettleDef    = 1.0
	slowSettleMax    = 10.0
	slowLead         = 0.5 // seconds kept beside the moment, for its start to be found
	slowLevelSeconds = 0.02
)

// SlowMotionArgs is slow_motion's input.
type SlowMotionArgs struct {
	Tempo      float64           `json:"tempo,omitempty" jsonschema:"beats per minute for the notes and the controls' beats, 120 unless given"`
	Notes      []NoteSent        `json:"notes,omitempty" jsonschema:"notes to play, as notes_play takes them"`
	MIDI       string            `json:"midi,omitempty" jsonschema:"a Standard MIDI File to play instead, base64"`
	Controls   []ControlAt       `json:"controls,omitempty" jsonschema:"controls to turn during the moment"`
	DurationMS float64           `json:"duration_ms,omitempty" jsonschema:"the moment in milliseconds, 2000 unless given, up to 6000"`
	Frames     int               `json:"frames,omitempty" jsonschema:"how many frames the sheet shows, 8 to 48, 24 unless given; every frame is measured"`
	Width      int               `json:"width,omitempty" jsonschema:"each frame's width, 320 unless given, at most 640"`
	Height     int               `json:"height,omitempty" jsonschema:"each frame's height, 180 unless given, at most 360"`
	Link       string            `json:"link,omitempty" jsonschema:"native only: a permalink to start from"`
	Model      string            `json:"model,omitempty" jsonschema:"native only: the model, the rack's own unless given"`
	Set        map[string]any    `json:"set,omitempty" jsonschema:"native only: controls set at the start, by id"`
	Routes     map[string]string `json:"routes,omitempty" jsonschema:"native only: Mod matrix routes, as render_passage takes them"`
	Seed       uint64            `json:"seed,omitempty" jsonschema:"native only: what the rack picks at random starts from this"`
	FPS        int               `json:"fps,omitempty" jsonschema:"native only: frames a second, 60 unless given, at most 60"`
	SettleMS   *float64          `json:"settle_ms,omitempty" jsonschema:"native only: how long the model runs in silence before the moment, 1000 unless given; 0 shows how it comes up"`
	Detail     string            `json:"detail,omitempty" jsonschema:"full (the default): a row of numbers for every frame drawn; summary: for the sheet's frames only"`
}

// SlowMotionReport is slow_motion's answer, beside its sheet.
type SlowMotionReport struct {
	Clock   string  `json:"clock"`
	Model   string  `json:"model,omitempty"`
	Seconds float64 `json:"seconds"`
	// Drawn is how many frames were drawn, EveryMS the usual time between two.
	Drawn   int     `json:"drawn"`
	EveryMS float64 `json:"every_ms"`
	// Critic is what a person watching would have noticed, the verdict first.
	Critic   []string             `json:"critic"`
	Findings []slowmotion.Finding `json:"findings"`
	// CameraFrom and CameraTo are how large the view showed a figure of size 1
	// at the start and the end, and TrailMS how long after the sound the
	// picture moved, when both were still before.
	CameraFrom float64          `json:"camera_from,omitempty"`
	CameraTo   float64          `json:"camera_to,omitempty"`
	TrailMS    *float64         `json:"trail_ms,omitempty"`
	Controls   []ControlApplied `json:"controls,omitempty"`
	// Turned are the controls that were at another value after the moment and
	// that this call did not turn.
	Turned []string `json:"turned_meanwhile,omitempty"`
	// Sound is what the critic of the sound said.
	Sound []string `json:"sound"`
	// Columns names the numbers of each of Rows, a frame each.
	Columns []string    `json:"columns"`
	Rows    [][]float64 `json:"rows"`
}

// slowMoment is a moment recorded.
type slowMoment struct {
	clock, model string
	ps           passage
	frames       []slowmotion.Frame
	applied      []ControlApplied
	turned       []string
	sound        listen.Capture
	live         bool
	brief        bool // numbers for the sheet's frames only
}

func slowMotionTools(s *mcp.Server, p player) {
	mcp.AddTool(s, &mcp.Tool{Name: "slow_motion", Description: "Look at EVERY frame of a short moment (duration_ms, 2000 unless given, up to 6000), for what still pictures miss: a flicker, a jump, a blank, a view that zooms by itself, missed frames. " +
		"Plays notes and turns controls at given times as perform_observe does. Answers a contact sheet PNG of the most telling frames (24 unless given, 8 to 48), in order, all cropped alike, each labeled with its number, its time in ms and the view's scale against the first frame's (view x1.00); " +
		"and JSON: the critic in plain words with its findings (kind zoom, step_back, jump, blank, white, flicker, missed, repeated, trail), and for every frame drawn a row of numbers: time, sound level in dB, lit share, the middle and the size of the lit part, change against the frame before, and camera, how large the rack's own view shows a figure of size 1, whatever the figure does. " +
		"On a native rack it renders the moment off the clock, silent and the same each time, on a fresh rack of its own showing link or model (set, routes, seed, fps and settle_ms as well), as the page opens it. On a page it records the tab as it plays: set the model first. " +
		"duration_ms unless given ends half a second after the last note."}, p.slowMotion)
}

func (p player) slowMotion(ctx context.Context, _ *mcp.CallToolRequest, a SlowMotionArgs) (*mcp.CallToolResult, any, error) {
	if a.Link == "" && a.Model == "" {
		ctls, err := p.r.Controls()
		if err != nil {
			return nil, nil, err
		}
		id, err := p.modelControl()
		if err != nil {
			return nil, nil, err
		}
		a.Model = rackmodel.Chosen(ctls, id)
	} else if _, page := p.r.(PageRack); page {
		return nil, nil, errors.New("link and model are for a native rack: set the page first, with link_load or model_set")
	}
	if a.Detail != "" {
		if _, err := detailOf(a.Detail); err != nil {
			return nil, nil, err
		}
	}
	var m slowMoment
	var err error
	if sm, live := p.r.(SlowMotioner); live {
		m, err = p.slowMotionLive(ctx, sm, a)
	} else {
		m, err = slowMotionRendered(ctx, a)
	}
	if err != nil {
		return nil, nil, err
	}
	m.brief = a.Detail == detailSummary
	rep, sheet, err := m.report(a.Frames)
	if err != nil {
		return nil, nil, err
	}
	res, err := reportResult(rep, sheet)
	return res, nil, err
}

// SlowMotion renders a moment off the clock and answers its report and its
// sheet, a PNG.
func SlowMotion(ctx context.Context, a SlowMotionArgs) (SlowMotionReport, []byte, error) {
	m, err := slowMotionRendered(ctx, a)
	if err != nil {
		return SlowMotionReport{}, nil, err
	}
	m.brief = a.Detail == detailSummary
	return m.report(a.Frames)
}

// slowPassage is the moment a asks for.
func slowPassage(a SlowMotionArgs) (passage, error) {
	if a.DurationMS == 0 && len(a.Notes) == 0 && a.MIDI == "" && len(a.Controls) == 0 {
		a.DurationMS = slowSecondsDef * 1000
	}
	ps, err := passageOf(a.Tempo, a.Notes, a.MIDI, a.Controls, a.DurationMS, slowSecondsMax)
	if err != nil {
		return ps, err
	}
	if n := a.Frames; n != 0 && (n < slowFramesMin || n > slowFramesMax) {
		return ps, fmt.Errorf("%d frames; %d to %d", n, slowFramesMin, slowFramesMax)
	}
	err = ps.framesSized(0, a.Width, a.Height)
	ps.frames = 0 // none are asked for one by one
	return ps, err
}

// slowMotionRendered records a moment on a fresh rack off the clock.
func slowMotionRendered(ctx context.Context, a SlowMotionArgs) (slowMoment, error) {
	if OfflineNew == nil {
		return slowMoment{}, errNativeOnly
	}
	ps, err := slowPassage(a)
	if err != nil {
		return slowMoment{}, err
	}
	fps := a.FPS
	if fps == 0 {
		fps = slowFPSDef
	}
	if fps < 1 || fps > renderFPSMax {
		return slowMoment{}, fmt.Errorf("%d frames a second; 1 to %d", fps, renderFPSMax)
	}
	settle := slowSettleDef
	if a.SettleMS != nil {
		settle = *a.SettleMS / 1000
	}
	if settle < 0 || settle > slowSettleMax {
		return slowMoment{}, fmt.Errorf("settle_ms %.0f; 0 to %.0f", settle*1000, slowSettleMax*1000)
	}
	o, err := OfflineNew(fps)
	if err != nil {
		return slowMoment{}, err
	}
	// As the page shows it: a model in its opening view, and the sound models
	// hearing what the speakers play, as the page's capture does.
	if v, ok := o.(interface {
		OpeningSet()
		CaptureSpeakersSet(on bool)
	}); ok {
		v.OpeningSet()
		v.CaptureSpeakersSet(true)
	}
	if err := offlineSet(o, PassageArgs{Link: a.Link, Model: a.Model, Set: a.Set, Routes: a.Routes, Seed: a.Seed}); err != nil {
		return slowMoment{}, err
	}
	scaled, _ := o.(interface{ CameraScale() float64 })
	m := slowMoment{clock: "render", model: a.Model, ps: ps}
	if m.model == "" {
		m.model, _, _ = strings.Cut(a.Link[strings.Index(a.Link, "#")+1:], "&")
	}
	rate := o.SampleRate()
	m.sound.Rate = rate
	total, pre := max(int(ps.seconds*float64(fps)+0.5), 1), max(int(settle*float64(fps)+0.5), 1)
	next := 0
	for i := -pre; i < total; i++ {
		if err := ctx.Err(); err != nil {
			return m, err
		}
		if i == 0 {
			m.sound.Start = -float64(len(m.sound.L)) / float64(rate)
			if len(ps.notes) > 0 {
				if err := o.NotesPlay(ps.notes); err != nil {
					return m, err
				}
			}
		}
		t := float64(i) / float64(fps)
		for ; i >= 0 && next < len(ps.controls) && ps.controls[next].at <= t; next++ {
			m.applied = append(m.applied, controlApply(ps.controls[next], t, o.Set))
		}
		img, l, r, err := o.Frame(ps.w, ps.h, nil, nil)
		if err != nil {
			return m, err
		}
		m.sound.L, m.sound.R = append(m.sound.L, l...), append(m.sound.R, r...)
		if i >= 0 && img != nil {
			// The frame shows the rack once its own sound was made.
			f := slowmotion.Frame{Px: append([]byte(nil), img.Px...), W: img.W, H: img.H, At: float64(i+1) / float64(fps)}
			if scaled != nil {
				f.Camera = scaled.CameraScale()
			}
			m.frames = append(m.frames, f)
		}
	}
	if len(m.frames) == 0 {
		return m, errors.New("the rack drew nothing")
	}
	return m, nil
}

func controlApply(tc timedControl, at float64, set func(id, value string) error) ControlApplied {
	ca := ControlApplied{ID: tc.id, Value: tc.value, At: at}
	if err := set(tc.id, tc.value); err != nil {
		ca.Err = err.Error()
	}
	return ca
}

// slowMotionLive records a moment as the rack plays it.
func (p player) slowMotionLive(ctx context.Context, sm SlowMotioner, a SlowMotionArgs) (slowMoment, error) {
	if len(a.Set)+len(a.Routes) > 0 || a.Seed != 0 || a.FPS != 0 || a.SettleMS != nil {
		return slowMoment{}, errors.New("set, routes, seed, fps and settle_ms are for a native rack, which renders off the clock; a page is recorded as it plays")
	}
	o, err := p.observer()
	if err != nil {
		return slowMoment{}, err
	}
	ps, err := slowPassage(a)
	if err != nil {
		return slowMoment{}, err
	}
	before, err := p.r.Controls()
	if err != nil {
		return slowMoment{}, err
	}
	if err := sm.SlowMotionStart(ps.seconds+slowLead, ps.w, ps.h); err != nil {
		if errors.Is(err, racklink.ErrPageOld) {
			return slowMoment{}, fmt.Errorf("slow_motion: %w", err)
		}
		return slowMoment{}, err
	}
	_, applied, c, anchor, err := observation(ctx, o, p.r.Set, ps)
	sl, serr := sm.SlowMotionStop()
	if err := errors.Join(err, serr); err != nil {
		return slowMoment{}, err
	}
	m := slowMoment{clock: p.clockName(), model: a.Model, ps: ps, applied: applied, live: true}
	c.Start -= anchor
	m.sound = c
	if m.frames, err = slowFrames(sl, anchor, ps.seconds); err != nil {
		return m, err
	}
	if after, err := p.r.Controls(); err == nil {
		m.turned = controlsTurned(before, after, ps.controls)
	}
	return m, nil
}

// slowFrames cuts a page's sheet into its frames, their times put on the
// clock whose anchor is the moment's start.
func slowFrames(sl racklink.SlowMotion, anchor, seconds float64) ([]slowmotion.Frame, error) {
	n := min(len(sl.MS), len(sl.Audio), len(sl.Camera))
	if n == 0 {
		return nil, errors.New("the page drew no frame meanwhile: its tab is hidden, or its window is covered")
	}
	_, b64, ok := strings.Cut(sl.Sheet, ",")
	if !ok {
		return nil, errors.New("the page's frames could not be read back")
	}
	raw, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, err
	}
	pic, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("the page's frames: %w", err)
	}
	if sl.W <= 0 || sl.H <= 0 || sl.Columns <= 0 || sl.PitchW < sl.W || sl.PitchH < sl.H {
		return nil, errors.New("the page's frames have no size")
	}
	// The audio clock steps a block at a time, so the frames' own even times
	// are laid on it by their middle distance.
	apart := make([]float64, n)
	for i := range apart {
		apart[i] = sl.Audio[i] - sl.MS[i]/1000
	}
	sort.Float64s(apart)
	offset := apart[n/2] - anchor
	var out []slowmotion.Frame
	cell := image.NewRGBA(image.Rect(0, 0, sl.W, sl.H))
	for i := range n {
		at := sl.MS[i]/1000 + offset
		if at < 0 || at > seconds {
			continue
		}
		draw.Draw(cell, cell.Bounds(), pic, image.Pt(i%sl.Columns*sl.PitchW, i/sl.Columns*sl.PitchH), draw.Src)
		px := make([]byte, 3*sl.W*sl.H)
		for k := range sl.W * sl.H {
			copy(px[3*k:3*k+3], cell.Pix[4*k:4*k+3])
		}
		out = append(out, slowmotion.Frame{Px: px, W: sl.W, H: sl.H, At: at, Camera: sl.Camera[i]})
	}
	if len(out) < 2 {
		return nil, errors.New("the page drew no frame within the moment: its tab is hidden, or its window is covered")
	}
	return out, nil
}

// controlsTurned are the controls whose value differs, but for those turned.
func controlsTurned(before, after []racktui.Control, turned []timedControl) []string {
	was := map[string]string{}
	for _, c := range before {
		was[c.ID] = c.Value
	}
	for _, tc := range turned {
		delete(was, tc.id)
	}
	var out []string
	for _, c := range after {
		if v, ok := was[c.ID]; ok && v != c.Value {
			out = append(out, c.ID)
		}
	}
	return out
}

// sizesView reports whether control id sizes what is seen of model: the view's
// own controls, a gain, and the model's knobs.
func sizesView(id, model string) bool {
	if gainsView(id) {
		return true
	}
	for _, pre := range []string{model + "-", "grid-", "lat-", "bay-", "rotation-"} {
		if pre != "-" && strings.HasPrefix(id, pre) {
			return true
		}
	}
	return id == "mode-select"
}

// gainsView reports whether id is the Zoom or a figure's gain, which nothing
// but a hand turns.
func gainsView(id string) bool {
	return id == "camera-zoom" || strings.HasSuffix(id, "-gain") || strings.HasSuffix(id, "-vg") || strings.HasSuffix(id, "-span")
}

// report measures the moment's frames and draws its sheet of most of them.
func (m slowMoment) report(most int) (SlowMotionReport, []byte, error) {
	if most == 0 {
		most = slowFramesDef
	}
	for i := range m.frames {
		m.frames[i].LevelDB = levelAt(m.sound, m.frames[i].At)
	}
	ms := slowmotion.Measure(m.frames, m.live)
	told := slowmotion.Told{SoundFrom: soundBegins(m.sound, m.ps.seconds)}
	for _, n := range m.ps.notes {
		told.Struck = append(told.Struck, n.Start, n.Start+n.Dur)
	}
	for _, c := range m.applied {
		told.Struck = append(told.Struck, c.At)
		if sizesView(c.ID, m.model) {
			told.Sized = append(told.Sized, c.At)
		}
	}
	for _, id := range m.turned {
		if gainsView(id) {
			for _, f := range ms { // it is not known when
				told.Sized = append(told.Sized, f.At)
			}
		}
	}
	found := slowmotion.Critic(ms, told)
	rep := SlowMotionReport{Clock: m.clock, Model: m.model, Seconds: m.ps.seconds, Drawn: len(ms), EveryMS: 1000 * slowmotion.Interval(ms),
		Findings: found, CameraFrom: ms[0].Camera, CameraTo: ms[len(ms)-1].Camera, Controls: m.applied, Turned: m.turned}
	if rep.Findings == nil {
		rep.Findings = []slowmotion.Finding{}
	}
	if late, ok := slowmotion.Trail(ms, told); ok {
		late *= 1000
		rep.TrailMS = &late
	}
	rep.Critic = slowSaid(found, len(ms))
	heard := window(m.sound, 0, m.ps.seconds)
	sent := m.ps.sent()
	rep.Sound = listen.Critic(listen.CriticArgs{Capture: heard, Heard: listen.Hear(heard, sent), Sources: sourcesHeard(heard), Sent: sent, Played: heard.Played, Tempo: m.ps.tempo}).Said
	rep.Columns = []string{"ms", "level_db", "lit", "x", "y", "w", "h", "change", "camera"}
	chosen := slowmotion.Choose(ms, found, most)
	for i, f := range ms {
		if m.brief && !slices.Contains(chosen, i) {
			continue
		}
		rep.Rows = append(rep.Rows, []float64{math.Round(f.At * 1000), math.Round(f.LevelDB), f.Lit, round3(f.X), round3(f.Y), round3(f.W), round3(f.H), f.Change, round4Digits(f.Camera)})
	}
	sheet, err := m.sheet(ms, chosen)
	return rep, sheet, err
}

func round3(x float64) float64 { return math.Round(x*1000) / 1000 }

// round4Digits keeps four digits of x however small it is: a large model is seen
// at a scale of a thousandth.
func round4Digits(x float64) float64 {
	if x == 0 {
		return 0
	}
	unit := math.Pow(10, math.Floor(math.Log10(math.Abs(x)))-3)
	return math.Round(x/unit) * unit
}

// slowSaid is the critic's account, the verdict first.
func slowSaid(found []slowmotion.Finding, drawn int) []string {
	if len(found) == 0 {
		return []string{fmt.Sprintf("Nothing to remark in %d frames: the view held, and no jump, blank, flicker or missed frame.", drawn)}
	}
	faults := 0
	for _, f := range found {
		if f.Kind != slowmotion.KindStepBack {
			faults++
		}
	}
	out := []string{fmt.Sprintf("%d to look at in %d frames.", faults, drawn)}
	if faults == 0 {
		out[0] = fmt.Sprintf("Nothing wrong in %d frames, but the view stood back to give the figure room.", drawn)
	}
	kinds := map[string]int{}
	for _, f := range found {
		kinds[f.Kind]++
		if kinds[f.Kind] > slowSaidMost {
			continue
		}
		out = append(out, strings.ToUpper(f.Said[:1])+f.Said[1:]+".")
	}
	for _, kind := range sortedKeys(kinds) {
		if more := kinds[kind] - slowSaidMost; more > 0 {
			out = append(out, fmt.Sprintf("And %d more of the kind %s, in findings.", more, kind))
		}
	}
	return out
}

// sheet is the frames chosen, in order, all cropped to one box: a crop of each
// alone would hide a zoom.
func (m slowMoment) sheet(ms []slowmotion.Measured, chosen []int) ([]byte, error) {
	all := make([]*rackpic.Image, len(m.frames))
	for i, f := range m.frames {
		all[i] = &rackpic.Image{W: f.W, H: f.H, Px: f.Px}
	}
	w, h := all[0].W, all[0].H
	x0, y0, x1, y1 := fitBox(all, w, h)
	cells := make([]observepic.Frame, 0, len(chosen))
	for _, i := range chosen {
		img := all[i]
		if x1-x0 < float64(w) {
			img = fitted(img, x0, y0, x1, y1, w, h)
		}
		label := "#" + strconv.Itoa(i+1) + " " + strconv.Itoa(int(math.Round(ms[i].At*1000))) + " ms"
		if ms[0].Camera > 0 && ms[i].Camera > 0 {
			label += " view x" + strconv.FormatFloat(ms[i].Camera/ms[0].Camera, 'f', 2, 64)
		}
		if ms[i].Missed > 0 {
			label += " +" + strconv.Itoa(ms[i].Missed)
		}
		cells = append(cells, observepic.Frame{Px: img.Px, W: img.W, H: img.H, Label: label})
	}
	return pngEncode(observepic.Filmstrip([][]observepic.Frame{cells}, nil, min(slowColumns, len(cells)), observepic.WidthMax))
}

// levelAt is c's level in dB in the slowLevelSeconds before at.
func levelAt(c listen.Capture, at float64) float64 {
	end := min(int((at-c.Start)*float64(c.Rate)), len(c.L))
	from := max(end-int(slowLevelSeconds*float64(c.Rate)), 0)
	if end <= from {
		return -120
	}
	sum := 0.0
	for i := from; i < end; i++ {
		sum += float64(c.L[i])*float64(c.L[i]) + float64(c.R[i])*float64(c.R[i])
	}
	return max(10*math.Log10(sum/float64(2*(end-from))+1e-12), -120)
}

// soundBegins is when c, silent until then, is first heard within its first
// seconds, or -1.
func soundBegins(c listen.Capture, seconds float64) float64 {
	const heard = 0.003 // -50 dB
	for i := range c.L {
		if max(math.Abs(float64(c.L[i])), math.Abs(float64(c.R[i]))) < heard {
			continue
		}
		at := c.Start + float64(i)/float64(c.Rate)
		if float64(i)/float64(c.Rate) < 0.02 || at > seconds {
			return -1 // sounding from the start, or after the moment
		}
		return at
	}
	return -1
}
