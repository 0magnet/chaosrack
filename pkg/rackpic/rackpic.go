// Package rackpic is the rack's panel as a picture, for a front end that is
// not a browser.
//
// The terminal panel used to lay the rack out itself, from module widths and
// control counts, and draw its own idea of each control. However good that
// idea got, it was a second drawing of the panel, and every part the page
// grew — a lamp, a tick ring, a dial's printed positions — was a part the
// terminal had to be taught again. This takes the other road: the page says
// what is ON the panel, element by element, as boxes, discs, text and
// pointers in the panel's own pixels, and a front end paints that at a scale
// of its own. The two cannot disagree about where anything is, because only
// one of them decides.
//
// The page's half is collect.js, evaluated in the page by whichever Source
// is attached to it (in the page itself, or over a cable or a link). It reads
// the whole panel once, which is costly (about 0.3 s and 400 kB for the full
// rack), and after that only what a MutationObserver saw change, which is
// cheap enough to ask for four times a second.
package rackpic

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"strings"
	"sync"
)

// Script defines window.__rackpic in a page. It is a function, for a build that
// never asks for it to leave it out. Evaluating it again is harmless;
// evaluating a newer one replaces the older.
func Script() string {
	scriptOnce.Do(func() { scriptMade = strings.Replace(script, "__RACKPIC_VERSION__", version(script), 1) })
	return scriptMade
}

var (
	scriptOnce sync.Once
	scriptMade string
)

// PaintScript defines window.__rackpaint, a collector of its own for the
// page to draw its panel from (attractor panelcanvas_js.go): what Script's
// has less what is not drawn, and with each switch's state.
func PaintScript() string {
	return strings.NewReplacer("__RACKPIC_USE__", "paint", "window.__rackpic", "window.__rackpaint").Replace(Script())
}

//go:embed collect.js
var script string

func version(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:8])
}

// Calls into the script, as expressions evaluated in the page. Each returns
// a JSON string.
const (
	CallPicture = "window.__rackpic.picture()"
	callChanges = "window.__rackpic.changes(%d)"
	callWithin  = "window.__rackpic.within(%g, %g, %g, %g)"
	callAct     = "window.__rackpic.act(%d, %g, %g, %q, %g)"
)

// WithinCall is the expression asking for the picture's items in a box (x, y, w, h).
func WithinCall(b [4]float64) string { return fmt.Sprintf(callWithin, b[0], b[1], b[2], b[3]) }

// ChangesCall is the expression asking what changed since gen.
func ChangesCall(gen int) string { return fmt.Sprintf(callChanges, gen) }

// ActCall is the expression doing kind ("click" or "wheel") at x, y of the
// picture taken at gen; delta is the wheel's, in pixels, positive down.
func ActCall(gen int, x, y float64, kind string, delta float64) string {
	return fmt.Sprintf(callAct, gen, x, y, kind, delta)
}

// Item is what one element of the panel contributes: a box, filled or
// outlined, square or round; text; or a knob's pointer. Coordinates are the
// panel's own pixels at an interface scale of 1, from its top-left corner.
type Item struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
	// Fill is the background, 0xRRGGBB, absent for none.
	Fill *int `json:"b,omitempty"`
	// Border is a border of a color other than the fill.
	Border *int `json:"o,omitempty"`
	// Round is a box with fully rounded corners: a disc.
	Round int `json:"r,omitempty"`
	// Gradient is a background shaded from its first color at the top to
	// its second at the bottom, which Fill stands in for where it is not
	// drawn.
	Gradient []int `json:"g,omitempty"`
	// CornerRadius rounds the corners of a box that is not a disc.
	CornerRadius float64 `json:"rr,omitempty"`
	// BorderBottom is a rule along the bottom of a box with no other border.
	BorderBottom *int `json:"ob,omitempty"`
	// Highlight is a line a pixel high lit inside the box's top edge.
	Highlight *int `json:"hi,omitempty"`
	// Veil is a background too clear to stand for what is under it, laid over
	// that: its color and how opaque it is.
	Veil []float64 `json:"vl,omitempty"`
	// Path is a line in Ink over the box, as an SVG path has it (M, L, C, S and Q),
	// and PathBox how wide and high its drawing is and how wide the line.
	Path    string    `json:"pa,omitempty"`
	PathBox []float64 `json:"pb,omitempty"`
	// LetterPitch is from one letter to the next down a Vertical text, in the
	// panel's pixels.
	LetterPitch float64 `json:"lp,omitempty"`
	// Text, in Ink, aligned "" (left), "r" or "c"; Vertical stacks it one
	// letter under another, as the P-unit's legend is printed.
	Text     string `json:"t,omitempty"`
	Ink      *int   `json:"f,omitempty"`
	Align    string `json:"al,omitempty"`
	Vertical int    `json:"v,omitempty"`
	// PadLeft is the room the page leaves before a left-aligned text, in
	// the panel's pixels, as a module's name sits in from its plate.
	PadLeft float64 `json:"pl,omitempty"`
	// PadRight is the room the page leaves after a right-aligned text, its
	// padding and border, in the picture's pixels.
	PadRight float64 `json:"pr,omitempty"`
	// FontFace is what the text is printed in: "dseg" (the LEDs' seven
	// segments), "chakra" (Chakra Petch), "b612" (B612 Mono), "dmd" (a
	// dot-matrix display's dots), or "" for the browser's own. FontSize is
	// its size and LetterSpacing the space after each letter, in the
	// panel's pixels; FontBold marks a weight of 600 or more, and TextGlow
	// the color of a glow round the letters.
	FontFace      string  `json:"ff,omitempty"`
	FontSize      float64 `json:"fs,omitempty"`
	FontBold      int     `json:"fw,omitempty"`
	LetterSpacing float64 `json:"ls,omitempty"`
	TextGlow      *int    `json:"tg,omitempty"`
	// TextStroke is the width of an outline round the letters in the panel's
	// pixels, as -webkit-text-stroke, which thickens them.
	TextStroke float64 `json:"tk,omitempty"`
	// DotPitch is a dot-matrix display's dot pitch in the panel's pixels,
	// and DotChars how many characters it holds, lit or not.
	DotPitch float64 `json:"dp,omitempty"`
	DotChars int     `json:"dn,omitempty"`
	// Ticks are marks round a dial: [period, width, color] each, a mark
	// every period degrees clockwise from straight up, running in from the
	// rim to Inner of the radius.
	Ticks [][3]float64 `json:"k,omitempty"`
	Inner float64      `json:"ki,omitempty"`
	// Canvas marks a canvas: its pixels are asked for separately
	// (CanvasesCall), at the size the front end draws it.
	Canvas int `json:"cv,omitempty"`
	// Angle marks a knob's pointer, in degrees clockwise from straight up.
	// The box is the knob's; Fill is the pointer's color, not a fill.
	Angle *float64 `json:"a,omitempty"`
	// TextTurn turns the text about the box's middle, in degrees clockwise:
	// a letter on a knob's cap, which turns with its pointer.
	TextTurn *float64 `json:"tt,omitempty"`
	// Turn turns the box about its middle, in degrees clockwise, as a dial's
	// tick is turned round the dial (CSS rotate).
	Turn float64 `json:"tn,omitempty"`
	// Mark names a part a rack without a page lights and presses itself,
	// which no control's box describes: "pad C R" is the Matrix's pad of
	// step C and row R (rows past the pitches are the drum lanes), "tab P"
	// the rhythm tab of preset P, "beat" a beat lamp, "clear" the Matrix's
	// Clear, "led ID" a model readout's display, "mro" the rest of its
	// readout line, and "btn ID" the ↻ beside a readout that measures again.
	Mark string `json:"m,omitempty"`
	// Place is where in the page's order the item is painted, in a PaintScript
	// picture, for one put in later among others; 0 is at its index.
	Place float64 `json:"z,omitempty"`
	// Title is the element's title, the tooltip the page shows over it.
	Title string `json:"ti,omitempty"`
	// Opacity is how opaque the page draws the item when it is less than
	// whole, as a model switch the model has no use for (panel.css .modsw-off); 0 is whole.
	Opacity float64 `json:"op,omitempty"`
	// Conic is a color dial drawn as a ring (panel.css .ck-hue, .ck-level):
	// where it starts in degrees, then each stop's color (-1 clear) and degrees.
	Conic []float64 `json:"cg,omitempty"`
	// RingIn and RingOut are the ring's inner and outer edge, shares of the
	// item's radius.
	RingIn  float64 `json:"ri,omitempty"`
	RingOut float64 `json:"ro,omitempty"`
	// Glow is a disc's glow round it, blurred GlowBlur of the panel's
	// pixels (box-shadow 0 0 GlowBlur), and Rim the color of a line
	// RimWidth wide inside its edge (inset 0 0 0 RimWidth): a ring's LED
	// lit and dark (panel.css .vdial-tick).
	Glow     *int    `json:"sg,omitempty"`
	GlowBlur float64 `json:"sb,omitempty"`
	Rim      *int    `json:"ir,omitempty"`
	RimWidth float64 `json:"iw,omitempty"`
	// Stripes are rules across the box, as a repeating gradient to the
	// right draws them (panel.css .punit-grid): the period, then from, to
	// and color of each band, from the box's left edge.
	Stripes []float64 `json:"st,omitempty"`
	// Switch is a switch's track in a PaintScript picture, 1 off and 2 on,
	// which its thumb is drawn from.
	Switch int `json:"sw,omitempty"`
	// Inlays are boxes laid in the item in a PaintScript picture, as ::before
	// and ::after draw them: x, y from its corner, w, h, 1 for round, color.
	Inlays []float64 `json:"in,omitempty"`
	// Outline is the color of a line round the outside of the box, in a
	// PaintScript picture: what is chosen, or has the keyboard.
	Outline *int `json:"ol,omitempty"`
}

// Pointer reports whether the item is a knob's pointer.
func (it *Item) Pointer() bool { return it != nil && it.Angle != nil }

// Picture is the whole panel at one generation.
type Picture struct {
	Gen int     `json:"gen"`
	W   float64 `json:"w"`
	H   float64 `json:"h"`
	// Items in the page's order, which is the order to paint them in. A nil
	// item is an element that shows nothing of its own.
	Items []*Item `json:"items"`
	// Ctls is where each control's part is: x, y, w, h.
	Ctls map[string][4]float64 `json:"ctls"`
	Err  string                `json:"err,omitempty"`
}

// Patch is what changed since a picture was taken: items by index (nil for
// one that is gone), or, when the panel moved under it, a new picture.
type Patch struct {
	Gen   int           `json:"gen"`
	Items map[int]*Item `json:"items,omitempty"`
	Full  *Picture      `json:"full,omitempty"`
	Err   string        `json:"err,omitempty"`
}

// ParsePicture reads what CallPicture returned.
func ParsePicture(s string) (*Picture, error) {
	var p Picture
	if err := json.Unmarshal([]byte(s), &p); err != nil {
		return nil, err
	}
	if p.Err != "" {
		return nil, errors.New(p.Err)
	}
	return &p, nil
}

// ParsePatch reads what ChangesCall returned.
func ParsePatch(s string) (*Patch, error) {
	var p Patch
	if err := json.Unmarshal([]byte(s), &p); err != nil {
		return nil, err
	}
	if p.Err != "" {
		return nil, errors.New(p.Err)
	}
	return &p, nil
}

// ParseAct reads what ActCall returned.
func ParseAct(s string) error {
	var r struct {
		Err string `json:"err"`
	}
	if err := json.Unmarshal([]byte(s), &r); err != nil {
		return err
	}
	if r.Err != "" {
		return errors.New(r.Err)
	}
	return nil
}

// Apply brings p up to date with a patch, and reports whether anything
// changed. A patch carrying a whole picture replaces p's contents.
func (p *Picture) Apply(d *Patch) bool {
	if d == nil {
		return false
	}
	if d.Full != nil {
		*p = *d.Full
		return true
	}
	for i, it := range d.Items {
		if i < 0 {
			continue
		}
		for i >= len(p.Items) {
			p.Items = append(p.Items, nil)
		}
		p.Items[i] = it
	}
	return len(d.Items) > 0
}

// RGB is a 0xRRGGBB value as a color.
func RGB(v int) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255} //nolint:gosec // the bytes of a 24-bit color, each masked by the conversion
}

// Image is pixels sampled from a canvas: W x H, RGB, row by row from the
// top. JSON carries Px as base64, which is what the page writes.
//
// A page also says how long ago it last drew (FrameAge, seconds) and whether
// its tab is shown (Visibility, document.visibilityState). A browser stops a
// hidden tab's or a background window's animation frames, so its canvas still
// holds the last frame drawn and a picture of it is stale.
type Image struct {
	W          int     `json:"w"`
	H          int     `json:"h"`
	Px         []byte  `json:"px"`
	Err        string  `json:"err,omitempty"`
	FrameAge   float64 `json:"age,omitempty"`
	Visibility string  `json:"vis,omitempty"`
	// FrameMS is the page's recent mean frame interval in ms (the measure
	// frame/ms_mean), set by the caller; 0 for not known.
	FrameMS float64 `json:"-"`
}

// frameStaleAge is how long a page may go without drawing before a picture
// of it is called stale: thirty frames at sixty a second.
const frameStaleAge = 0.5

// frameSlowMS is a mean frame interval past which a page is drawing slowly
// rather than smoothly: under 20 frames a second.
const frameSlowMS = 50

// Stale says, in a sentence, why the picture may not be what the page shows
// now, or nothing when it is fresh or the page did not say.
//
// A page that is still drawing, only slowly (a busy machine), has a last
// frame about as old as its recent frames are long; one the browser paused
// has a last frame far older than that.
func (m *Image) Stale() string {
	if m == nil || (m.FrameAge <= frameStaleAge && m.Visibility != "hidden") {
		return ""
	}
	if m.Visibility != "hidden" && m.FrameMS > frameSlowMS && m.FrameAge*1000 <= 3*m.FrameMS+500 {
		return fmt.Sprintf("The page is drawing slowly: its recent frames took %.0f ms on average and its last was %.1f s ago, "+
			"so the machine may be busy. This picture is that frame.", m.FrameMS, m.FrameAge)
	}
	s := fmt.Sprintf("The page is not drawing: its last frame was %.1f s ago", m.FrameAge)
	if m.Visibility == "hidden" {
		s += " and its tab is hidden"
	} else {
		s += " (its window may be in the background or covered)"
	}
	return s + ". The browser pauses drawing there, so this picture is that old frame. Bring the tab to the front for a live one."
}

// At is the pixel at x, y.
func (m *Image) At(x, y int) color.RGBA {
	if m == nil || x < 0 || y < 0 || x >= m.W || y >= m.H || (y*m.W+x)*3+2 >= len(m.Px) {
		return color.RGBA{A: 255}
	}
	i := (y*m.W + x) * 3
	return color.RGBA{m.Px[i], m.Px[i+1], m.Px[i+2], 255}
}

// SceneCall asks for the scene, the model's canvas behind everything, as
// w x h pixels each shape times as tall as wide.
func SceneCall(w, h int, shape float64) string {
	return fmt.Sprintf("window.__rackpic.scene(%d, %d, %g)", w, h, shape)
}

// SceneActCall does kind ("down", "move", "up" or "wheel") at x, y of the
// scene as SceneCall(w, h, shape) showed it; delta is the wheel's.
func SceneActCall(w, h int, shape, x, y float64, kind string, delta float64) string {
	return fmt.Sprintf("window.__rackpic.sceneAct(%d, %d, %g, %g, %g, %q, %g)", w, h, shape, x, y, kind, delta)
}

// CanvasWant asks for item Index's canvas as W x H pixels.
type CanvasWant struct{ Index, W, H int }

// CanvasesCall asks for the canvases of the picture of generation gen.
func CanvasesCall(gen int, want []CanvasWant) string {
	var b strings.Builder
	b.WriteString("[")
	for i, w := range want {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "[%d,%d,%d]", w.Index, w.W, w.H)
	}
	b.WriteString("]")
	return fmt.Sprintf("window.__rackpic.canvases(%d, %s)", gen, b.String())
}

// ParseImage reads what SceneCall returned.
func ParseImage(s string) (*Image, error) {
	var m Image
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		return nil, err
	}
	if m.Err != "" {
		return nil, errors.New(m.Err)
	}
	if len(m.Px) < m.W*m.H*3 {
		return nil, errors.New("rackpic: an image shorter than its size")
	}
	return &m, nil
}

// Canvases is what CanvasesCall returned: images by item index.
type Canvases struct {
	Imgs map[int]*Image `json:"imgs"`
	Err  string         `json:"err,omitempty"`
}

// ParseCanvases reads what CanvasesCall returned.
func ParseCanvases(s string) (*Canvases, error) {
	var c Canvases
	if err := json.Unmarshal([]byte(s), &c); err != nil {
		return nil, err
	}
	if c.Err != "" {
		return nil, errors.New(c.Err)
	}
	return &c, nil
}

// TitleOnly reports whether the item shows nothing and is there only for
// the tooltip over its box.
func (it *Item) TitleOnly() bool {
	return it != nil && it.Title != "" && it.Fill == nil && it.Border == nil && it.Round == 0 &&
		it.Gradient == nil && it.CornerRadius == 0 && it.BorderBottom == nil && it.Highlight == nil &&
		it.Text == "" && it.Path == "" && len(it.Veil) == 0 && it.FontFace == "" && len(it.Ticks) == 0 && it.Canvas == 0 && it.Angle == nil && it.Mark == ""
}
