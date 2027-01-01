package rackcanvas

import (
	"image"
	"strings"

	"github.com/0magnet/progterm/glterm"

	"github.com/0magnet/chaosrack/pkg/panelsearch"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// Chrome is the windows a front end with a toolkit draws over the rack, as
// the page does with winbox: the panel's own window, the model's Info and
// the custom equations. The Gio window has one (chaosrack/gio/giochrome).
// Without one the rack lays itself out over the whole tab.
type Chrome interface {
	// Areas are where the model and the panel go on a surface of size
	// device pixels. An empty panel hides the rack, as a minimized window.
	Areas(size image.Point) (scene, panel image.Rectangle)
	// Events are what the windows did that the rack must hear about.
	Events() <-chan ChromeEvent
	// InfoShow opens the Info window on page, or brings it up to date.
	InfoShow(page racktui.ManualPage)
	// InfoHide closes the Info window.
	InfoHide()
	// EquationShow opens the equation window on lines, or brings it up
	// to date.
	EquationShow(lines []EquationLine)
	// TipShow shows t's tooltip, or hides it when it says nothing.
	TipShow(t Tip)
	// EquationHide closes the equation window.
	EquationHide()
	// PhoneSet docks the panel along the bottom with depth Dp under its
	// bar, for the phone layout (pkg/rackphone); 0 docks it as before.
	PhoneSet(depth float64)
	// Close takes the windows away.
	Close()
}

// Fronted is a Chrome that may show the front of the model over the panel.
type Fronted interface {
	// FrontShown reports whether it does now.
	FrontShown() bool
}

// ChromeEvent is news from the windows: the areas moved, or, when ID is
// set, a control set from a window, as an equation typed.
type ChromeEvent struct {
	ID    string
	Value string
	// Reaction is a press of the reaction strip, if it was one.
	Reaction *ReactionPress
	// SearchRead asks for what the panel's search looks through (SearchField), and
	// SearchPicked is what was picked of it, if something was.
	SearchRead   bool
	SearchPicked *panelsearch.Entry
	// Dropped is the list of files dropped on the window (filedrop.ListType), if some were.
	Dropped string
	// Pointer is the pointer on a picture that the chrome shows (Floated), if it was that.
	Pointer *glterm.MouseEvent
}

// EquationLine is one of the custom equations: its control and its text.
type EquationLine struct {
	ID    string
	Label string
	Text  string
}

// equationPrefix starts the custom equations' control ids (rackhost text.go).
const equationPrefix = "custom-eq-"

// equationLines are the custom equations the model takes now, labeled as
// the rack labels them.
func (c *Canvas) equationLines() []EquationLine {
	var out []EquationLine
	for _, i := range c.surf.TextInUse() {
		ctl := &c.surf.Controls[i]
		n, ok := strings.CutPrefix(ctl.ID, equationPrefix)
		if !ok || len(n) != 1 || n[0] < '0' || n[0] > '3' {
			continue
		}
		label := ctl.Label + " ="
		out = append(out, EquationLine{ID: ctl.ID, Label: label, Text: ctl.Value})
	}
	return out
}

// chromeRead takes the chrome's areas for this frame, in a window of size.
func (c *Canvas) chromeRead(size image.Point) {
	if c.chrome == nil {
		return
	}
	scene, panel := c.chrome.Areas(size)
	b := image.Rectangle{Max: size}
	c.chromeAt = [2]image.Rectangle{scene.Intersect(b), panel.Intersect(b)}
}

// chromeAreas are the panes the chrome gave this frame, if there is one.
func (c *Canvas) chromeAreas(image.Point) (scene, panel image.Rectangle, ok bool) {
	if c.chrome == nil {
		return image.Rectangle{}, image.Rectangle{}, false
	}
	return c.chromeAt[0], c.chromeAt[1], true
}

// rectRing is r less the hole inside it, as up to four rectangles.
func rectRing(r, hole image.Rectangle) []image.Rectangle {
	hole = hole.Intersect(r)
	if hole.Empty() {
		return []image.Rectangle{r}
	}
	out := make([]image.Rectangle, 0, 4)
	for _, p := range []image.Rectangle{
		image.Rect(r.Min.X, r.Min.Y, r.Max.X, hole.Min.Y),
		image.Rect(r.Min.X, hole.Max.Y, r.Max.X, r.Max.Y),
		image.Rect(r.Min.X, hole.Min.Y, hole.Min.X, hole.Max.Y),
		image.Rect(hole.Max.X, hole.Min.Y, r.Max.X, hole.Max.Y),
	} {
		if !p.Empty() {
			out = append(out, p)
		}
	}
	return out
}

// infoSwitch is Console's Info switch, which opens the Info window.
const infoSwitch = "show-info"

// ReactionPress is a press of the reaction strip: racklink's Kind, and the note.
type ReactionPress struct{ Kind, Note string }
