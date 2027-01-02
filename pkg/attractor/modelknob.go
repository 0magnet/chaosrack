package attractor

// ModelKnob is one of a model's parameters: its control, its range, and how
// the control is drawn and used.
type ModelKnob struct {
	ID, Label           string // the control's id, which links and patches carry
	Def, Min, Max, Step float32

	// Names are the positions of a parameter whose values are a list of
	// settings rather than a quantity. Given them, the cell is built as a
	// labeled rotary switch reading its setting by name instead of a knob
	// reading a number — a modulus is a number, but "comet" is not the fourth
	// of anything.
	//
	// The value is still the same float behind the same hidden slider, so reset,
	// permalinks and audio modulation are untouched. Positions are the values
	// themselves, so a labeled parameter runs 0..n-1 in steps of one.
	Names []string
	// Ring is what actually fits around the dial, when Names do not. A cell is
	// a third of the module wide, so a label much past four characters runs into
	// its neighbors — the full name from Names stays on as the position's
	// tooltip, and the highlighted label is the readout (a seven-segment LED can
	// spell "whole" only as "bhoL").
	Ring []string

	// Top is where a count's laps end: a turn is Min to Max, and it goes on by whole
	// turns to here. 0 is a count with stops.
	Top float32

	Unswept  bool // the Grid's sweeps do not offer it (GridSweepParams)
	Quiet    bool // turning it rebuilds nothing: it is read anew every frame
	Unlinked bool // a link does not carry it
	Unrouted bool // the Mod matrix has no row for it (ModelUnrouted)
}

// modelKnob is a parameter that is a quantity.
func modelKnob(id, label string, def, lo, hi, step float32) ModelKnob {
	return ModelKnob{ID: id, Label: label, Def: def, Min: lo, Max: hi, Step: step}
}

// modelDial is a parameter whose positions are names, with ring around the
// dial, or the names themselves when it is nil.
func modelDial(id, label string, def float32, names, ring []string) ModelKnob {
	return ModelKnob{ID: id, Label: label, Def: def, Max: float32(len(names) - 1), Step: 1, Names: names, Ring: ring}
}
