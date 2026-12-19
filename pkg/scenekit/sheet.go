package scenekit

import (
	"fmt"
	"slices"
)

// Sheet is keyframes for a scene's controls, as a sync tracker keeps them
// (GNU Rocket, https://github.com/rocket/rocket): each control named in
// Tracks follows its keys instead of its knob. A scene carries one as an
// asset named by Plan.Keys, render takes one with --keys, and the page's
// key editor writes one.
type Sheet struct {
	// Beats says At counts beats, Beat.Count, and not seconds, In.T.
	Beats  bool             `json:"beats,omitempty"`
	Tracks map[string][]Key `json:"tracks"`
}

// Value is control name's value at t, and false when the sheet has no keys
// for it.
func (s *Sheet) Value(name string, t float64) (float64, bool) {
	if s == nil || len(s.Tracks[name]) == 0 {
		return 0, false
	}
	return Keys(t, s.Tracks[name]...), true
}

// curveNames are the Curves by name, as a sheet writes them.
var curveNames = []string{"smooth", "linear", "step", "ramp", "easeout", "exp"}

// String is the curve's name.
func (c Curve) String() string {
	if int(c) >= 0 && int(c) < len(curveNames) {
		return curveNames[c]
	}
	return fmt.Sprintf("curve(%d)", int(c))
}

// MarshalText writes the curve by its name.
func (c Curve) MarshalText() ([]byte, error) {
	if int(c) < 0 || int(c) >= len(curveNames) {
		return nil, fmt.Errorf("no curve %d", int(c))
	}
	return []byte(curveNames[c]), nil
}

// UnmarshalText reads a curve by its name.
func (c *Curve) UnmarshalText(b []byte) error {
	i := slices.Index(curveNames, string(b))
	if i < 0 {
		return fmt.Errorf("curve %q is not smooth, linear, step, ramp, easeout or exp", b)
	}
	*c = Curve(i)
	return nil
}
