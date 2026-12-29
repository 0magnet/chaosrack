package rackhost

import (
	"strconv"

	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// flowKnown reports whether key is a flow, Custom's as this rack has it.
func (r *Rack) flowKnown(key string) (known bool) {
	r.params.Use(func() { known = dynamics.HasFlow(key) })
	return known
}

// addFlowParams adds the flows' constants to the rack's controls: σ, ρ and β
// of the Lorenz system and the rest, the values the integrator reads. The
// page builds a model's knobs only when the model is first chosen, so the
// catalog has few of them; the native rack can set every one, and the model
// redraws with it.
func (r *Rack) addFlowParams() {
	r.flow = map[string]dynamics.Param{}
	for _, mode := range dynamics.ParamModes() {
		for _, p := range dynamics.Params(mode) {
			if p.Value == nil {
				continue
			}
			r.flow[p.ID] = p
			if _, have := r.byID[p.ID]; have {
				continue
			}
			r.byID[p.ID] = len(r.ctls)
			r.ctls = append(r.ctls, racktui.Control{
				ControlInfo: controlspec.ControlInfo{
					ID: p.ID, Label: p.Label, Module: modelModule,
					Min: float64(p.Min), Max: float64(p.Max), Step: float64(p.Step), Def: float64(p.Def),
				},
				Value: strconv.FormatFloat(float64(r.params.Value(p.Value)), 'g', -1, 32),
			})
		}
	}
	r.flowDials = make([]flowDial, 0, len(r.flow))
	for id, p := range r.flow {
		r.flowDials = append(r.flowDials, flowDial{id: id, control: r.byID[id], constant: p.Value})
	}
}

// flowDial is a constant's control, by its place in the rack's, with the number its
// text was last read as.
type flowDial struct {
	id       string
	control  int
	constant *float32
	text     string
	number   float32
	numeric  bool
}

// read is the number text says, parsed only when it is not what it was last.
func (d *flowDial) read(text string) (float32, bool) {
	if text != d.text {
		_, err := strconv.ParseFloat(text, 32)
		n, _ := strconv.ParseFloat(text, 64) //nolint:errcheck // err has it
		d.text, d.number, d.numeric = text, float32(n), err == nil
	}
	return d.number, d.numeric
}
