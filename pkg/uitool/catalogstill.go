//go:build !js

package uitool

import (
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/manual"
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// catalogStill puts the displays of cat that read what the page does by itself at rest,
// so that two recordings of one rack are the same. The native rack sets them itself.
func catalogStill(cat *rackcatalog.Catalog) {
	sel := catalogSelector(cat.Controls)
	name := cat.Picture.Ctls[sel.ID]
	p := *cat.Picture
	p.Gen = 1
	p.Items = itemsStill(p.Items, sel.Value, name)
	// Auto-rotate turns the model about Y. The other two angles are where the
	// knobs stand: the page gives one pose as either of two sets of angles.
	rests := map[string]string{"pong-pad-r": "0", "view-angle-y": "0"} // Pong plays its right paddle itself
	for _, axis := range []string{"x", "y", "z"} {
		box, ok := p.Ctls["rotation-controls-"+axis]
		i := turnPointer(p.Items, box)
		if !ok || i < 0 {
			continue
		}
		if axis != "y" {
			rests["view-angle-"+axis] = strconv.FormatFloat(*p.Items[i].Angle, 'f', -1, 64)
			continue
		}
		c, at := *p.Items[i], 0.0
		c.Angle, p.Items[i] = &at, &c
		for i, it := range p.Items {
			if rackcatalog.InRegion(it, box) && it.FontFace == "dseg" && strings.HasSuffix(it.Text, "°") {
				p.Items[i] = itemTexted(it, "000°")
			}
		}
	}
	cat.Picture = &p
	for model, b := range cat.Banks {
		c := *b
		c.Items = itemsStill(b.Items, model, name)
		cat.Banks[model] = &c
	}
	cat.Controls = slices.Clone(cat.Controls)
	sweepStill(cat)
	for i, c := range cat.Controls {
		if v, ok := rests[c.ID]; ok {
			cat.Controls[i].Value = v
		}
	}
}

// sweepStill makes Bifurcation's SWEEP that of no flow: on the page it is of the
// last one chosen before it, which here is only the recording's way there.
func sweepStill(cat *rackcatalog.Catalog) {
	for i, c := range cat.Controls {
		if c.ID == sweepID {
			cat.Controls[i].Options, cat.Controls[i].Labels = nil, nil
		}
	}
	for _, b := range cat.Banks {
		bays := maps.Clone(b.Manual)
		for bay, pages := range bays {
			pages = slices.Clone(pages)
			for i := range pages {
				pages[i].Cells = slices.Clone(pages[i].Cells)
				for j, cell := range pages[i].Cells {
					if slices.Contains(cell.Keys, sweepID) {
						pages[i].Cells[j].Tip = manual.Text(sweepID + "-cell")
					}
				}
			}
			bays[bay] = pages
		}
		b.Manual = bays
	}
}

const sweepID = "bif-sweep"

// turnPointer is the index of the pointer of the angle knob in box, which is the
// widest there, or -1.
func turnPointer(items []*rackpic.Item, box [4]float64) int {
	found := -1
	for i, it := range items {
		if it.Pointer() && rackcatalog.InRegion(it, box) && (found < 0 || it.W > items[found].W) {
			found = i
		}
	}
	return found
}

// itemsStill is items with the live displays at rest. The items are model's, and
// name is the MODEL knob's box, whose display has a long name run through it.
func itemsStill(items []*rackpic.Item, model string, name [4]float64) []*rackpic.Item {
	out := make([]*rackpic.Item, len(items))
	var dark *rackpic.Item
	for i, it := range items {
		out[i] = itemStill(it, model, name)
		if it == nil || !readoutsLive[model] || it.Mark != "mro" {
			continue
		}
		// Nothing is drawn of a display's lit dots, but the box round them is as
		// wide as the reading: it is that of the dark dots before them.
		if it.Opacity != 0 {
			dark = it
		} else if dark != nil && it.Text == "" && it.Fill == nil {
			c := *it
			c.X, c.Y, c.W, c.H = dark.X, dark.Y, dark.W, dark.H
			out[i], dark = &c, nil
		}
	}
	return out
}

// readoutsLive are the models with a reading beside the monitor that never rests
// or is not finished when the picture is taken.
var readoutsLive = map[string]bool{"custom": true, "takens": true, "coupled": true}

var (
	digits = regexp.MustCompile(`[0-9]`)
	// readingsLive are the titles of the displays whose digits never rest.
	readingsLive = regexp.MustCompile(`^[0-9.a-z]+ · Timing / `)
	// exponentLive is the exponent on the screen of the monitor, measured without end:
	// it moves for as long as a flow runs, and the more so on a slow machine.
	exponentLive = regexp.MustCompile(`^[+-][0-9]+\.[0-9]{2}$`)
)

func itemStill(it *rackpic.Item, model string, name [4]float64) *rackpic.Item {
	switch {
	case it == nil:
	case it.FontFace == "dmd" && it.Vertical == 0 && rackcatalog.InRegion(it, name):
		return itemTexted(it, namesAtRest(it.Text, model, it.DotChars))
	case it.FontFace != "" && readingsLive.MatchString(it.Title):
		return itemTexted(it, readingAtRest(it.Text))
	case it.Title == "" && it.Mark == "" && it.DotChars == 0 && exponentLive.MatchString(it.Text):
		return itemTexted(it, "--")
	case model == "coupled" && strings.HasPrefix(it.Title, "How far apart the two are") && digits.MatchString(it.Text):
		return itemTexted(it, "00.0")
	case model == "custom" && it.Mark == "led lyap-led":
		return itemTexted(it, "measurin") // a typed system takes seconds
	case model == "custom" && it.Mark == "led lyap-verdict":
		return itemTexted(it, "")
	case model == "takens" && it.Mark == "mro" && strings.HasPrefix(it.Title, "Measured embedding"):
		return itemTexted(it, "τ-- m-")
	}
	return it
}

// readingAtRest is a reading at zero, as wide as it is when frames are quick: one of
// a tenth of a second or more takes a digit more.
func readingAtRest(text string) string {
	zero := digits.ReplaceAllString(text, "0")
	for _, whole := range []string{"000.00", "0000.0"} {
		if zero == whole {
			return zero[1:]
		}
	}
	return zero
}

func itemTexted(it *rackpic.Item, text string) *rackpic.Item {
	if it.Text == text {
		return it
	}
	c := *it
	c.Text = text
	return &c
}

// namesAtRest is nameAtRest for the MODEL knob's display with model on, which has the
// name of the first of its set where it is of one.
func namesAtRest(text, model string, n int) string {
	for _, name := range []string{model, setFirst(model)} {
		if still := nameAtRest(text, attractor.ModelLabel(name), n); still != text {
			return still
		}
	}
	return text
}

// setFirst is the first of the set of published flows or maps model is in, or model.
func setFirst(model string) string {
	set := ""
	for _, f := range dynamics.NamedFlows {
		if f.Key == model {
			set = f.Set
		}
	}
	for _, m := range dynamics.NamedMaps {
		if m.Key == model {
			set = m.Set
		}
	}
	if set == "" {
		return model
	}
	for _, f := range dynamics.NamedFlows {
		if f.Set == set {
			return f.Key
		}
	}
	for _, m := range dynamics.NamedMaps {
		if m.Set == set {
			return m.Key
		}
	}
	return model
}

// nameAtRest is what a display of n characters shows of a name before it runs, when
// text is what it showed some way along. Any other text stays.
func nameAtRest(text, name string, n int) string {
	loop := []rune(attractor.DisplayText(name))
	if n <= 0 || len(loop) <= n {
		return text
	}
	loop = append(loop, []rune("   ")...)
	window := func(at int) string {
		out := make([]rune, n)
		for i := range out {
			out[i] = loop[(at+i)%len(loop)]
		}
		return strings.TrimRight(string(out), " ")
	}
	for at := range loop {
		if window(at) == text {
			return window(0)
		}
	}
	return text
}
