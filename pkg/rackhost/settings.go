package rackhost

import (
	"math"
	"slices"
	"strconv"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// nameSettings makes selectors of the controls whose positions have names. The
// page keeps a model's named dial as a slider, so the catalog has a number of
// it, and its display, its ring and its list had no names to show.
func (r *Rack) nameSettings() {
	r.settings = map[string]attractor.Setting{}
	for i := range r.ctls {
		c := &r.ctls[i]
		s := attractor.SettingOf(c.ID)
		if s.Names == nil && s.Short == nil {
			continue
		}
		r.settings[c.ID] = s
		if s.Names == nil || c.IsSelect || c.IsSwitch {
			continue
		}
		c.IsSelect, c.Labels, c.Options = true, slices.Clone(s.Names), nil
		for k := range s.Names {
			c.Options = append(c.Options, strconv.Itoa(k))
		}
		c.SelectDef = settingAt(c, c.Def)
		if v, err := strconv.ParseFloat(c.Value, 64); err == nil {
			c.Value = settingAt(c, v)
		}
	}
}

// settingAt is the position of c nearest v, as its value.
func settingAt(c *racktui.Control, v float64) string {
	return c.Options[min(max(int(math.Round(v)), 0), len(c.Options)-1)]
}

// settingNumbered reports whether c is a selector whose values are its
// positions' numbers, which a link or a hand at a prompt may write as 1.0.
func (r *Rack) settingNumbered(c *racktui.Control) bool {
	return c.IsSelect && len(c.Options) > 0 && r.settings[c.ID].Names != nil
}

// displayed is what the display of selector c says for value v: the short name
// of the option where it has one, or its label.
func (r *Rack) displayed(c *racktui.Control, v string) string {
	if s, ok := r.settings[c.ID]; ok {
		if text := s.Reading(slices.Index(c.Options, v)); text != "" {
			return text
		}
	}
	return labelOf(c, v)
}

// reading is what c's display ro says now. Called with r.mu held.
func (r *Rack) reading(ro readout, c *racktui.Control) string {
	if light, _ := r.cellLight(c.ID); light == 0 {
		return ""
	}
	switch {
	case c.ID == "sweep-lo" || c.ID == "sweep-hi":
		return r.sweepReading(c.Value)
	case c.ID == r.selector && c.Value != "":
		return r.modelName(r.familyShown(c.Value))
	case c.IsSelect:
		return dotsName(r.pic.Items[ro.item], r.displayed(c, c.Value))
	}
	return ro.show(c)
}

// dotsName is a selector's option as its display can write it: a dot-matrix one
// has a font of its own.
func dotsName(it *rackpic.Item, name string) string {
	if it.DotChars == 0 {
		return name
	}
	text := attractor.DotsName(name)
	if text == "" && name != "" {
		return "none"
	}
	return text
}
