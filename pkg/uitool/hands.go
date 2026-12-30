//go:build !js

package uitool

// Subcommand hands: the same mouse and keys on the page and on the native rack
// in its Gio window, and what each control stands at after them.
//
//	chaosrack uitool hands --serve ./chaosrack-gio [--gio-page build/gio-wasm]
//
// Every kind of control of the panel (a dial with stops, an endless one, a
// logarithmic one, a selector, a color's ring, ...) is given every movement of
// handMoves: slow and fast drags round and across it, the wheel's notches on
// the knob and on its fine cap, the arrow keys, clicks, buttons and resets, from
// the middle and from the ends of its range. The window is chaosrack gio start
// on an Xvfb of its own, or with --hands-window web the build for a browser
// (docs/gio-wasm.md). It says where its parts are and what it stands at through
// a probe (pkg/rackcanvas/probe.go); the page through its DOM. A difference that
// testdata/hands.tsv does not name fails the run.

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

var (
	handsWindow = fs.String("hands-window", "native", "hands: the window compared with the page: native (Xvfb), or web, the build for a browser")
	handsPage   = fs.String("gio-page", "", "hands: with --hands-window web, the folder make gio-wasm made, when --serve does not carry the build")
	handsEach   = fs.Int("hands-each", 1, "hands: how many controls of each kind to try, 0 for all")
	handsOnly   = fs.String("hands-only", "", "hands: only controls whose id has this in it")
	handsMoves  = fs.String("hands-moves", "", "hands: only movements whose name has one of these in it, with commas between")
	handsModel  = fs.String("hands-model", "lorenz", "hands: the model whose knobs are in the bank")
	handsPart   = fs.String("hands-part", "1/1", "hands: which part of the controls to try, K/N")
	handsSize   = fs.String("hands-size", "1920x1080", "hands: the window's size, which the panel's follows")
	handsKnown  = fs.String("hands-known", "pkg/uitool/testdata/hands.tsv", "hands: the differences known and why")
	handsOut    = fs.String("hands-out", "", "hands: write every result to this file")
	handsPics   = fs.String("hands-pictures", "", "hands: a picture of the cell on both after each movement, in this directory")
)

// handSets are what both racks start on: nothing that turns by itself.
func handSets() []string {
	return append(slices.Clone(paritySets), "mode-select="+*handsModel, "sect-sw=1")
}

// handOfModel says that s is one of the model's own knobs or of its section's,
// which the panel has only with the model on.
func handOfModel(s handSpot) bool {
	id := s.watch[0]
	return strings.HasPrefix(id, *handsModel+"-") || strings.HasPrefix(id, "sect-") && id != "sect-sw"
}

// handStep is one thing a hand does, at x, y from the knob's middle.
type handStep struct {
	kind string // down, move, up, wheel, slide, key
	part string // the part it is on, "" for the movement's
	x, y float64
	n    int    // wheel: notches, up above zero; slide: a touchpad's events
	key  string // key: up, down, left, right
	mods int    // handShift, handCtrl
	wait time.Duration
}

const (
	handShift = 1 << iota
	handCtrl
	handRight // not a key: the right button in the left one's place
)

// handMove is a movement on one part of a control's cell.
type handMove struct {
	name  string
	part  string // knob, fine, stepknob, rst, steprst, readout, set0..
	from  string // where the control stands before it: mid, low, high
	steps func(r float64) []handStep
	// loose is how far apart, as a share of what the movement did, the two may
	// be: a drag's pixels are not quite the same ones.
	loose float64
}

// handAt is the point at deg clockwise from the top, r out.
func handAt(deg, r float64) (x, y float64) {
	s, c := math.Sincos(deg * math.Pi / 180)
	return r * s, -r * c
}

// handArc presses at from and goes round to to, by degrees a step.
func handArc(from, to, by float64, wait time.Duration, mods int) func(float64) []handStep {
	return func(r float64) []handStep {
		x, y := handAt(from, r)
		out := []handStep{{kind: "down", x: x, y: y, mods: mods}}
		n := int(math.Round(math.Abs(to-from) / by))
		for i := 1; i <= n; i++ {
			x, y = handAt(from+(to-from)*float64(i)/float64(n), r)
			out = append(out, handStep{kind: "move", x: x, y: y, mods: mods, wait: wait})
		}
		return append(out, handStep{kind: "up", x: x, y: y, mods: mods})
	}
}

// handLine presses on the knob and goes straight past its middle, on the side of
// deg, from from to to degrees as the middle sees it. It goes round at one
// speed, as an encoder's step grows with the speed.
func handLine(deg, from, to float64) func(float64) []handStep {
	const off = 0.67 // of the radius: the press at 52.5 degrees is on the knob yet
	return func(r float64) []handStep {
		at := func(a float64) (x, y float64) { return handAt(deg+a, off*r/math.Cos(a*math.Pi/180)) }
		x, y := at(from)
		out := []handStep{{kind: "down", x: x, y: y}}
		n := int(math.Round(math.Abs(to-from) / 4))
		for i := 1; i <= n; i++ {
			x, y = at(from + (to-from)*float64(i)/float64(n))
			out = append(out, handStep{kind: "move", x: x, y: y, wait: handSlow})
		}
		return append(out, handStep{kind: "up", x: x, y: y})
	}
}

// handThere is a drag out and back in one hold.
func handThere(out, back func(float64) []handStep) func(float64) []handStep {
	return func(r float64) []handStep {
		a, b := out(r), back(r)
		return append(a[:len(a)-1], b[1:]...)
	}
}

func handSteps(ss ...handStep) func(float64) []handStep {
	return func(r float64) []handStep {
		out := make([]handStep, len(ss))
		for i, s := range ss {
			s.x, s.y = s.x*r, s.y*r
			out[i] = s
		}
		return out
	}
}

func handWheel(notches, mods int) func(float64) []handStep {
	x, y := handAt(40, 1)
	return handSteps(handStep{kind: "wheel", x: x, y: y, n: notches, mods: mods})
}

func handKey(key string) func(float64) []handStep {
	x, y := handAt(40, 1)
	return handFromOff(handStep{kind: "move", x: x, y: y}, handStep{kind: "key", x: x, y: y, key: key})
}

// handFromOff brings the pointer from outside the knob.
func handFromOff(ss ...handStep) func(float64) []handStep {
	return handSteps(append([]handStep{{kind: "move", y: -2}}, ss...)...)
}

func handClick(mods, times int) func(float64) []handStep {
	x, y := handAt(40, 1)
	var ss []handStep
	for range times {
		ss = append(ss, handStep{kind: "down", x: x, y: y, mods: mods}, handStep{kind: "up", x: x, y: y, mods: mods, wait: 40 * time.Millisecond})
	}
	return handSteps(ss...)
}

func handThen(ps ...func(float64) []handStep) func(float64) []handStep {
	return func(r float64) []handStep {
		var out []handStep
		for _, p := range ps {
			out = append(out, p(r)...)
		}
		return out
	}
}

const (
	// handSlow is a detent of an encoder every third of a second, at 4 degrees a
	// move: two within 150 ms step it further (pkg/encoder), and a window that is
	// slow to draw brings moves together.
	handSlow = 90 * time.Millisecond
	handFast = 6 * time.Millisecond
	// handQuick is what the slow drags of a knob with no detents are shortened by.
	handQuick = 5
)

// handMoves are the movements tried on every control that has the part. A turn
// ends well off an encoder's detents, at 7.5 degrees and each 15 after, and off
// most selectors', as a pixel is two degrees on a small knob.
var handMoves = []handMove{
	{"round slowly, clockwise", "knob", "mid", handArc(-60, 45, 4, handSlow, 0), 0.05},
	{"round slowly, counterclockwise", "knob", "mid", handArc(60, -45, 4, handSlow, 0), 0.05},
	// Only the way of it: how far an encoder goes then hangs on when the moves come.
	{"round fast", "knob", "mid", handArc(-100, 200, 25, handFast, 0), 0.95},
	{"round in one jump", "knob", "mid", handArc(0, 105, 105, 0, 0), 0.05},
	{"round with Shift", "knob", "mid", handArc(-60, 45, 4, handSlow, handShift), 0.05},
	{"round with the right button", "knob", "mid", handArc(-60, 45, 8, handFast, handRight), 0},
	{"across to the right, above the middle", "knob", "mid", handLine(0, -52.5, 52.5), 0.06},
	{"across to the left, above the middle", "knob", "mid", handLine(0, 52.5, -52.5), 0.06},
	{"straight up, right of the middle", "knob", "mid", handLine(90, 52.5, -52.5), 0.06},
	{"straight down, right of the middle", "knob", "mid", handLine(90, -52.5, 52.5), 0.06},
	{"far off the knob and back", "knob", "mid", handThere(handLine(0, -45, 70), handLine(0, 70, 25)), 0.06},
	{"begun beside the knob", "knob", "mid", func(r float64) []handStep {
		return handArc(-30, 60, 10, handSlow, 0)(1.6 * r)
	}, 0},
	{"two short turns, let go between", "knob", "mid", handThen(handArc(10, 25, 3, handSlow, 0), handArc(25, 40, 3, handSlow, 0)), 0.05},
	{"past the top and back", "knob", "high", handThen(handArc(0, 105, 4, handSlow, 0), handArc(105, 60, 4, handSlow, 0)), 0.05},
	{"past the top and back in one drag", "knob", "high", handThere(handArc(0, 105, 4, handSlow, 0), handArc(105, 60, 4, handSlow, 0)), 0.05},
	{"past the bottom and back in one drag", "knob", "low", handThere(handArc(0, -105, 4, handSlow, 0), handArc(-105, -60, 4, handSlow, 0)), 0.05},
	{"round slowly on the fine cap", "fine", "mid", handArc(-60, 60, 4, handSlow, 0), 0.06},
	{"one notch up", "knob", "mid", handWheel(1, 0), 0},
	{"one notch down", "knob", "mid", handWheel(-1, 0), 0},
	{"five notches up", "knob", "mid", handWheel(5, 0), 0},
	{"one notch up on the fine cap", "fine", "mid", handWheel(1, 0), 0},
	{"three notches down on the fine cap", "fine", "mid", handWheel(-3, 0), 0},
	{"a fine notch, then a notch", "fine", "mid", func(float64) []handStep {
		return []handStep{{kind: "wheel", n: 1}, {kind: "wheel", part: "knob", n: 1}}
	}, 0},
	{"notches past the top, and one down", "knob", "high", handThen(handWheel(5, 0), handWheel(-1, 0)), 0},
	{"notches past the bottom, and one up", "knob", "low", handThen(handWheel(-5, 0), handWheel(1, 0)), 0},
	{"a notch up with Shift", "knob", "mid", handWheel(1, handShift), 0},
	{"a notch down with Shift", "knob", "mid", handWheel(-1, handShift), 0},
	{"a touchpad's twelve small events up", "knob", "mid", handSteps(handStep{kind: "slide", x: 0.6, y: -0.7, n: 12}), 0},
	{"a touchpad's fifty small events up", "knob", "mid", handSteps(handStep{kind: "slide", x: 0.6, y: -0.7, n: 50}), 0},
	{"arrow up", "knob", "mid", handKey("up"), 0},
	{"arrow right", "knob", "mid", handKey("right"), 0},
	{"arrow down", "knob", "mid", handKey("down"), 0},
	{"arrow left", "knob", "mid", handKey("left"), 0},
	{"arrow up on the fine cap", "fine", "mid", handFromOff(handStep{kind: "move"}, handStep{kind: "key", key: "up"}), 0},
	{"arrow up, come to the knob over its fine cap", "fine", "mid", handThen(handFromOff(handStep{kind: "move"}), func(float64) []handStep {
		return []handStep{{kind: "move", part: "knob"}, {kind: "key", part: "knob", key: "up"}}
	}), 0},
	{"a click", "knob", "mid", handClick(0, 1), 0},
	{"a double-click", "knob", "mid", handClick(0, 2), 0},
	{"a click with Ctrl", "knob", "mid", handClick(handCtrl, 1), 0},
	{"a notch up on the readout", "readout", "mid", handSteps(handStep{kind: "wheel", n: 1}), 0},
	{"a click on the readout", "readout", "mid", handSteps(handStep{kind: "down"}, handStep{kind: "up"}), 0},
	{"its first button", "set0", "mid", handSteps(handStep{kind: "down"}, handStep{kind: "up"}), 0},
	{"its second button", "set1", "mid", handSteps(handStep{kind: "down"}, handStep{kind: "up"}), 0},
	{"its third button", "set2", "mid", handSteps(handStep{kind: "down"}, handStep{kind: "up"}), 0},
	{"a click on a name round it", "label", "high", handSteps(handStep{kind: "down"}, handStep{kind: "up"}), 0},
	{"its reset", "rst", "high", handSteps(handStep{kind: "down"}, handStep{kind: "up"}), 0},
	{"the step knob a notch up, and a notch", "stepknob", "mid", func(float64) []handStep {
		return []handStep{{kind: "wheel", n: 1}, {kind: "wheel", part: "knob", n: 1}, {kind: "wheel", n: -1}}
	}, 0},
	{"the step knob dragged down, and two notches", "stepknob", "mid", func(float64) []handStep {
		out := []handStep{{kind: "down"}}
		for i := 1; i <= 14; i++ {
			out = append(out, handStep{kind: "move", y: float64(i), wait: 10 * time.Millisecond})
		}
		return append(out, handStep{kind: "up", y: 14}, handStep{kind: "wheel", part: "knob", n: 2}, handStep{kind: "down", part: "steprst"}, handStep{kind: "up", part: "steprst"})
	}, 0},
	{"a click on the switch", "switch", "", handSteps(handStep{kind: "down"}, handStep{kind: "up"}), 0},
	{"a notch down on the switch", "switch", "", handSteps(handStep{kind: "wheel", n: -1}), 0},
	// The last, because it zooms the panel, and out again.
	{"a notch up with Ctrl, and one down", "knob", "mid", handThen(handWheel(1, handCtrl), handWheel(-1, handCtrl)), 0},
}

// handBody is a round part: its middle and radius, and the ring of it that is
// not under a smaller one.
type handBody struct{ x, y, r, grab float64 }

// handSpot is a control's knob, or a switch, on the panel.
type handSpot struct {
	name  string   // the control, and which of the cell's knobs where it has more
	watch []string // the controls of the cell
	box   [4]float64
	kind  string
	parts map[string]handBody
	// detents says that a dial of it may be an encoder, whose step grows with
	// the speed of the hand.
	detents bool
}

// handRig is one of the two racks under the same hand.
type handRig interface {
	// place scrolls spot into view and says where its cell is in the window.
	place(s *handSpot) (rackcanvas.ProbePlace, error)
	// values are what all the controls stand at.
	values() (map[string]string, error)
	// looks is what spot's cell shows of its value (rackpic.Picture.Looks).
	looks(s *handSpot) string
	set(id, value string)
	// do makes one step at x, y of the window.
	do(s handStep, x, y float64)
	// settle waits until everything done has been taken, and says whether a
	// list has come up, which it closes.
	settle() (list bool, err error)
	screen() (image.Image, error)
	// whole says that the pointer lands on whole pixels only.
	whole() bool
}

// handDone is what a movement did to a rack.
type handDone struct {
	from  map[string]string // what every control stood at before it
	moved map[string]string // and those it moved, after
	list  bool
	fault string
	looks string // what its cell showed then (rackpic.Picture.Looks)
}

// at is what control id stood at after the movement.
func (d *handDone) at(id string) string {
	if v, ok := d.moved[id]; ok {
		return v
	}
	return d.from[id]
}

// handTrack is a movement's steps in the pixels of one spot, each from the
// middle of the part it is on.
type handTrack struct {
	steps []handStep
	parts []handBody
}

// handTrackOf is m on s, on whole pixels where the window has no others.
func handTrackOf(s *handSpot, m *handMove, cell rackcanvas.ProbePlace, whole bool) (t handTrack) {
	for _, step := range m.steps(s.parts[m.part].grab * cell.Scale) {
		on, ok := s.parts[cmp.Or(step.part, m.part)]
		if !ok {
			return handTrack{} // the cell has not all of its parts
		}
		if step.part != "" && step.x == 0 && step.y == 0 {
			step.x, step.y = handAt(40, on.grab*cell.Scale)
		}
		if !s.detents && step.wait == handSlow {
			step.wait /= handQuick
		}
		if whole {
			x, y := s.at(on, cell)
			step.x, step.y = math.Round(x+step.x)-x, math.Round(y+step.y)-y
		}
		t.steps, t.parts = append(t.steps, step), append(t.parts, on)
	}
	return t
}

// at is the middle of part b in the window that has s's cell at cell.
func (s *handSpot) at(b handBody, cell rackcanvas.ProbePlace) (x, y float64) {
	return cell.X + (b.x-s.box[0])*cell.Scale, cell.Y + (b.y-s.box[1])*cell.Scale
}

// handReady puts s's controls where they start and brings the cell into view.
func handReady(g handRig, s *handSpot, start map[string]string) (cell rackcanvas.ProbePlace, from map[string]string, err error) {
	if cell, err = g.place(s); err != nil {
		return cell, nil, err
	}
	if from, err = g.values(); err != nil {
		return cell, nil, err
	}
	still := true
	for id, v := range start {
		if from[id] != v {
			g.set(id, v)
			still = false
		}
	}
	if !still {
		from, err = g.values()
	}
	return cell, from, err
}

// handRun does t on s and says what it moved, and puts that back.
func handRun(g handRig, s *handSpot, t handTrack, cell rackcanvas.ProbePlace, from map[string]string, picture string) handDone {
	done := handDone{from: from, moved: map[string]string{}}
	due := time.Now()
	for i, step := range t.steps {
		// By the clock, so that a rack slow to answer is not turned slower.
		if due = due.Add(step.wait); time.Now().After(due) {
			due = time.Now()
		}
		time.Sleep(time.Until(due))
		x, y := s.at(t.parts[i], cell)
		g.do(step, x+step.x, y+step.y)
	}
	if picture != "" {
		time.Sleep(700 * time.Millisecond) // for a window that is slow to draw
		handPicture(g, s, cell, picture)
	}
	list, err := g.settle()
	after := map[string]string{}
	if err == nil {
		after, err = g.values()
	}
	if err != nil {
		done.fault = err.Error()
	}
	done.list, done.looks = list, g.looks(s)
	for id, v := range after {
		if v != from[id] && !handRestless[id] && !strings.HasPrefix(id, "view-angle-") { // the model may still turn to its pose
			done.moved[id] = v
		}
	}
	for id := range done.moved {
		g.set(id, from[id])
	}
	return done
}

func handFileRune(r rune) rune {
	if unicode.IsLetter(r) || unicode.IsDigit(r) {
		return r
	}
	return '-'
}

// handPicture saves s's cell in g and as much below it, where a list drops.
func handPicture(g handRig, s *handSpot, cell rackcanvas.ProbePlace, path string) {
	m, err := g.screen()
	if err != nil {
		fmt.Fprintln(os.Stderr, "hands:", err)
		return
	}
	w, h := s.box[2]*cell.Scale, s.box[3]*cell.Scale
	at := image.Rect(int(cell.X-w), int(cell.Y-h/4), int(cell.X+2*w), int(cell.Y+2*h)).Intersect(m.Bounds())
	out := image.NewRGBA(image.Rect(0, 0, at.Dx(), at.Dy()))
	draw.Draw(out, out.Bounds(), m, at.Min, draw.Src)
	savePNG(path, out)
}

// handTry does m on s in the window and on the page, side by side where the two
// do not share a browser, whose hidden tab stands still.
func handTry(page, window handRig, s *handSpot, m *handMove, start map[string]string, together bool) (p, w handDone, tried bool) {
	wAt, wFrom, err := handReady(window, s, start)
	if err != nil {
		return p, handDone{fault: err.Error()}, true
	}
	t := handTrackOf(s, m, wAt, window.whole())
	if len(t.steps) == 0 {
		return p, w, false
	}
	picture := func(side string) string {
		if *handsPics == "" {
			return ""
		}
		return filepath.Join(*handsPics, strings.Map(handFileRune, s.name+"-"+m.name)+"-"+side+".png")
	}
	var both sync.WaitGroup
	onPage := func() {
		pAt, pFrom, err := handReady(page, s, start)
		if err != nil {
			p.fault = err.Error()
			return
		}
		p = handRun(page, s, t, pAt, pFrom, picture("page"))
	}
	if together {
		both.Go(onPage)
	}
	w = handRun(window, s, t, wAt, wFrom, picture("window"))
	both.Wait()
	if !together {
		onPage()
	}
	return p, w, true
}

// handLent are the small knobs that borrow the display of the large one while a
// hand is on them, on the page alone (lendReadout). Their values are compared.
var handLent = regexp.MustCompile(`^(scope\d*-intens|gen-\w+-env)#[23]$`)

// handRestless are the controls that move with no hand on them. The Effects
// module's switch, which is on no panel, says what was last turned on.
var handRestless = map[string]bool{attractor.EffectsSwitch: true}

// handRestlessFind waits and notes them.
func handRestlessFind(g handRig) error {
	was, err := g.values()
	if err != nil {
		return err
	}
	time.Sleep(3 * time.Second)
	now, err := g.values()
	for id, v := range now {
		if was[id] != v {
			handRestless[id] = true
		}
	}
	return err
}

// handSpots are the knobs and switches of pic, whose controls are ctls.
func handSpots(pic *rackpic.Picture, ctls map[string]racktui.Control) []handSpot {
	cells := map[[4]float64][]string{}
	for id, b := range pic.Ctls {
		if _, ok := ctls[id]; ok {
			cells[b] = append(cells[b], id)
		}
	}
	var out []handSpot
	for box, ids := range cells {
		slices.Sort(ids)
		s := handSpot{box: box, watch: ids}
		var knobs []handBody
		s.parts, knobs = handCellParts(pic, box, handNames(ids, ctls))
		if ctls[ids[0]].IsSelect {
			// Dark there: the wheel over them moves the page.
			delete(s.parts, "stepknob")
			delete(s.parts, "steprst")
		}
		if len(knobs) == 0 {
			if c := ctls[ids[0]]; len(ids) == 1 && c.IsSwitch {
				s.name, s.kind = ids[0], "switch"
				s.parts["switch"] = handBody{x: box[0] + box[2]/2, y: box[1] + box[3]/2, r: min(box[2], box[3]) / 2}
				out = append(out, s)
			}
			continue
		}
		for i := range knobs {
			one := s
			one.parts = handPartsOf(s.parts, knobs, i)
			one.name = ids[0]
			if len(ids) > 1 || len(knobs) > 1 {
				one.name = fmt.Sprintf("%s#%d", ids[0], i+1)
			}
			if axis, turns := strings.CutPrefix(ids[0], "rotation-controls-"); turns {
				one.watch = append(slices.Clone(ids), "view-angle-"+axis) // the outer knob's, which the ↺ puts back too
			}
			one.kind = handKind(ids, ctls, pic, box, len(knobs), i)
			one.detents = slices.ContainsFunc(ids, func(id string) bool { c := ctls[id]; return !c.IsSelect && c.PUnit }) || strings.Contains(one.kind, "ring ")
			out = append(out, one)
		}
	}
	slices.SortFunc(out, func(a, b handSpot) int { return cmp.Compare(a.name, b.name) })
	return out
}

// handNames are the names of the settings of ids' control, if it is but one.
func handNames(ids []string, ctls map[string]racktui.Control) []string {
	if len(ids) != 1 {
		return nil
	}
	s := attractor.SettingOf(ids[0])
	return slices.Concat(ctls[ids[0]].Labels, s.Short)
}

// handCellParts are the parts in box, and of them its knobs, the largest first.
// names are what can be printed round one.
func handCellParts(pic *rackpic.Picture, box [4]float64, names []string) (parts map[string]handBody, knobs []handBody) {
	parts = map[string]handBody{}
	var sets []handBody
	for _, it := range pic.Items {
		if it == nil {
			continue
		}
		b := handBody{x: it.X + it.W/2, y: it.Y + it.H/2, r: it.W / 2}
		if b.x < box[0] || b.x > box[0]+box[2] || b.y < box[1] || b.y > box[1]+box[3] {
			continue
		}
		word, _, _ := strings.Cut(it.Mark, " ")
		display := it.FontFace == "dmd" || it.FontFace == "dseg"
		switch {
		case word == "fine" || word == "stepknob" || word == "rst" || word == "steprst":
			parts[word] = b
		case word == "set":
			sets = append(sets, b)
		case it.Round != 0 && it.Fill != nil && it.W >= 12 && !it.Pointer() && word != "finenone":
			knobs = append(knobs, b)
		case display && it.Vertical == 0 && word == "" && parts["readout"].r == 0:
			parts["readout"] = b
		case !display && it.Text != "" && parts["label"].r == 0 && slices.ContainsFunc(names, func(n string) bool { return strings.EqualFold(n, strings.TrimSpace(it.Text)) }):
			parts["label"] = b
		}
	}
	slices.SortFunc(sets, func(a, b handBody) int { return cmp.Compare(a.x*10+a.y, b.x*10+b.y) })
	for i, b := range sets {
		parts["set"+strconv.Itoa(i)] = b
	}
	slices.SortFunc(knobs, func(a, b handBody) int { return cmp.Compare(b.r, a.r) })
	return parts, knobs
}

// handPartsOf are a cell's parts for the one of its knobs at i. knobs are the
// largest first, and those after it can lie on top of it.
func handPartsOf(cell map[string]handBody, knobs []handBody, i int) map[string]handBody {
	k, out := knobs[i], maps.Clone(cell)
	in := 0.0 // the radius of what lies over its middle
	for _, o := range append(slices.Clone(knobs[i+1:]), cell["fine"]) {
		if o.r > 0 && math.Hypot(o.x-k.x, o.y-k.y) < 2 {
			in = max(in, o.r)
		}
	}
	k.grab = in + (k.r-in)*0.6
	out["knob"] = k
	if f, ok := out["fine"]; ok {
		if math.Hypot(f.x-k.x, f.y-k.y) > 2 {
			delete(out, "fine")
		} else {
			f.grab = f.r * 0.7
			out["fine"] = f
		}
	}
	return out
}

// handKind is what sort of control a spot is: one of each is tried.
func handKind(ids []string, ctls map[string]racktui.Control, pic *rackpic.Picture, box [4]float64, knobs, at int) string {
	c := ctls[ids[0]]
	k := []string{"dial"}
	switch {
	case c.IsSelect:
		k[0] = "selector"
		if attractor.SettingOf(c.ID).Names != nil {
			k[0] = "setting"
		}
		if len(c.Options) <= 2 {
			k[0] += " of two"
		}
	case c.IsSwitch:
		k[0] = "switch knob"
	}
	if c.PUnit {
		k = append(k, "P-unit")
	}
	if len(ids) > 1 || knobs > 1 {
		k = append(k, fmt.Sprintf("%d controls, knob %d of %d", len(ids), at+1, knobs))
	}
	if ring := handRing(pic, box); ring != "" {
		k = append(k, "ring "+ring)
	}
	if strings.HasPrefix(c.ID, "ck-") {
		k = append(k, "color")
	}
	if handOwnKind[c.ID] {
		k = append(k, c.ID)
	}
	return strings.Join(k, ", ")
}

// handRing is the kind of LED ring in box (attractor.RingSpec), or "".
func handRing(pic *rackpic.Picture, box [4]float64) string {
	for _, it := range pic.Items {
		if it == nil || !strings.HasPrefix(it.Mark, "ring ") || it.X < box[0] || it.X > box[0]+box[2] || it.Y < box[1] || it.Y > box[1]+box[3] {
			continue
		}
		if f := strings.Fields(it.Mark); len(f) > 2 {
			return f[2]
		}
	}
	return ""
}

// handOwnKind are controls with a movement of their own: a whole turn, a bent
// travel, an OFF under the range.
var handOwnKind = map[string]bool{"pan-x": true, "syn-atk": true, "trail-slider": true, "scope-illum": true}

// handLeave are controls not tried: they change the panel itself, or the model
// whose knobs are in the bank, or leave the page.
func handLeave(id string) bool {
	for _, p := range []string{"bay-visual", "power-sw", "mode-select", "ui-scale", "ui-size", "knob-style", "desk-", "looks-", "rec-", "scope-game", "term-"} {
		if strings.HasPrefix(id, p) {
			return true
		}
	}
	return false
}

// handStart is where the controls of a cell stand before a movement.
func handStart(s *handSpot, ctls map[string]racktui.Control, from string) map[string]string {
	out := map[string]string{}
	for _, id := range s.watch {
		c := ctls[id]
		share := map[string]float64{"low": 0, "mid": 0.4, "high": 1}[from]
		switch {
		case c.IsText:
		case c.IsSwitch || strings.HasPrefix(id, "rotation-controls-"): // or the angle runs on
			out[id] = "0"
		case c.IsSelect:
			if n := len(c.Options); n > 0 {
				out[id] = c.Options[int(math.Round(share*float64(n-1)))]
			}
		case c.Max > c.Min:
			v := c.Min + share*(c.Max-c.Min)
			if c.Step > 0 {
				n := math.Round((v - c.Min) / c.Step)
				if share == 1 {
					n = max(0, n-2) // two steps short of the end
				} else if share == 0 {
					n = min(n+2, math.Floor((c.Max-c.Min)/c.Step))
				}
				v = c.Min + n*c.Step
			}
			out[id] = strconv.FormatFloat(v, 'g', 10, 64)
		}
	}
	return out
}

// handSame reports whether a control was left at the same place by both, given
// where it started and how loose the movement is.
func handSame(c *racktui.Control, start, page, window string, loose float64) bool {
	if page == window {
		return true
	}
	if c.IsSelect || c.IsSwitch || c.IsText {
		return false
	}
	a, errA := strconv.ParseFloat(page, 64)
	b, errB := strconv.ParseFloat(window, 64)
	from, _ := strconv.ParseFloat(start, 64) //nolint:errcheck // zero is a start too
	if errA != nil || errB != nil {
		return false
	}
	if strings.HasPrefix(c.ID, "view-angle-") {
		off := math.Abs(a - b)
		return min(off, 360-off) <= 4 // the way back over 0 is short
	}
	near := 1e-6 * max(math.Abs(a), math.Abs(b), 1e-3*(c.Max-c.Min))
	if loose > 0 {
		near = max(near, loose*max(math.Abs(a-from), math.Abs(b-from)), 0.006*(c.Max-c.Min))
		if c.PUnit {
			near = max(near, 1.01*c.Step)
		}
	}
	return math.Abs(a-b) <= near
}

// handKnown is a difference the list names: the control's kind or id, the
// movement, and why.
type handKnown struct {
	control, move, why string
	seen               int
}

func handKnownRead(path string) ([]handKnown, error) {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // read only
	var out []handKnown
	for sc := bufio.NewScanner(f); sc.Scan(); {
		line := sc.Text()
		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}
		t := strings.SplitN(line, "\t", 3)
		if len(t) != 3 {
			return nil, fmt.Errorf("%s: %q is not a control, a movement and why, with tabs between", path, line)
		}
		out = append(out, handKnown{control: t[0], move: t[1], why: t[2]})
	}
	return out, nil
}

func (k *handKnown) is(s *handSpot, m *handMove) bool {
	return (k.control == "*" || strings.Contains(s.kind, k.control) || strings.HasPrefix(s.name, k.control)) &&
		(k.move == "*" || strings.Contains(m.name, k.move))
}

// handPrepare sets the browser up as the page's reference is captured.
func handPrepare() {
	parityPrepare()
	browserLook.query = "?panelgl=off#globe"
	browserLook.angle = *parityAngle
	if _, err := fmt.Sscanf(*handsSize, "%dx%d", &handW, &handH); err != nil {
		fail("hands: --hands-size: %v", err)
	}
	browserLook.window = fmt.Sprintf("%d,%d", handW, handH)
	if *handsWindow == "web" && *handsPage != "" {
		serveFlags = append(serveFlags, "--gio-page", *handsPage)
	}
}

// handW and handH are the window's size, on both.
var handW, handH = parityW, parityH

func runHands() {
	known, err := handKnownRead(*handsKnown)
	if err != nil {
		fail("hands: %v", err)
	}
	page, err := handPageOpen()
	if err != nil {
		fail("hands: the page: %v", err)
	}
	ctls := page.controls
	spots := handSpots(page.pic, ctls)
	spots = handChoose(spots)
	fmt.Printf("hands: %d controls\n", len(spots))
	moves := slices.DeleteFunc(slices.Clone(handMoves), func(m handMove) bool {
		return !slices.ContainsFunc(strings.Split(*handsMoves, ","), func(part string) bool { return strings.Contains(m.name, part) })
	})
	var window handRig
	if *handsWindow == "web" {
		window, err = handWebOpen()
	} else {
		window, err = handNativeOpen(cmp.Or(*parityNative, *serveBin))
	}
	if err != nil {
		fail("hands: the window: %v", err)
	}
	for _, g := range []handRig{page, window} {
		if err := handRestlessFind(g); err != nil {
			fail("hands: %v", err)
		}
	}
	began := time.Now()
	var log strings.Builder
	tried, failed, expected := 0, 0, 0
	// The model's knobs come first, and then no model is drawn: that takes most
	// of the time the hands need.
	rest := slices.DeleteFunc(slices.Clone(spots), handOfModel)
	spots = append(slices.DeleteFunc(spots, func(s handSpot) bool { return !handOfModel(s) }), rest...)
	for i := range spots {
		s := &spots[i]
		bad := 0
		if i == len(spots)-len(rest) {
			page.set(controlspec.ModelOnID, "0")
			window.set(controlspec.ModelOnID, "0")
		}
		for j := range moves {
			m := &moves[j]
			if _, ok := s.parts[m.part]; !ok || strings.HasPrefix(m.name, "a touchpad") && *handsWindow != "web" {
				continue
			}
			start := handStart(s, ctls, m.from)
			done, same, says := false, false, []string(nil)
			for range handTimes(s, m, known) {
				p, w, ran := handTry(page, window, s, m, start, *handsWindow != "web")
				if done = ran; !done {
					break
				}
				if handLent.MatchString(s.name) {
					p.looks, w.looks = "", ""
				}
				if same, says = handCompared(p, w, ctls, m); same {
					break
				}
			}
			if !done {
				continue
			}
			tried++
			word := "ok  "
			if !same {
				word = "FAIL"
				for n := range known {
					if known[n].is(s, m) {
						word = "note"
						known[n].seen++
						expected++
						break
					}
				}
			}
			line := fmt.Sprintf("%s\t%s\t%s\t%s\t%s", word, s.name, s.kind, m.name, strings.Join(says, "; "))
			log.WriteString(line + "\n")
			if word == "FAIL" {
				fmt.Println(line)
				failed++
				bad++
				if strings.Contains(line, rackcanvas.ProbeNotShown) {
					break // the window has no such control, and once says it
				}
			}
		}
		if bad == 0 {
			fmt.Println("ok  ", s.name, "("+s.kind+")")
		}
	}
	if *handsOut != "" {
		if err := os.WriteFile(*handsOut, []byte(log.String()), 0o600); err != nil {
			fail("hands: %v", err)
		}
	}
	fmt.Printf("hands: %d movements on %d controls in %s: %d differ, %d more are known\n", tried, len(spots), time.Since(began).Round(time.Second), failed, expected)
	if failed > 0 {
		exit(1)
	}
}

// handChoose keeps the first --hands-each of every kind, and of those this part.
func handChoose(spots []handSpot) []handSpot {
	var part, parts int
	if _, err := fmt.Sscanf(*handsPart, "%d/%d", &part, &parts); err != nil || parts < 1 || part < 1 || part > parts {
		fail("hands: --hands-part %q is not K/N", *handsPart)
	}
	// Of a kind, the ones whose cells have the most to put a hand on.
	slices.SortStableFunc(spots, func(a, b handSpot) int { return cmp.Compare(len(b.parts), len(a.parts)) })
	kinds := map[string]int{}
	var out []handSpot
	n := 0
	for _, s := range spots {
		if handLeave(s.name) || !strings.Contains(s.name, *handsOnly) {
			continue
		}
		kinds[s.kind]++
		if *handsEach > 0 && kinds[s.kind] > *handsEach {
			continue
		}
		if n%parts == part-1 {
			out = append(out, s)
		}
		n++
	}
	return out
}

func handJSON(s string, v any) error {
	if err := json.Unmarshal([]byte(s), v); err != nil {
		return fmt.Errorf("%q: %w", s, err)
	}
	return nil
}

func handUnion(a, b map[string]string) map[string]bool {
	out := map[string]bool{}
	for id := range a {
		out[id] = true
	}
	for id := range b {
		out[id] = true
	}
	return out
}

// handTimes is how often m on s is tried before a difference counts. A window
// slow to draw takes moves in bunches, which an encoder reads as a flick: that
// does not come out the same again, where a real difference does.
func handTimes(s *handSpot, m *handMove, known []handKnown) int {
	if m.loose == 0 || slices.ContainsFunc(known, func(k handKnown) bool { return k.is(s, m) }) {
		return 1
	}
	return 3
}

// handCompared reports whether the page and the window ended the same, and says
// what moved.
func handCompared(p, w handDone, ctls map[string]racktui.Control, m *handMove) (same bool, says []string) {
	same = w.fault == "" && p.fault == "" && w.list == p.list
	for id := range handUnion(w.moved, p.moved) {
		if _, ok := p.from[id]; !ok {
			continue // a control of a model not on the panel
		}
		c := ctls[id]
		same = same && handSame(&c, p.from[id], p.at(id), w.at(id), m.loose)
		says = append(says, fmt.Sprintf("%s from %s to page %s, window %s", id, p.from[id], p.at(id), w.at(id)))
	}
	slices.Sort(says)
	if w.fault != "" || p.fault != "" {
		says = append(says, fmt.Sprintf("page %q, window %q", p.fault, w.fault))
	}
	if w.list || p.list {
		says = append(says, fmt.Sprintf("a list on the page %v, in the window %v", p.list, w.list))
	}
	pageLooks, windowLooks := p.looks, w.looks
	for id := range p.moved {
		if strings.HasPrefix(id, "rotation-controls-") { // the angle runs on, and is read a moment apart
			pageLooks, windowLooks = handAngle.ReplaceAllString(pageLooks, ""), handAngle.ReplaceAllString(windowLooks, "")
		}
	}
	if maps.Equal(p.moved, w.moved) && !handLooksSame(pageLooks, windowLooks) {
		same = false
		says = append(says, fmt.Sprintf("the page shows %s, the window %s", p.looks, w.looks))
	}
	return same, says
}

var handAngle = regexp.MustCompile(`\d+°`)

// handLooksSame compares displays and lamps, a number by its worth and an angle
// to a few degrees. The page leaves out the minus of a value below a range from 0.
func handLooksSame(page, window string) bool {
	word := func(looks string) []string {
		return strings.Fields(strings.NewReplacer("-", "", `"`, " ").Replace(looks))
	}
	return slices.EqualFunc(word(page), word(window), func(p, w string) bool {
		a, errA := strconv.ParseFloat(strings.TrimSuffix(p, "°"), 64)
		b, errB := strconv.ParseFloat(strings.TrimSuffix(w, "°"), 64)
		if p == w || errA != nil || errB != nil {
			return p == w
		}
		if strings.HasSuffix(p, "°") && strings.HasSuffix(w, "°") {
			off := math.Abs(a - b)
			return min(off, 360-off) <= 4.5
		}
		return a == b
	})
}
