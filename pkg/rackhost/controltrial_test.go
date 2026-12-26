//go:build !js

package rackhost

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/draw"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
	"github.com/0magnet/chaosrack/pkg/rhythm"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
)

// trial is one run of a rack off the clock: what it is set to first, and the
// control turned halfway through.
type trial struct {
	model string
	sets  []string // id, value, id, value…
	keys  bool     // a chord is played on the Keys
	lean  bool     // softly, and then pressed down on
	held  bool     // a chord is held on the Keys from the start
	again bool     // the chord after the turn is the one before it
	hits  bool     // and the Drums are struck
	mute  bool     // no recording is fed to the capture
	route string   // a route for the Mod matrix: id=spec
	pads  bool     // pads are lit on the Matrix, which runs
	mono  bool     // the recording is alike on both sides
	size  int      // frames before the turn, and as many after; 0 is trialFrames
	look  bool     // the panel is looked at every frame, not only after the last
	rise  bool     // the recording gets louder and higher as it goes
	file  bool     // a MIDI file is loaded into the player
	video bool     // a video plays: a white bar crossing green
	tries []string // what the control is turned to, where its ends do not say
	then  []string // id, value set right after the turn, or MODEL and a model
}

const (
	trialFPS    = 20
	trialFrames = 8
	trialW      = 96
	trialH      = 72
)

// outcome is what a trial saw and heard after the turn.
type outcome struct {
	scene  [][]byte
	sound  []float32
	texts  map[int]string // the picture's items as they read and look
	canvas map[int][]byte
	err    error
}

func (tr trial) key(id, value string) string {
	return fmt.Sprintf("%+v|%s=%s", tr, id, value)
}

// run plays the trial, turning id to value halfway; "" turns nothing.
func (tr trial) run(id, value string) (out outcome) {
	fail := func(err error) outcome { out.err = err; return out }
	o, err := NewOffline(trialFPS)
	if err != nil {
		return fail(err)
	}
	o.SeedSet(1)
	o.ShaderPaintSet(shaderStandIn)
	if tr.file {
		if _, err := o.MIDILoad("trial.mid", trialMIDI); err != nil {
			return fail(err)
		}
	}
	if tr.model != "" {
		if err := o.SelectModel(tr.model); err != nil {
			return fail(err)
		}
	}
	for i := 0; i+1 < len(tr.sets); i += 2 {
		if err := o.Set(tr.sets[i], tr.sets[i+1]); err != nil {
			return fail(fmt.Errorf("%s=%s: %w", tr.sets[i], tr.sets[i+1], err))
		}
	}
	if rid, spec, ok := strings.Cut(tr.route, "="); ok {
		if err := o.Route(rid, spec); err != nil {
			return fail(err)
		}
	}
	half := cmp.Or(tr.size, trialFrames)
	strike := func(f int) {
		var notes []notesched.Note
		vel := 96
		if tr.lean {
			vel = 40
		}
		if tr.keys {
			for k, n := range []int{48, 55, 64} {
				if f > 0 && !tr.again {
					n += 2 // a note still ringing would keep the voice it began with
				}
				notes = append(notes, notesched.Note{Key: n, Velocity: vel, Start: 0.01 * float64(k), Dur: 0.3})
			}
		}
		if tr.hits {
			for i, n := range []int{36, 38, 45, 42, 49} {
				notes = append(notes, notesched.Note{Channel: notesched.DrumChannel, Key: n, Velocity: 100, Start: 0.03 * float64(i), Dur: 0.1})
			}
		}
		o.NotesQueue(notes)
	}
	tr.handsOn(o.r)
	var l, r []float32
	at := 0
	video := &videoMade{closed: make(chan struct{})}
	if tr.video {
		o.r.mu.Lock()
		o.r.videoIn.src = video
		o.r.mu.Unlock()
	}
	for f := range 2 * half {
		video.frame = pictureFrame(uint64(f+1), 4+3*f%50) //nolint:gosec // f counts up from 0
		if f == half {
			if err := o.Set(id, value); id != "" && err != nil {
				return fail(fmt.Errorf("%s=%s: %w", id, value, err))
			}
			for i := 0; i+1 < len(tr.then); i += 2 {
				if tr.then[i] == "MODEL" {
					if err := o.SelectModel(tr.then[i+1]); err != nil {
						return fail(err)
					}
					continue
				}
				if err := o.Set(tr.then[i], tr.then[i+1]); err != nil {
					return fail(err)
				}
			}
		}
		if f == 0 || f == half {
			strike(f)
		}
		n := o.Samples(f)
		l, r = grown(l, n), grown(r, n)
		for i := range n {
			l[i], r[i] = 0, 0
			if !tr.mute {
				t := float64(at+i) / sampleRate
				l[i], r[i] = trialSound(t, tr.rise)
				if tr.mono {
					r[i] = l[i]
				}
			}
		}
		at += n
		img, sl, sr, err := o.Frame(trialW, trialH, l, r)
		if err != nil {
			return fail(err)
		}
		if f >= half {
			out.scene = append(out.scene, slices.Clone(img.Px))
			out.sound = append(append(out.sound, sl...), sr...)
			if tr.look {
				if err := out.readPanel(o, id); err != nil {
					return fail(err)
				}
			}
		}
	}
	if err := out.readPanel(o, id); err != nil {
		return fail(err)
	}
	return out
}

// handsOn holds the keys and lights the pads the trial wants from the start.
func (tr trial) handsOn(r *Rack) {
	if tr.held {
		r.sound.mu.Lock()
		for _, n := range []int{48, 55, 64} {
			r.sound.keys.down(n, 0)
		}
		r.sound.mu.Unlock()
	}
	if tr.lean {
		r.sound.mu.Lock()
		r.sound.keys.touch.press = 1
		r.sound.mu.Unlock()
	}
	if tr.pads {
		m := &r.sound.mat
		r.sound.mu.Lock()
		m.armed, m.run = true, true
		for c := range rhythm.GridSteps {
			m.pat[c][(c*5)%8] = true
		}
		r.sound.mu.Unlock()
	}
}

// readPanel adds what the panel says and shows now, but for control id's own
// part and the readout beside it.
func (out *outcome) readPanel(o *Offline, id string) error {
	pic, err := o.r.Picture()
	if err != nil {
		return err
	}
	if out.texts == nil {
		out.texts, out.canvas = map[int]string{}, map[int][]byte{}
	}
	own := func(it *rackpic.Item) bool {
		b, ok := pic.Ctls[id]
		x, y := it.X+it.W/2, it.Y+it.H/2
		return ok && x > b[0]-30 && x < b[0]+b[2]+30 && y > b[1]-60 && y < b[1]+b[3]+60
	}
	var want []rackpic.CanvasWant
	for i, it := range pic.Items {
		if it == nil {
			continue
		}
		if it.Canvas != 0 {
			want = append(want, rackpic.CanvasWant{Index: i, W: 96, H: 72})
			continue
		}
		if own(it) {
			continue
		}
		if it.Text == "" && it.Angle == nil && it.Fill == nil {
			continue
		}
		s := it.Text
		if it.Angle != nil {
			s += fmt.Sprintf(" at %.1f", *it.Angle)
		}
		if it.Fill != nil {
			s += fmt.Sprintf(" on %06x", *it.Fill)
		}
		out.texts[i] += s + "|"
	}
	shown, err := o.r.Canvases(0, want)
	if err != nil {
		return err
	}
	for i, m := range shown {
		out.canvas[i] = slices.Clone(m.Px)
	}
	return nil
}

// trialSound is the recording a trial's capture is fed: a chord that beats,
// a thump four times a second and some hiss, not alike on the two sides.
func trialSound(t float64, rise bool) (l, r float32) {
	pitch, loud := 1.0, 1.0
	if rise {
		pitch, loud = 1+t/8, 0.2+t/4
	}
	tone := func(f, a float64) float64 { return loud * a * math.Sin(2*math.Pi*pitch*f*t) }
	thump := math.Exp(-18*math.Mod(t, 0.25)) * math.Sin(2*math.Pi*70*t)
	hiss := 0.02 * math.Sin(1e5*math.Sin(9973*t))
	a := tone(220, 0.16) + tone(277.2, 0.1) + tone(1760, 0.04) + 0.3*thump + hiss
	b := tone(220, 0.1) + tone(331, 0.14) + tone(3520, 0.03) + 0.2*thump - hiss
	return float32(a), float32(b)
}

// effect is how far two outcomes are apart: the scene's pixels (0 to 255),
// the sound's samples (root mean square), the panel's screens, and how many
// of its other parts read differently.
type effect struct {
	scene, sound, screen float64
	parts                int
	what                 string
}

func bytesApart(a, b []byte) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 255
	}
	sum := 0
	for i := range a {
		d := int(a[i]) - int(b[i])
		sum += max(d, -d)
	}
	return float64(sum) / float64(len(a))
}

func (out *outcome) apart(b outcome) (e effect) {
	for i := range out.scene {
		e.scene = max(e.scene, bytesApart(out.scene[i], b.scene[i]))
	}
	for i := range out.sound {
		d := float64(out.sound[i] - b.sound[i])
		e.sound += d * d
	}
	e.sound = math.Sqrt(e.sound / float64(max(len(out.sound), 1)))
	for i := range out.canvas {
		e.screen = max(e.screen, bytesApart(out.canvas[i], b.canvas[i]))
	}
	var what []string
	for i, s := range out.texts {
		if s2, ok := b.texts[i]; ok && s2 != s {
			e.parts++
			what = append(what, fmt.Sprintf("%d:%.14s>%.14s", i, s, b.texts[i]))
		}
	}
	sort.Strings(what)
	e.what = strings.Join(what[:min(len(what), 4)], " ")
	return e
}

// ends are the values a control is tried at besides its own: a dial's two
// ends, a switch's other state, every other position of a selector.
func ends(c *racktui.Control) []string {
	switch {
	case c.IsText:
		return []string{"x + y"}
	case c.IsSwitch:
		if c.Value == "1" {
			return []string{"0"}
		}
		return []string{"1"}
	case c.IsSelect:
		var out []string
		for _, o := range c.Options {
			if o != c.Value {
				out = append(out, o)
			}
		}
		return out
	}
	at := func(v float64) string { return strconv.FormatFloat(v, 'g', 6, 64) }
	return []string{at(c.Max), at(c.Min), at((c.Max + 2*c.Min) / 3)}
}

// shaderStandIn draws a shader without a GPU: a plain picture whose shade
// moves with every value the shader would be given.
func shaderStandIn(s *sceneframe.Shader, w, h int) (*image.RGBA, error) {
	sum := fnv.New32a()
	fmt.Fprint(sum, s.Program.Name, s.Fade, s.Frame.Time, s.Frame.Values, s.Frame.Extras) //nolint:errcheck // a hash takes everything
	n := sum.Sum(nil)
	m := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(m, m.Bounds(), image.NewUniform(color.RGBA{n[0], n[1], n[2], 255}), image.Point{}, draw.Src)
	return m, nil
}

// trialMIDI is a MIDI file of one track: a note a beat for eight beats.
var trialMIDI = func() []byte {
	var track []byte
	for i := range 8 {
		n := byte(60 + i)
		track = append(track, 0, 0x90, n, 96, 48, 0x80, n, 0)
	}
	track = append(track, 0, 0xff, 0x2f, 0)
	return append([]byte("MThd\x00\x00\x00\x06\x00\x00\x00\x01\x00\x60MTrk\x00\x00\x00"+string(rune(len(track)))), track...)
}()
