//go:build !js

package uitool

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/rackpic"
)

// The canvas-only rack under a finger: it has no elements to ask, so the
// MODEL cell is found where the catalog has it, and what a finger chose is
// read from the settings the rack keeps.

// canvasModelID is the MODEL selector.
const canvasModelID = "bay-visual-0-sel-all"

// canvasModelJS is the model the canvas-only rack last kept.
const canvasModelJS = `(JSON.parse(localStorage.getItem('chaosrack.canvas.controls')||'{}')['` + canvasModelID + `']||'')`

// canvasModelCell is the MODEL cell on the screen, in the page's pixels.
type canvasModelCell struct {
	knob, small, upper, lower dragsPoint
	radius                    float64 // the large knob's
	options                   []string
}

// canvasModelCellOf finds the cell on a screen w by h: the panel is as wide
// as the screen less its scrollbar, under the model's 35 percent.
func canvasModelCellOf(w, h float64) (canvasModelCell, error) {
	cat, err := rackcatalog.Load()
	if err != nil {
		return canvasModelCell{}, err
	}
	box := cat.Picture.Ctls[canvasModelID]
	k := (w - 4) / cat.Picture.W
	at := func(it *rackpic.Item) dragsPoint {
		return dragsPoint{(it.X + it.W/2) * k, math.Floor(h*0.35) + (it.Y+it.H/2)*k}
	}
	var cell canvasModelCell
	for _, it := range cat.Picture.Items {
		if it == nil || it.X < box[0] || it.X+it.W > box[0]+box[2] || it.Y < box[1] || it.Y+it.H/2 > box[1]+box[3] {
			continue
		}
		switch {
		case it.Mark == "stepknob":
			cell.small = at(it)
		case it.Fill != nil && it.Round != 0 && it.W/2*k > cell.radius && it.W > 30:
			cell.knob, cell.radius = at(it), it.W/2*k
		case it.FontFace == "dmd" && it.Vertical == 0 && it.Y < box[1]+box[3]/2:
			cell.upper = at(it)
		case it.FontFace == "dmd" && it.Vertical == 0:
			cell.lower = at(it)
		}
	}
	for i := range cat.Controls {
		if cat.Controls[i].ID == canvasModelID {
			cell.options = cat.Controls[i].Options
		}
	}
	if none := (dragsPoint{}); cell.radius == 0 || cell.small == none || cell.upper == none || cell.lower == none || len(cell.options) == 0 {
		return cell, fmt.Errorf("the catalog has no MODEL cell")
	}
	return cell, nil
}

// canvasModelKept waits for the settings to be kept and is the model in them.
func (d *dragsCheck) canvasModelKept() string {
	time.Sleep(2800 * time.Millisecond)
	return d.text(canvasModelJS)
}

// canvasModelComes is canvasModelKept once it is one that right takes, or what it is
// after a while: a busy rack keeps its settings later.
func (d *dragsCheck) canvasModelComes(right func(model string) bool) string {
	now := d.canvasModelKept()
	for tries := 0; tries < 6 && !right(now); tries++ {
		now = d.canvasModelKept()
	}
	return now
}

// wobbleTap is a tap whose finger wanders a few pixels.
func (d *dragsCheck) wobbleTap(p dragsPoint) {
	d.touch("touchStart", p)
	for _, o := range []dragsPoint{{3, 0}, {4, 3}, {-1, 4}, {-3, 0}, {1, -3}} {
		d.touch("touchMove", dragsPoint{p.x + o.x, p.y + o.y})
		time.Sleep(20 * time.Millisecond)
	}
	d.touch("touchEnd")
	time.Sleep(400 * time.Millisecond)
}

func (d *dragsCheck) touchesCanvas(name string) {
	w, h := float64(d.screen[0]), float64(d.screen[1])
	cell, err := canvasModelCellOf(w, h)
	if err != nil {
		d.expect(false, name+": "+err.Error())
		return
	}
	shot := func(what string) { d.picture(strings.ReplaceAll(name, " ", "-") + "-" + what) }
	index := func(model string) int { return slices.Index(cell.options, model) }
	shot("rest")
	was := d.canvasModelKept()
	fmt.Printf("     the MODEL cell's large knob is %.0f pixels wide, its displays at %.0f,%.0f and %.0f,%.0f\n", 2*cell.radius, cell.upper.x, cell.upper.y, cell.lower.x, cell.lower.y)
	for _, tap := range []struct {
		where string
		p     dragsPoint
	}{
		{"upper display", cell.upper}, {"middle", cell.knob}, {"edge", dragsPoint{cell.knob.x, cell.knob.y - cell.radius + 1}},
		{"lower display", cell.lower}, {"small knob", cell.small},
	} {
		d.wobbleTap(tap.p)
		shot("list-" + strings.ReplaceAll(tap.where, " ", "-"))
		now := d.canvasModelKept()
		d.expect(now == was, fmt.Sprintf("%s: a wobbling tap on the %s chooses nothing, %s to %s", name, tap.where, was, now))
		// Outside the list, on the panel's far side.
		d.tap(dragsPoint{w - 30, h * 0.6})
	}

	// A finger 40 pixels down the small knob passes three models.
	down := func(to float64) {
		d.touch("touchStart", cell.small)
		d.slide([]dragsPoint{cell.small}, []dragsPoint{{cell.small.x, cell.small.y + to}})
		d.touch("touchEnd")
	}
	down(40)
	want := cell.options[index(was)+3]
	is := func(model string) bool { return model == want }
	now := d.canvasModelComes(is)
	d.expect(now == want, fmt.Sprintf("%s: the small knob dragged 40 pixels down goes from %s to %s, want %s", name, was, now, want))
	was = now
	down(-28)
	want = cell.options[index(was)-2]
	now = d.canvasModelComes(is)
	d.expect(now == want, fmt.Sprintf("%s: and 28 up from %s to %s, want %s", name, was, now, want))

	starts := func(model string) (category int) {
		last := ""
		for _, o := range cell.options[:index(model)+1] {
			if c := attractor.ModelCategory(o); c != last {
				last = c
				category++
			}
		}
		return category
	}
	was = now
	arc := detentDeg(float64(len(attractor.Catalog())+1), cell.radius)
	d.arc(cell.knob, cell.radius-1, 0, 2.4*arc*math.Pi/180)
	now = d.canvasModelComes(func(model string) bool { return starts(model)-starts(was) == 2 })
	d.expect(starts(now)-starts(was) == 2, fmt.Sprintf("%s: the large knob turned two detents of %.0f degrees goes from %s to %s", name, arc, was, now))
	shot("turned")
	was = now
	d.canvasTurnOff(cell, 0, -arc)
	now = d.canvasModelComes(func(model string) bool { return starts(model)-starts(was) == -4 })
	d.expect(starts(now)-starts(was) == -4, fmt.Sprintf("%s: a turn back that slides off the knob goes on, %s to %s", name, was, now))
	shot("turned-back")
}

// canvasTurnOff turns the large knob two detents of arc on the knob and two more
// with the finger off it.
func (d *dragsCheck) canvasTurnOff(cell canvasModelCell, from, arc float64) {
	at := func(deg, r float64) dragsPoint {
		s, c := math.Sincos(deg * math.Pi / 180)
		return dragsPoint{cell.knob.x + r*c, cell.knob.y + r*s}
	}
	r := cell.radius - 1
	d.touch("touchStart", at(from, r))
	for turned := 0.0; turned <= 4.5; turned += 1.0 / 8 {
		if turned > 2.2 {
			r = math.Min(cell.radius+40, r+8)
		}
		d.touch("touchMove", at(from+turned*arc, r))
		time.Sleep(20 * time.Millisecond)
	}
	d.touch("touchEnd")
	time.Sleep(300 * time.Millisecond)
}
