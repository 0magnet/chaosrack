// Package rackcable is the wire to a running rack.
//
// The instrument is wasm in a page: its controls are built by code that needs
// a browser, and the geometry it draws needs a GPU. So a terminal front end
// does not run the rack, it reaches one — and this is the reaching. It is the
// only part of the terminal panel that knows a browser is involved, which is
// the point: pkg/racktui renders a Source, and this is a Source.
//
// Everything it asks for is something the rack already says about itself.
// window.rackctl is the control registry adoptDescControl records as it wires
// the panel; the module names and widths are what the drawing needs measured.
// Nothing here knows what a control MEANS.
package rackcable

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/memreport"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// Evaluator runs a JavaScript expression in the rack's page and gives back
// its value as JSON decodes it: a string, bool, float64 or nil. Over CDP it
// is a browser debugging port; in the page it is the page itself.
type Evaluator interface {
	Eval(expr string) any
}

// Client is a cable to one running rack.
type Client struct {
	c Evaluator

	// Monitor is how many slots to give each bay's chassis monitor when
	// drawing, or zero to draw the rack as it is.
	Monitor int
	// Capacity overrides the slots-per-row the page reports.
	Capacity int

	// browser asks the browser for the tab's memory; nil where the cable
	// cannot (in the page itself, or dialed to raise the tab).
	browser func() (*memreport.Browser, error)
}

// Over is the rack in the page ev evaluates in.
func Over(ev Evaluator) (*Client, error) {
	cl := &Client{c: ev}
	if v, ok := ev.Eval(`typeof rackctl`).(string); !ok || v != "object" {
		return nil, errors.New("the page has no rackctl — is it running a build with the control registry?")
	}
	return cl, nil
}

// ── the control surface ──────────────────────────────────────────────────

// readValues asks for every control's current value and, for a selector, the
// detents it has — in ONE crossing, because the alternative is a round trip
// per control and there are seventy-odd of them.
const readValues = `(function(){
  return JSON.stringify(JSON.parse(rackctl.list()).map(function(c){
    var el = document.getElementById(c.id);
    var opts = null, names = null;
    if (el && el.tagName === 'SELECT') {
      opts = [].slice.call(el.options).map(function(o){ return o.value; });
      names = [].slice.call(el.options).map(function(o){ return o.textContent.trim(); });
    }
    // A checkbox's .value is "on" whatever its state; the state is .checked.
    var v = !el ? '' : el.type === 'checkbox' ? (el.checked ? '1' : '0') : String(el.value);
    var at = el && el.closest('[data-loc]');
    return {id: c.id, v: v, o: opts, n: names, l: at ? at.getAttribute('data-loc') : '',
            pu: !!(el && el.closest('.pu'))};
  }));
})()`

// List is the registry alone: what the rack's controls ARE.
func (r *Client) List() ([]attractor.ControlInfo, error) {
	s, _ := r.c.Eval(`rackctl.list()`).(string)
	var info []attractor.ControlInfo
	if err := json.Unmarshal([]byte(s), &info); err != nil {
		return nil, fmt.Errorf("reading the control registry: %w", err)
	}
	return info, nil
}

// Controls is the registry with what each control currently says.
func (r *Client) Controls() ([]racktui.Control, error) {
	info, err := r.List()
	if err != nil {
		return nil, err
	}
	vs, _ := r.c.Eval(readValues).(string)
	var vals []struct {
		ID string   `json:"id"`
		V  string   `json:"v"`
		O  []string `json:"o"`
		N  []string `json:"n"`
		L  string   `json:"l"`
		PU bool     `json:"pu"`
	}
	if err := json.Unmarshal([]byte(vs), &vals); err != nil {
		return nil, fmt.Errorf("reading the control values: %w", err)
	}
	byID := make(map[string]int, len(vals))
	for i, v := range vals {
		byID[v.ID] = i
	}
	out := make([]racktui.Control, 0, len(info))
	for _, in := range info {
		c := racktui.Control{ControlInfo: in}
		if i, ok := byID[in.ID]; ok {
			c.Value, c.Options, c.Labels, c.Loc, c.PUnit = vals[i].V, vals[i].O, vals[i].N, vals[i].L, vals[i].PU
		}
		out = append(out, c)
	}
	return out, nil
}

// Get is one control's current value.
func (r *Client) Get(id string) (string, error) {
	v := r.c.Eval(fmt.Sprintf(`rackctl.get(%s)`, strconv.Quote(id)))
	if v == nil {
		return "", fmt.Errorf("the rack has no control %q", id)
	}
	return fmt.Sprint(v), nil
}

// Set moves one control, as a hand would.
func (r *Client) Set(id, value string) error {
	switch v := r.c.Eval(fmt.Sprintf(`rackctl.set(%s,%s)`, strconv.Quote(id), strconv.Quote(value))).(type) {
	case bool:
		if v {
			return nil
		}
	case string:
		// The control is there and cannot take this value; the page says why.
		return fmt.Errorf("%s: %s", id, v)
	}
	return fmt.Errorf("the rack has no control %q", id)
}

// ── the bays ─────────────────────────────────────────────────────────────

// readRack is evaluated in the page. Slots are derived the way moduleSlots
// does it, from the module's measured width against the slot pitch.
const readRack = `(function(){
  var scale = parseFloat(getComputedStyle(document.documentElement)
      .getPropertyValue('--kscale')) || 1;
  var slot = 140.24, gap = 2.0;               // moduleSlot / moduleGap at scale 1
  var pitch = (slot + gap) * scale;
  var out = [];
  document.querySelectorAll('.sect').forEach(function(m){
    var hdr = m.querySelector('.sect-hdr');
    if (!hdr) return;
    // A module the page hides takes no slot there, so it takes none here:
    // laid out anyway, Parameters made a bay of its own and every bay after
    // it was numbered one more than the page's.
    var w = m.closest('.bay-away') ? 0 : m.offsetWidth;
    if (w === 0) return;
    var n = Math.max(1, Math.round((w + gap*scale)/pitch));
    out.push({k: hdr.textContent.trim().toLowerCase(), s: n,
              c: m.getAttribute('data-cat') || ''});
  });
  return JSON.stringify(out);
})()`

// Rack draws the bays.
//
// What comes off the page is only what has to be MEASURED — a module's name,
// how many slots it takes at the interface scale in use, and the category a
// model card belongs to. The sections and the bays are computed by the same
// code the rack itself runs, so the drawing cannot disagree with it.
func (r *Client) Rack() (string, error) {
	keys, cats, slots, err := r.measure()
	if err != nil {
		return "", err
	}
	var monitors map[string]int
	if r.Monitor > 0 {
		monitors = map[string]int{}
		for i, k := range keys {
			monitors[attractor.DrawSectionOf(k, cats, i)] = r.Monitor
		}
	}
	return attractor.DrawRackFrom(keys, cats, slots, r.slotsPerRow(), monitors), nil
}

// slotsPerRow is how many slots a row holds: the figure the page itself
// packs with, which is the rack's width in modules at every scale.
//
// It used to be measured off the frame, whose width includes the rails, so
// it came out at 14 where the page packs 12 and the drawing showed bays the
// page did not have.
func (r *Client) slotsPerRow() int {
	if r.Capacity > 0 {
		return r.Capacity
	}
	return racksurface.UnitCapacity()
}

// Modules is what the frame holds, for a front end that lays the rack out
// rather than printing it.
//
// It reads the same measurement Rack does and stops one step earlier: the
// items, grouped into their bays, instead of the drawing made from them. Both
// go through attractor, so the picture and the geometry cannot disagree.
func (r *Client) Modules() ([]racksurface.Item, int, error) {
	keys, cats, slots, err := r.measure()
	if err != nil {
		return nil, 0, err
	}
	return attractor.RackItemsFrom(keys, cats, slots, nil), r.slotsPerRow(), nil
}

// measure reads what only a laid-out panel can answer: each module's name, the
// slots it takes at the interface scale in use, and the category a model card
// belongs to.
func (r *Client) measure() (keys, cats []string, slots []int, err error) {
	s, _ := r.c.Eval(readRack).(string)
	var mods []struct {
		K string `json:"k"`
		S int    `json:"s"`
		C string `json:"c"`
	}
	if err := json.Unmarshal([]byte(s), &mods); err != nil {
		return nil, nil, nil, fmt.Errorf("reading the panel: %w", err)
	}
	if len(mods) == 0 {
		return nil, nil, nil, errors.New("the page reported no modules")
	}
	keys = make([]string, len(mods))
	cats = make([]string, len(mods))
	slots = make([]int, len(mods))
	for i, m := range mods {
		keys[i], slots[i], cats[i] = m.K, m.S, m.C
	}
	return keys, cats, slots, nil
}

// ── the picture ──────────────────────────────────────────────────────────

// pic evaluates one call into pkg/rackpic's script, defining it first: the
// script returns at once when it is already there, and sending it each time
// is what keeps a page that was reloaded under the cable working.
func (r *Client) pic(call string) (string, error) {
	s, ok := r.c.Eval(rackpic.Script() + ";" + call).(string)
	if !ok {
		return "", errors.New("the page did not answer for the picture")
	}
	return s, nil
}

// Picture is the panel as the page draws it.
func (r *Client) Picture() (*rackpic.Picture, error) {
	s, err := r.pic(rackpic.CallPicture)
	if err != nil {
		return nil, err
	}
	return rackpic.ParsePicture(s)
}

// PictureChanges is what changed since the picture of generation gen.
func (r *Client) PictureChanges(gen int) (*rackpic.Patch, error) {
	s, err := r.pic(rackpic.ChangesCall(gen))
	if err != nil {
		return nil, err
	}
	return rackpic.ParsePatch(s)
}

// Act does what the pointer did, on the page.
func (r *Client) Act(gen int, x, y float64, kind string, delta float64) error {
	s, err := r.pic(rackpic.ActCall(gen, x, y, kind, delta))
	if err != nil {
		return err
	}
	return rackpic.ParseAct(s)
}

// Scene is the model's canvas.
func (r *Client) Scene(w, h int, shape float64) (*rackpic.Image, error) {
	s, err := r.pic(rackpic.SceneCall(w, h, shape))
	if err != nil {
		return nil, err
	}
	return rackpic.ParseImage(s)
}

// The panel turns the model through it (racktui/scenemouse.go).
var _ racktui.SceneActor = (*Client)(nil)

// SceneAct does what the pointer did on the scene, on the page.
func (r *Client) SceneAct(w, h int, shape, x, y float64, kind string, delta float64) error {
	s, err := r.pic(rackpic.SceneActCall(w, h, shape, x, y, kind, delta))
	if err != nil {
		return err
	}
	return rackpic.ParseAct(s)
}

// Canvases is the panel's canvases asked for.
func (r *Client) Canvases(gen int, want []rackpic.CanvasWant) (map[int]*rackpic.Image, error) {
	s, err := r.pic(rackpic.CanvasesCall(gen, want))
	if err != nil {
		return nil, err
	}
	c, err := rackpic.ParseCanvases(s)
	if err != nil {
		return nil, err
	}
	return c.Imgs, nil
}

// Manual is bay n's page of the manual, with the model on show, as the
// page's Info window has them (rackctl.manual).
func (r *Client) Manual(bay int) (racktui.ManualPage, error) {
	var pg racktui.ManualPage
	s, ok := r.c.Eval(fmt.Sprintf(`rackctl.manual ? rackctl.manual(%d) : "{}"`, bay)).(string)
	if !ok {
		return pg, fmt.Errorf("the page gave no manual for bay %d", bay)
	}
	err := json.Unmarshal([]byte(s), &pg)
	return pg, err
}

// ── memory ───────────────────────────────────────────────────────────────

// Mem is the page's account of its memory (memreport.Report), with the
// browser's account of the tab's process where the cable can ask for it.
func (r *Client) Mem() (memreport.Report, error) {
	var rep memreport.Report
	s, _ := r.c.Eval(`typeof rackctl.mem === 'function' ? rackctl.mem() : ''`).(string)
	if s == "" {
		return rep, errors.New("the page has no rackctl.mem — is it an older build?")
	}
	if err := json.Unmarshal([]byte(s), &rep); err != nil {
		return rep, fmt.Errorf("reading the page's memory: %w", err)
	}
	if r.browser != nil {
		if b, err := r.browser(); err != nil {
			rep.BrowserErr = err.Error()
		} else {
			rep.Browser = b
		}
	}
	return rep, nil
}
