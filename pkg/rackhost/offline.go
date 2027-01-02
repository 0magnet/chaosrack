package rackhost

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/shader"
)

// The rack off the clock, for `chaosrack render` to make a video of: every
// control the panel has, set by its id, and the scene drawn a frame at a
// time at a fixed rate, however long each takes to draw. Its clock moves a
// frame's worth between frames and no further, so what runs on time — a
// trail, a turn, the phosphor's afterglow, Persist, the XY's glow — runs at
// the video's pace rather than the machine's; and its capture is the samples
// it is handed with each frame rather than this machine's audio, so an
// embedding of a recording is drawn from exactly the stretch of it that
// frame stands for.

// Offline is a rack drawn frame by frame at FPS frames a second.
type Offline struct {
	r     *Rack
	fps   int
	frame int
	epoch time.Time
	now   time.Time
	spk   [2][]float32
}

// NewOffline is a rack at the catalog's defaults, off the clock, with Timing's
// TBC on so that a frame stands for its own share of a second rather than a
// sixtieth.
func NewOffline(fps int) (*Offline, error) { return offlineNew(fps, true) }

// offlineNew is NewOffline, its pictures whole in every frame, or as far as a
// frame of the live rack gets with them, for what does not look at them.
func offlineNew(fps int, whole bool) (*Offline, error) {
	if fps <= 0 {
		return nil, fmt.Errorf("%d frames a second", fps)
	}
	r, err := New()
	if err != nil {
		return nil, err
	}
	o := &Offline{r: r, fps: fps, epoch: time.Unix(0, 0)}
	r.grid.offline = true // a render: its labels are a recording's
	o.now = o.epoch
	clock := func() time.Time { return o.now }
	r.sound.mu.Lock()
	r.sound.now = clock
	r.sound.games.now = clock
	r.sound.mu.Unlock()
	r.scene.mu.Lock()
	r.scene.last = o.now
	// A render is the same each time it is made: one pose, not a random one.
	r.scene.angle = [3]float64{0.35, 0, 0}
	r.scene.trail.exact = true
	r.scene.mu.Unlock()
	r.mu.Lock()
	r.fed = true
	if whole {
		for _, v := range r.analyzers.figures {
			attractor.FigureSettle(v.fig) // or a picture would be as far as this machine is quick
		}
	}
	r.opening = opening{never: true, off: true} // a render is of what it is told
	err = r.set("tbc-sw", "1")
	r.mu.Unlock()
	return o, err
}

// SampleRate is the rate a frame's samples are counted at.
func (o *Offline) SampleRate() int { return sampleRate }

// Controls are the rack's controls, with their values now.
func (o *Offline) Controls() []racktui.Control {
	o.r.mu.Lock()
	defer o.r.mu.Unlock()
	return slices.Clone(o.r.ctls)
}

// Set turns control id to value, as a hand on the panel does, but refuses a
// number outside the control's range rather than stopping the knob at its
// end, as render's --set always has: a render asked for one value and drawn
// at another reports on a picture nobody asked for. A selector takes the
// name it shows as well as its value ("P31 green" as well as "1").
func (o *Offline) Set(id, value string) error {
	if id == attractor.LinkLoop || id == attractor.GridCellsControl { // as a link carries them, for a scene
		return o.r.Set(id, value)
	}
	o.r.mu.Lock()
	i, ok := o.r.byID[id]
	var c racktui.Control
	if ok {
		c = o.r.ctls[i]
	}
	o.r.mu.Unlock()
	if !ok {
		return fmt.Errorf("the rack has no control %q", id)
	}
	v := strings.TrimSpace(value)
	switch {
	case c.IsText || c.IsSwitch:
	case c.IsSelect:
		for k, lb := range c.Labels {
			if k < len(c.Options) && !slices.Contains(c.Options, v) && strings.EqualFold(strings.Join(strings.Fields(lb), " "), v) {
				v = c.Options[k]
			}
		}
	case c.Max > c.Min:
		f, err := strconv.ParseFloat(v, 64)
		// A knob's ends are float32s, so -5.2 typed is a hair below its own -5.2.
		if g := float32(f); err == nil && (g < float32(c.Min) || g > float32(c.Max)) {
			return fmt.Errorf("%s=%s is outside its range %g .. %g", id, v, c.Min, c.Max)
		}
	}
	if c.IsText {
		v = value
	}
	return o.r.Set(id, v)
}

// Models lists the keys SelectModel takes (Rack.Models).
func (o *Offline) Models() []string { return o.r.Models() }

// Models lists the keys ModelSelect takes, in the selector's order with
// each family's members after it.
func (r *Rack) Models() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []string
	add := func(keys []string) {
		for _, k := range keys {
			if k != "" && !slices.Contains(out, k) {
				out = append(out, k)
			}
		}
	}
	if r.selector != "" {
		add(r.ctls[r.byID[r.selector]].Options)
	}
	for _, c := range r.ctls {
		if isFamily(c.ID) {
			add(c.Options)
		}
	}
	return out
}

// SelectModel puts the model selector on key, as Rack.ModelSelect does.
func (o *Offline) SelectModel(key string) error { return o.r.ModelSelect(key) }

// ModelSelect puts the model selector on key, or, for a member of a family
// (Sprott B–S), on the family's position with its lettered dial on key.
func (r *Rack) ModelSelect(key string) error {
	key, err := r.modelNamed(key)
	if err != nil {
		return err
	}
	r.mu.Lock()
	sel := r.selector
	if sel == "" {
		r.mu.Unlock()
		return fmt.Errorf("the rack has no model selector")
	}
	fam, _ := r.familyOf(key)
	known := fam != "" || slices.Contains(r.ctls[r.byID[sel]].Options, key)
	r.mu.Unlock()
	if !known {
		return fmt.Errorf("the rack has no model %q", key)
	}
	if err := r.Set(sel, key); err != nil || fam == "" {
		return err
	}
	return r.Set(fam, key) // the first member stands for them all on the knob
}

// SetPose puts the model at the X→Y→Z euler pose a, in radians, as a page
// link's rot does (in degrees there); the rate knobs and auto-rotate turn it
// on from there.
func (o *Offline) SetPose(a [3]float64) {
	o.r.mu.Lock()
	o.r.poseTo = &a
	o.r.mu.Unlock()
}

// SetBackground draws the scene on c rather than on the panel's near-black,
// as a video of the page wants its canvas's black. It is the whole
// process's: a render draws one rack.
func (o *Offline) SetBackground(c color.RGBA) { SceneBackgroundSet(c) }

// SceneBackgroundSet draws every rack's scene on c rather than on the
// panel's near-black, as a window drawing the page's panel wants the page's
// black. It is the whole process's.
func SceneBackgroundSet(c color.RGBA) { sceneBack = c }

// Route routes control id on the offline rack, as Rack.Route does.
func (o *Offline) Route(id, spec string) error { return o.r.Route(id, spec) }

// Route routes control id as a page link's m. or vm. key does, from spec in
// the link's own form: source~bands~depth[~shape], such as
// st~0,0,0,0,0,0,0,0~0.4~swing. The bands may be fewer than the EQ's.
func (r *Rack) Route(id, spec string) error {
	f := strings.Split(spec, "~")
	if len(f) != 3 && len(f) != 4 {
		return fmt.Errorf("%s: a route is source~bands~depth[~shape], not %q", id, spec)
	}
	var m modRoute
	for _, c := range attractor.ModChannels() {
		if c.Name == f[0] || c.Key == f[0] { // the name a link stores, or the column's label
			m.channel = c.Name
		}
	}
	if m.channel == "" {
		return fmt.Errorf("%s: no source %q", id, f[0])
	}
	for i, b := range strings.Split(f[1], ",") {
		if i >= len(m.bands) {
			break
		}
		v, err := finiteParse(b, 32)
		if err != nil {
			return fmt.Errorf("%s: band %q: %w", id, b, err)
		}
		m.bands[i] = float32(v)
	}
	lvl, err := finiteParse(f[2], 32)
	if err != nil {
		return fmt.Errorf("%s: depth %q: %w", id, f[2], err)
	}
	m.level = float32(lvl)
	if len(f) == 4 && f[3] != "push" { // push is the default, which a link leaves out
		if !attractor.IsModShape(f[3]) {
			return fmt.Errorf("%s: no shape %q", id, f[3])
		}
		m.shape = f[3]
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, found := r.modDestAt(id); !found && !r.routeAnywhere(id) {
		return fmt.Errorf("the Mod matrix has no row %q for this model", id)
	}
	r.mod.routes[id] = m
	if r.routeAnywhere(id) {
		r.modRetarget(r.panelModel())
	}
	return nil
}

// Samples is how many samples frame i stands for: the frames' shares of a
// second, counted so that they add up to the second exactly.
func (o *Offline) Samples(i int) int {
	return (i+1)*sampleRate/o.fps - i*sampleRate/o.fps
}

// Frame draws the next frame, w by h, after feeding the rack this frame's
// stretch of the capture, l and r (Samples long; shorter is padded with
// silence). It returns the picture and what the rack's speakers played over
// the frame: its generators, Model Out and the rest, as the Mixer sends them.
func (o *Offline) Frame(w, h int, l, r []float32) (img *rackpic.Image, spkL, spkR []float32, err error) {
	n := o.Samples(o.frame)
	s := o.r.sound
	s.capt.feed(l, r, n)
	o.spk[0], o.spk[1] = grown(o.spk[0], n), grown(o.spk[1], n)
	o.frame++
	o.r.mu.Lock()
	o.r.outlineLook() // before the notes, which are made before the scene
	o.r.chordsFollow()
	for _, v := range o.r.analyzers.figures {
		attractor.FigureFrame(v.fig, max(w, h))
	}
	o.r.mu.Unlock()
	o.now = o.epoch.Add(time.Duration(int64(o.frame) * int64(time.Second) / int64(o.fps)))
	// The speakers' samples, and with them the rack's signal, made up to
	// the frame's end, as the speaker asks for them while it plays.
	o.r.Fill(o.spk[0], o.spk[1])
	img, err = o.r.Scene(w, h, 1)
	return img, o.spk[0], o.spk[1], err
}

// feed puts n samples of l and r into the capture, padded with silence past
// their end, as a capture writing them would.
func (c *capture) feed(l, r []float32, n int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.most = max(c.most, n)
	for i := range n {
		var a, b float32
		if i < len(l) {
			a = l[i]
		}
		if i < len(r) {
			b = r[i]
		}
		c.fifo[0] = append(c.fifo[0], a)
		c.fifo[1] = append(c.fifo[1], b)
	}
	if over := len(c.fifo[0]) - captureDepth; over > 0 {
		// Not taken (no model listens): kept no deeper than a recording.
		c.fifo[0] = append(c.fifo[0][:0], c.fifo[0][over:]...)
		c.fifo[1] = append(c.fifo[1][:0], c.fifo[1][over:]...)
	}
}

// ShaderPaintSet has the Shader model, and BEHIND's shader, drawn by
// paint: a GPU with no window (pkg/shaderegl).
func (o *Offline) ShaderPaintSet(paint func(s *sceneframe.Shader, w, h int) (*image.RGBA, error)) {
	o.r.mu.Lock()
	o.r.shaders.paint = paint
	o.r.mu.Unlock()
}

// ShaderLoad reads a shader file for the Shader model, as Rack.ShaderLoad.
func (o *Offline) ShaderLoad(name string, src []byte, read func(name string) ([]byte, error)) error {
	return o.r.ShaderLoad(name, src, read)
}

// SceneShader puts a scene layer's shader on SHDR and leaves the model as it is:
// a carried one by name, or the file read gives.
func (o *Offline) SceneShader(name string, read func(name string) ([]byte, error)) error {
	if i := slices.Index(shader.BundledNames, name); i >= 0 {
		return o.r.Set("shader-pick", strconv.Itoa(i))
	}
	src, err := read(name)
	if err != nil {
		return err
	}
	p, err := shader.ParseReadingVertex(name, src, read)
	if err != nil {
		return err
	}
	o.r.mu.Lock()
	o.r.shaders.loaded = p
	o.r.mu.Unlock()
	return o.r.Set("shader-pick", strconv.Itoa(len(shader.BundledNames)))
}

// SceneShaderSet turns the shader's own controls by their names, over what the
// knobs say, until the next call.
func (o *Offline) SceneShaderSet(set map[string]float64) {
	o.r.mu.Lock()
	o.r.shaders.sceneSet = set
	o.r.mu.Unlock()
}

// SeedSet starts what the rack picks at random again from seed, so a render
// given the same seed and the same input is the same.
func (o *Offline) SeedSet(seed uint64) { o.r.chance.seedSet(seed) }

// NotesPlay plays notes, their times in seconds from the frame drawn next.
func (o *Offline) NotesPlay(notes []notesched.Note) error { return o.r.NotesPlay(notes) }

// MIDILoad loads a Standard MIDI File into the Player, as Rack.MIDILoad.
func (o *Offline) MIDILoad(name string, data []byte) (float64, error) {
	return o.r.MIDILoad(name, data)
}

// LinkLoad sets the rack as a permalink says, as Rack.LinkLoad.
func (o *Offline) LinkLoad(link string, merge bool) (applied, skipped, reset []string, err error) {
	return o.r.LinkLoad(link, merge)
}

// Measures is what the rack hears and sees now, as Rack.Measures, without
// the frame times: an offline rack draws as fast as it can, and its render
// is the same each time.
func (o *Offline) Measures() map[string]float64 {
	m := o.r.Measures()
	for k := range m {
		if strings.HasPrefix(k, "frame/") {
			delete(m, k)
		}
	}
	return m
}

// ModelControl is the control that chooses the model.
func (o *Offline) ModelControl() string { return o.r.ModelControl() }

// FrameTime is the clock time of the frame drawn next, in seconds.
func (o *Offline) FrameTime() float64 {
	return float64(o.frame) / float64(o.fps)
}

// NotesQueue plays notes on the Keys and (channel 10) the Drums, their
// times in seconds from the start of the frame drawn next, each on the
// sample it falls on. Unlike NotesPlay it leaves the notes sent before it
// alone, so a scene can send each frame's own.
func (o *Offline) NotesQueue(notes []notesched.Note) {
	s := o.r.sound
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, n := range notes {
		wait := max(int(math.Round(n.Start*sampleRate)), 0)
		if n.Channel == notesched.DrumChannel {
			s.drumStruck(n.Key, n.Velocity, wait, false)
			continue
		}
		s.keys.play(n.Key, min(max(n.Velocity, 1), 127), wait, int(math.Round(n.Dur*sampleRate)))
	}
}

// Rack is the rack itself, for a front end that draws its panel.
func (o *Offline) Rack() *Rack { return o.r }

// CaptureSpeakersSet has the capture the rack hears carry what its own
// speakers play as well as what it is fed, sample for sample, as the
// page's capture of the machine it plays on does: so an audio model draws
// the Keys the rack plays.
func (o *Offline) CaptureSpeakersSet(on bool) { o.r.CaptureSpeakersSet(on) }

// CaptureSpeakersSet is Offline.CaptureSpeakersSet for a rack that plays, where
// what it is fed has none of its own sound in it.
func (r *Rack) CaptureSpeakersSet(on bool) {
	s := r.sound
	s.mu.Lock()
	s.speakersHeard = on
	s.mu.Unlock()
}

// CameraScale is how large the last frame showed a figure of size 1, as a
// share of the scene, whatever was drawn: the camera and its zoom, and the XY
// scope's own scale. 0 is a frame with no camera, such as a shader's.
func (o *Offline) CameraScale() float64 {
	o.r.scene.mu.Lock()
	scale := o.r.scene.scale
	if framed := o.r.scene.framed; len(framed) > 0 {
		// As the renderer frames it (attractor.DrawOptions.Fit).
		scale /= max(farthest(framed, attractor.BoundsMid(framed)), 1e-9)
	}
	o.r.scene.mu.Unlock()
	o.r.mu.Lock()
	defer o.r.mu.Unlock()
	if level := o.r.analyzers.deflected; level > 0 && o.r.model() == "xy" {
		scale /= level
	}
	return scale
}
