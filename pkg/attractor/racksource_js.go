//go:build js && wasm && !canvasonly

package attractor

import (
	"errors"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// The rack, as a front end sees it from inside.
//
// internal/rackcable is the same three methods over a wire: it asks a browser
// for window.rackctl and pays a round trip per read. This one is in the
// process the rack is in, so it reads the registry adoptDescControl filled and
// the elements the DOM panel's own knobs are bound to. Thirty lines against
// that file's two hundred, and the difference is all transport.

// inPageRack is a racktui.Source backed by this process.
type inPageRack struct{}

// Modules is what the frame holds, measured off the laid-out panel and then
// grouped into bays by the same rule the rack itself uses — so the terminal
// cannot put a module in a bay the page would not.
//
// The heights are left at zero: how tall a module needs to be depends on how
// its controls are drawn, and that is the renderer's to decide.
func (inPageRack) Modules() ([]racksurface.Item, int, error) {
	keys, cats, slots := rackModulesNow()
	return RackItemsFrom(keys, cats, slots, nil), racksurface.UnitCapacity(), nil
}

func (inPageRack) Controls() ([]racktui.Control, error) {
	scenePanel.settle()
	reg := rackControls()
	out := make([]racktui.Control, 0, len(reg))
	for _, in := range reg {
		c := racktui.Control{ControlInfo: in}
		if v, ok := viewControlValue(in.ID); ok {
			c.Value = v
		}
		if el := dom.Doc.Call("getElementById", in.ID); el.Truthy() {
			c.Value = controlValueOf(el)
			at := el
			if in.IsSwitch {
				at = switchFace(el, in.ID)
			}
			if at := at.Call("closest", "[data-loc]"); at.Truthy() {
				c.Loc = at.Call("getAttribute", "data-loc").String()
			}
			c.PUnit = el.Call("closest", ".pu").Truthy()
			if el.Get("tagName").String() == "SELECT" {
				opts := el.Get("options")
				for i := range opts.Get("length").Int() {
					c.Options = append(c.Options, opts.Index(i).Get("value").String())
					c.Labels = append(c.Labels, strings.TrimSpace(opts.Index(i).Get("textContent").String()))
				}
			}
		}
		out = append(out, c)
	}
	return out, nil
}

// Set moves a control the way rackctl.set does, so the panel in the page and
// the cable from a host take exactly the same path into the rack.
func (inPageRack) Set(id, value string) error {
	if handled, p := viewControlSet(id, value); handled {
		if p != "" {
			return errors.New(id + ": " + p)
		}
		return nil
	}
	if gridOldControl(id, value) {
		return nil
	}
	el := dom.Doc.Call("getElementById", id)
	if !el.Truthy() {
		return noControlError{id}
	}
	if p := controlValueProblem(el, value); p != "" {
		return errors.New(id + ": " + p)
	}
	setControlValue(el, value)
	dispatchControlEvents(el)
	noteColorChoice(id)
	return nil
}

type noControlError struct{ id string }

func (e noControlError) Error() string { return "the rack has no control " + strconv.Quote(e.id) }

// rackModulesNow reads the panel the way the drawing needs it: a name, a slot
// count, and the category a model card belongs to.
func rackModulesNow() (keys, cats []string, slots []int) {
	f := rackFrame()
	if !f.Truthy() {
		return nil, nil, nil
	}
	els := f.Call("querySelectorAll", ".sect")
	for i := range els.Get("length").Int() {
		m := els.Index(i)
		// A hidden module takes no slot on the page, and must take none here
		// (rackcable's readRack says why). Nor does one of a bay that is put away.
		if !m.Call("querySelector", ".sect-hdr").Truthy() || m.Get("offsetWidth").Float() <= 0 || m.Call("closest", "."+bayAwayCls).Truthy() {
			continue
		}
		keys = append(keys, moduleKeyOf(m))
		slots = append(slots, moduleSlots(m))
		cat := ""
		if c := m.Call("getAttribute", "data-cat"); c.Truthy() {
			cat = c.String()
		}
		cats = append(cats, cat)
	}
	return keys, cats, slots
}

// CellAspect measures the terminal the panel is drawing on, so the dials come
// out round.
//
// The one thing a panel in a page can do that a panel on a host terminal
// cannot. A terminal does not report its font — no escape sequence, no termios
// field — so a panel over a cable has to assume the 1:2 that console fonts
// usually are. Here the terminal is an element, and the browser will measure
// it: at a nine-pixel font xterm-go's cell is 5.39 x 12.8, an aspect of 2.37,
// which is far enough from 2 to draw every knob as a visible ellipse.
//
// Measured with a hidden span in the terminal's own font rather than read off
// xterm-go, because what matters is the shape the glyphs are actually drawn
// at, and that is a question for the font engine.
func (inPageRack) CellAspect() float64 {
	host := termPane.host
	if s := deskTerminalEl(); s.Truthy() {
		host = s
	}
	if !host.Truthy() {
		return 0
	}
	st := js.Global().Get("getComputedStyle").Invoke(host)
	span := dom.Doc.Call("createElement", "span")
	span.Get("style").Set("cssText",
		"position:absolute;visibility:hidden;white-space:pre;font-family:"+
			st.Get("fontFamily").String()+";font-size:"+st.Get("fontSize").String())
	span.Set("textContent", "XXXXXXXXXX")
	dom.Doc.Get("body").Call("appendChild", span)
	r := span.Call("getBoundingClientRect")
	w, h := r.Get("width").Float()/10, r.Get("height").Float()
	span.Call("remove")
	if w <= 0 || h <= 0 {
		return 0
	}
	return h / w
}

// deskTerminalEl is the terminal a desk window is showing, if there is one.
// The panel is usually typed into that rather than into the Terminal model's
// own shell, and the two can be at different zooms.
func deskTerminalEl() js.Value {
	els := dom.Doc.Call("querySelectorAll", ".xterm")
	for i := els.Get("length").Int() - 1; i >= 0; i-- {
		el := els.Index(i)
		// Not the Terminal model's own shell, which is parked off screen: the
		// panel is usually typed into a desk window, and the two can be at
		// different zooms. contains rather than Equal because termPane.host is the
		// container the session was mounted on and .xterm is inside it.
		if termPane.host.Truthy() && termPane.host.Call("contains", el).Bool() {
			continue
		}
		return el
	}
	return js.Value{}
}

// The picture (pkg/rackpic): the same script the cable sends, evaluated here
// in the page it describes.

func picCall(call string) string {
	v := js.Global().Call("eval", rackpic.Script()+";"+call)
	if v.Type() != js.TypeString {
		return `{"err":"the picture script did not answer"}`
	}
	return v.String()
}

func (inPageRack) Picture() (*rackpic.Picture, error) {
	return rackpic.ParsePicture(picCall(rackpic.CallPicture))
}

func (inPageRack) PictureChanges(gen int) (*rackpic.Patch, error) {
	return rackpic.ParsePatch(picCall(rackpic.ChangesCall(gen)))
}

func (inPageRack) Act(gen int, x, y float64, kind string, delta float64) error {
	return rackpic.ParseAct(picCall(rackpic.ActCall(gen, x, y, kind, delta)))
}

func (inPageRack) Scene(w, h int, shape float64) (*rackpic.Image, error) {
	return rackpic.ParseImage(picCall(rackpic.SceneCall(w, h, shape)))
}

// The panel turns the model through it (racktui/scenemouse.go).
var _ racktui.SceneActor = inPageRack{}

func (inPageRack) SceneAct(w, h int, shape, x, y float64, kind string, delta float64) error {
	return rackpic.ParseAct(picCall(rackpic.SceneActCall(w, h, shape, x, y, kind, delta)))
}

func (inPageRack) Canvases(gen int, want []rackpic.CanvasWant) (map[int]*rackpic.Image, error) {
	c, err := rackpic.ParseCanvases(picCall(rackpic.CanvasesCall(gen, want)))
	if err != nil {
		return nil, err
	}
	return c.Imgs, nil
}

// Levels: this page's terminal is xterm-go (racktui.Quantizer).
func (inPageRack) Levels() int { return 6 }
