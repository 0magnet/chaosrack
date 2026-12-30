//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/json"
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/led"
)

// A hierarchy of types for the control panel. The panel is, conceptually:
//
//	Module (a .sect: "View", "Grid", "Display"…)
//	  └─ Control (a knob cell: "Zoom", "X spin rate", "start color"…)
//	       └─ elements (label, LED readout, knob, slider, reset, swatch…)
//
// Historically this hierarchy existed only implicitly in the DOM (identified by
// header text / classes / ids) and every cross-cutting concern (tooltips, CRT
// blanking, …) re-derived it independently. These types make it explicit: the
// registry is (re)built from the panel once per rebuild, and each concern
// iterates typed values instead of re-walking the DOM. Builders will construct
// Controls directly in a later pass; for now the model is derived from the DOM,
// but the *ownership* of behavior (a Control annotates itself, knows whether a
// phosphor overrides it, …) now lives on the type.

// controlKind selects how a Control's elements map to the module/control/element
// tooltip hierarchy — the cell layouts differ enough to need it.
type controlKind int

const (
	kindGeneric  controlKind = iota // label + knob + readout(s) (params, view, display, colors, style…)
	kindRotation                    // View axis: angle (top) + spin-rate ω (bottom)
	kindPalette                     // color swatch + hex + Hue/Level knobs
)

// Control is one labeled control cell within a Module.
type Control struct {
	module      string      // owning module name ("View")
	kind        controlKind // element layout
	cell        js.Value    // the .pcell / .punit element
	crtOverride bool        // blank while a phosphor (CRT mode) overrides it
	tipIdx      int         // position in buildControlModel's cell enumeration, for the batched tooltip pass

	// Element references and value metadata — populated when a builder
	// constructs the Control (buildParamUnit). DOM-derived Controls leave these
	// zero; the fields let a Control own its own reset / LED format / permalink
	// key instead of that logic living in scattered per-id handlers and tables.
	slider    js.Value               // hidden <input type=range> — the value source of truth
	def       float32                // reset-to value
	ledInt    int                    // LED integer digits
	ledDec    int                    // LED decimal places
	ledSign   bool                   // LED shows a sign
	ledFloat  bool                   // LED moves its point for small values (led.Floating)
	permaKey  string                 // permalink key (e.g. "p.sigma")
	resetHook func()                 // extra work a reset needs beyond restoring the value
	word      func(v float64) string // what the readout says in words, "" for a number

	// A SELECTOR-backed control instead of a slider-backed one: sel is the
	// <select> that holds the value and selDef the option value a reset returns
	// to. Exactly one of slider and sel is ever set.
	//
	// Kept as its own field rather than overloading slider, because the two are
	// read differently everywhere it matters — a slider's value is a float to
	// compare with a tolerance, a select's is a string to compare exactly, and
	// the event that commits one is "input" where the other is "change".
	sel    js.Value
	selDef string

	// skipResetAll excludes this control from the Reset All sweep (see
	// ControlDesc.SkipResetAll); its own reset button still drives it.
	skipResetAll bool
}

// formatValue renders a value for this control's LED readout using its owned
// integer/decimal/sign format.
func (c *Control) formatValue(v float64) string {
	if c.word != nil {
		if w := c.word(v); w != "" {
			return w
		}
	}
	if c.ledFloat {
		return led.Floating(v, c.ledInt, c.ledDec, c.ledSign)
	}
	return led.Format(v, c.ledInt, c.ledDec, c.ledSign)
}

// resetToDefault sets the control's value back to its default (drives the
// hidden slider, whose input handler does the real work). No-op for Controls
// without a slider reference (e.g. purely DOM-derived ones).
func (c *Control) resetToDefault() {
	if el := c.sel; el.Truthy() || c.slider.Truthy() {
		if !el.Truthy() {
			el = c.slider
		}
		if grid.cellRelease(el.Get("id").String()) {
			return // back to the sweep, or to what every cell has
		}
	}
	if c.sel.Truthy() {
		c.sel.Set("value", c.selDef)
		dom.Fire(c.sel, "change")
		if c.resetHook != nil {
			c.resetHook()
		}
		return
	}
	if !c.slider.Truthy() {
		return
	}
	c.slider.Set("value", strconv.FormatFloat(float64(c.def), 'g', -1, 32))
	dom.Fire(c.slider, "input")
	if c.resetHook != nil {
		c.resetHook()
	}
}

// Module is one .sect section holding an ordered set of Controls.
type Module struct {
	name  string
	ctrls []*Control
}

// panelModules is the current control model, rebuilt by buildControlModel after
// every panel (re)build.
var panelModules []*Module

// paramControls holds the Controls constructed by buildParamUnit for the
// current mode (transient — cleared each buildParamPanel). buildControlModel
// reuses these typed objects for the param cells instead of re-deriving them
// from the DOM, so param identity flows from the builder.
var paramControls []*Control

// crtOverriddenIDs are the cells a selected phosphor overrides (their color /
// trail is taken over by the phosphor), so they go blank in CRT mode.
var crtOverriddenIDs = map[string]bool{
	"src-cell": true, "map-cell": true, "grp-cstart": true, "grp-cmid": true, "grp-cend": true, "trail-controls": true,
}

// buildControlModel (re)derives the Module/Control registry from the panel DOM.
func buildControlModel() {
	panelModules = panelModules[:0]
	// Every module's name and every cell's classes, id and bank in one
	// crossing (fastDOM controlCells): read cell by cell from Go it was
	// seven crossings a cell, over every cell on the rack.
	r := fastDOM().Call("controlCells")
	cells := r.Get("cells")
	var m *Module
	tipN := 0
	var rows [][]string
	if err := json.Unmarshal([]byte(r.Get("info").String()), &rows); err != nil {
		return
	}
	for _, f := range rows {
		if len(f) > 1 && f[0] == "S" {
			m = &Module{name: titleWord(f[1])}
			panelModules = append(panelModules, m)
			continue
		}
		if m == nil || len(f) < 4 {
			continue
		}
		idx := tipN
		tipN++ // the read pass counts every cell, this one included
		flags, id, bank := f[1], f[2], f[3]
		// An unassigned bank position controls nothing, and naming it
		// would name it after the part it was copied from.
		if strings.Contains(flags, "b") {
			continue
		}
		cell := cells.Index(idx)
		c := findBuiltControl(cell) // reuse a builder-made Control if this is a param cell
		if c == nil {
			kind := kindGeneric
			switch {
			case strings.Contains(flags, "r"):
				kind = kindRotation
			case strings.Contains(flags, "p"):
				kind = kindPalette
			}
			c = &Control{cell: cell, kind: kind}
		}
		c.module = m.name
		// A bank's module serves every model of its row, so a position
		// is named for the model it is programmed for: "Globe / par",
		// not "Visual · Model / par".
		if bank != "" {
			c.module = modeLabel(bank)
		}
		c.tipIdx = idx
		if id != "" && crtOverriddenIDs[id] {
			c.crtOverride = true
		}
		m.ctrls = append(m.ctrls, c)
	}
}

// findBuiltControl returns the builder-constructed Control for a cell, if any
// (matched by DOM identity), so the model reuses it instead of re-deriving.
func findBuiltControl(cell js.Value) *Control {
	// Both lists: paramControls is the running model's readouts and editors,
	// cleared on every rebuild, and catParamControls is every category row's
	// parameter cell, built once and kept.
	for _, c := range paramControls {
		if c.cell.Equal(cell) {
			return c
		}
	}
	for _, c := range catParamControls {
		if c.cell.Equal(cell) {
			return c
		}
	}
	return nil
}

// annotateControlTooltips rebuilds the model and lets every Control tooltip
// itself — the SINGLE SOURCE for "Module / Control / element" tooltips.
func annotateControlTooltips() {
	buildControlModel()
	// The whole panel read once, then every control works out its own
	// titles from that and the writes go back in one crossing. See
	// readPanelCells.
	tips.readPanelCells(fastDOM())
	for _, m := range panelModules {
		for _, c := range m.ctrls {
			if c.tipIdx >= 0 && c.tipIdx < len(tips.reads) && tips.reads[c.tipIdx].Done {
				continue // stamped already, and unchanged since
			}
			tips.cell = c.tipIdx
			c.annotate()
		}
	}
	tips.flushStamps()
	scheduleDesignate() // the stamps just replaced the addressed tooltips
}

// annotate stamps this control's elements with the module/control/element
// hierarchy, per its kind.
func (c *Control) annotate() {
	f := c.cellFacts() // what the read pass found for this cell
	switch c.kind {
	case kindRotation:
		axis := strings.TrimSpace(f.Axis)
		angle := c.module + sep + axis + " angle"
		rate := c.module + sep + axis + " spin rate (ω)"
		stampAll(".toprow .plabel", angle+sep+"label")
		stampAll(".toprow .led", angle+sep+"LED readout")
		stampAll(".knob:not(.knob-fine)", withHelp(angle+sep+"knob", "the model's rotation about its "+axis+" axis; the knob inside it sets how fast it keeps turning (ω)"))
		stampAll(".knob-fine", angle+sep+"fine-trim knob")
		// knobifyFixed nests the spin-rate knob inside the angle stack as
		// .knobwrap.knob-inner > .knob; name it for the rate so the two knobs
		// never share a title.
		stampAll(".knobwrap.knob-inner .knob:not(.knob-fine)", rate+sep+"knob (nested inner disc)")
		// The rate sub-row has its own knob + fine disc (knobifyFixed) — name
		// them for the rate, not the angle, so the two knobs stay distinct.
		stampAll(".axsub .knob:not(.knob-fine)", rate+sep+"knob")
		stampAll(".axsub .knob-fine", rate+sep+"fine-trim knob")
		stampAll(".cell-under .plabel", rate+sep+"ω label") // carries the ω glyph
		stampAll(".cell-under .numin", rate+sep+"value field")
		stampAll(".axsub .axlbl", rate+sep+"label")
		stampAll(".axsub .numin", rate+sep+"value field")
		stampAll("input[type=range]", rate+sep+"slider")
		stampAll(".rst:not(.rst-under)", c.module+sep+axis+sep+"reset (angle + spin)")

	case kindPalette:
		ctl := cellCtl(f, c.module) + " color"
		stampAll(".plabel", ctl+sep+"label")
		stampAll("input[type=color]", ctl+sep+"color swatch")
		stampAll(".pal-hex", ctl+sep+"hex readout")
		stampAll(".rst", ctl+sep+"reset")
		stampAll(".hueknob", withHelp(ctl+sep+"hue knob (outer)", "the color's hue, round the color wheel; the knob inside it is its level"))
		stampAll(".colorknob .knob:not(.hueknob)", withHelp(ctl+sep+"level knob (inner)", "how bright the color is; the ring around it picks the hue"))

	default: // kindGeneric
		ctl := cellCtl(f, c.module)
		help := helpFor(f.RID)
		// No sentence of its own for the parameter: the one the markup wrote
		// on its value readout ("Envelope attack time in milliseconds — …"),
		// which the stamp below replaces with "value field", so it is kept in
		// data-help the first time it is seen. It said what the knob does and
		// only the readout carried it.
		if help == "" && f.VH != "" {
			help = f.VH
			if f.VHNew {
				tips.queueAttr(".numin:not(.u-step)", "data-help", f.VH, 0)
			}
		}
		// Then the sentence the markup put on the hidden slider (the
		// Scoreboard's paddle pots say what they are there), kept in data-help
		// before the slider's own stamp replaces it; last, the cell's own
		// "Name — what it does" (the Grid and Sweep cells say so on the cell,
		// and the knob's bare stamp covered it).
		if help == "" {
			if _, d, ok := strings.Cut(f.RT, " — "); ok {
				help = d
				if f.RTNew {
					tips.queueAttr("input[type=range]", "data-help", f.RT, 0)
				}
			} else if _, d, ok := strings.Cut(f.CT, " — "); ok {
				help = d
			}
		}
		stampAll(".plabel:not(.ledcolor-lbl), .u-lbl", withHelp(ctl+sep+"label", help))
		stampLEDs(f, c.module, ctl, help)
		stampAll("input[type=range]", ctl+sep+"slider")
		stampAll(".rst:not(.steprst):not(.rst-under)", ctl+sep+"reset")
		stampAll(".eqstrip", ctl+sep+"audio EQ (drag to pick frequency bands)")
		stampAll(".knob-fine", ctl+sep+"fine-trim knob")
		// A value field says what its knob does too: a readout is hovered as
		// often as the knob under it, and on a cell of its own (Loudness's
		// target) it is the only thing there to hover.
		for i, step := range f.Nums {
			tip := withHelp(ctl+sep+"value field", help)
			if step {
				tip = ctl + sep + "step-size field"
			}
			queueStamp(".numin", tip, i)
		}
		// A mini knob is a control of its own and keeps the title it was made with.
		stampAll(".knob:not(.knobsel):not(.knob-fine):not(.miniknob > .knob)", withHelp(ctl+sep+"knob", help))
		if f.NKnob > 0 {
			stampSelectorKnobs(f, c.module, ctl, help)
		}
	}
}

// applyCRTDim blanks this control's readouts while a phosphor overrides it.
func (c *Control) applyCRTDim(crt bool) {
	c.cell.Get("classList").Call("toggle", "crt-dim", c.crtOverride && crt)
}

// stampLEDs names each readout in a cell, one at a time.
//
// A cell can carry TWO readouts. The Loudness module shows momentary beside
// short-term, integrated beside loudness range, target beside the distance
// from it; Distortion shows SINAD beside ENOB; Wow & Flutter shows wow beside
// flutter. Named from the cell's single label — which is what stamping them
// all at once did — the second one claimed to be the first: the short-term
// readout's tooltip said "Loudness / M / LED readout". That is worse than no
// tooltip, and it is the same bug the step/fine cell above is special-cased
// for.
//
// So a readout with a label of its own is named by it, and the description
// the markup gave it is kept rather than replaced. Those descriptions are the
// only place the panel says what ENOB is, or which window "S" averages over,
// and the stamp was destroying every one of them.
func stampLEDs(f *cellRead, module, ctl, help string) {
	const sel = ".led:not(.pal-hex)"
	for i, l := range f.LEDs {
		name := ctl
		if own := strings.TrimSpace(l.Own); own != "" {
			name = module + sep + own
		}
		desc, keep := ledDescriptionFrom(l.Help, l.Title, help)
		if keep {
			// The description the markup gave this readout, written down
			// before the stamp below overwrites the title it lives in.
			tips.queueAttr(sel, "data-help", desc, i)
		}
		queueStamp(sel, withHelp(name+sep+"LED readout", desc), i)
	}
}

// ledDescriptionFrom is ledDescription over what the read pass found: the
// description already memoized, the readout's current tooltip, and the cell's
// fallback sentence. Reports whether the description is newly discovered and
// so has to be written down before the stamp overwrites the title it came
// from.
func ledDescriptionFrom(dataHelp, title, fallback string) (string, bool) {
	if dataHelp != "" {
		return dataHelp, false
	}
	t := strings.TrimSpace(title)
	if t == "" || strings.Contains(t, sep+"LED readout") {
		return fallback, false // nothing authored, or already stamped by an earlier pass
	}
	return t, true
}
