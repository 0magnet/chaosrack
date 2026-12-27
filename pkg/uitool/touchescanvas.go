//go:build !js

package uitool

import (
	"fmt"
	"math"
	"strings"
	"time"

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
	knob, readout dragsPoint
	inner, outer  float64 // the rings' radii
	options       []string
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
		if it == nil || it.Fill == nil || it.X < box[0] || it.X+it.W > box[0]+box[2] || it.Y < box[1] || it.Y+it.H/2 > box[1]+box[3] {
			continue
		}
		switch {
		case it.Round != 0 && it.W > 30:
			cell.knob = at(it)
			if cell.outer == 0 {
				cell.outer = it.W / 2 * k
			}
			cell.inner = it.W / 2 * k
		case it.FontFace == "dmd" && it.Vertical == 0:
			cell.readout = at(it)
		}
	}
	for i := range cat.Controls {
		if cat.Controls[i].ID == canvasModelID {
			cell.options = cat.Controls[i].Options
		}
	}
	if cell.outer == 0 || cell.readout == (dragsPoint{}) || len(cell.options) == 0 {
		return cell, fmt.Errorf("the catalog has no MODEL cell")
	}
	return cell, nil
}

// canvasModelKept waits for the settings to be kept and is the model in them.
func (d *dragsCheck) canvasModelKept() string {
	time.Sleep(2800 * time.Millisecond)
	return d.text(canvasModelJS)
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

// canvasRow is where a list open on option at has the row of the next.
func (cell canvasModelCell) canvasRow(h float64) dragsPoint {
	top := math.Floor(h*0.35) + 8
	return dragsPoint{cell.knob.x, (top+h-20-8)/2 + 44}
}

func (d *dragsCheck) touchesCanvas(name string) {
	w, h := float64(d.screen[0]), float64(d.screen[1])
	cell, err := canvasModelCellOf(w, h)
	if err != nil {
		d.expect(false, name+": "+err.Error())
		return
	}
	shot := func(what string) { d.picture(strings.ReplaceAll(name, " ", "-") + "-" + what) }
	index := func(model string) int {
		for i, o := range cell.options {
			if o == model {
				return i
			}
		}
		return -1
	}
	shot("rest")
	was := d.canvasModelKept()
	fmt.Printf("     the MODEL knob is %.0f pixels wide, its inner ring %.0f, its display %.0f,%.0f\n", 2*cell.outer, 2*cell.inner, cell.readout.x, cell.readout.y)
	for _, tap := range []struct {
		where string
		p     dragsPoint
	}{
		{"display", cell.readout}, {"middle", cell.knob}, {"inner ring", dragsPoint{cell.knob.x + cell.inner - 2, cell.knob.y}},
		{"outer ring", dragsPoint{cell.knob.x, cell.knob.y - cell.outer + 1}},
	} {
		d.wobbleTap(tap.p)
		shot("list-" + strings.ReplaceAll(tap.where, " ", "-"))
		now := d.canvasModelKept()
		d.expect(now == was, fmt.Sprintf("%s: a wobbling tap on the %s chooses nothing, %s to %s", name, tap.where, was, now))
		// Outside the list, on the panel's far side.
		d.tap(dragsPoint{w - 30, h * 0.6})
	}

	list := dragsPoint{cell.knob.x, h * 0.85}
	d.tap(cell.readout)
	time.Sleep(time.Second)
	d.touch("touchStart", list)
	d.slide([]dragsPoint{list}, []dragsPoint{{list.x, list.y - 200}})
	d.touch("touchEnd")
	shot("list-swiped")
	now := d.canvasModelKept()
	d.expect(now == was, fmt.Sprintf("%s: a swipe on the list chooses nothing, %s to %s", name, was, now))
	d.tap(dragsPoint{w - 30, h * 0.6})
	d.tap(cell.readout)
	time.Sleep(time.Second)
	d.tap(cell.canvasRow(h))
	want := cell.options[index(was)+1]
	now = d.canvasModelKept()
	d.expect(now == want, fmt.Sprintf("%s: the row under %s is taken, %s", name, was, now))
	was = now

	arc := math.Min(45, 6/cell.inner*180/math.Pi)
	d.arc(cell.knob, cell.inner-1, 0, 3.5*arc*math.Pi/180)
	want, now = cell.options[index(was)+3], d.canvasModelKept()
	d.expect(now == want, fmt.Sprintf("%s: the inner ring turned three detents of %.0f degrees goes from %s to %s, want %s", name, arc, was, now, want))
	was = now
	d.canvasTurnOff(cell, arc)
	want, now = cell.options[index(was)+4], d.canvasModelKept()
	d.expect(now == want, fmt.Sprintf("%s: a turn that slides off the knob goes on, %s to %s, want %s", name, was, now, want))
	was = now
	d.arc(cell.knob, cell.outer, 0, 1.4*math.Max(360.0/11, math.Min(45, 6/cell.outer*180/math.Pi))*math.Pi/180)
	now = d.canvasModelKept()
	d.expect(index(now) > index(was), fmt.Sprintf("%s: the outer ring goes on to the next category, %s to %s", name, was, now))
	shot("turned")
}

// canvasTurnOff turns the inner ring two detents on the knob and two more
// with the finger 60 pixels off it.
func (d *dragsCheck) canvasTurnOff(cell canvasModelCell, arc float64) {
	at := func(deg, r float64) dragsPoint {
		s, c := math.Sincos(deg * math.Pi / 180)
		return dragsPoint{cell.knob.x + r*c, cell.knob.y + r*s}
	}
	d.touch("touchStart", at(0, cell.inner-1))
	r := cell.inner - 1
	for deg := 0.0; deg <= 4.5*arc; deg += arc / 8 {
		if deg > 2.2*arc {
			r = math.Min(60, r+8)
		}
		d.touch("touchMove", at(deg, r))
		time.Sleep(20 * time.Millisecond)
	}
	d.touch("touchEnd")
	time.Sleep(300 * time.Millisecond)
}
