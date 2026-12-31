//go:build !js

package uitool

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/controlhand"
)

// The page's MODEL cell under a finger: a tap opens the list of the
// categories or of the models, a turn of each knob steps it, and the model
// follows the finger's rest.

// modelCellJS finds the MODEL cell's parts, and counts the models drawn.
const modelCellJS = `(function(){
  var p=document.getElementById('` + canvasModelID + `'),c=p.closest('.catcell');
  window.__pick=p;window.__cat=document.getElementById('bay-visual-0-cat');window.__sel=document.getElementById('bay-visual-0-sel');
  window.__knob=c.querySelector('.knobsel');window.__small=c.querySelector('.stepknob');window.__name=c.querySelector('.legendpick');
  window.__upper=c.querySelector('.punit-top .ledpickwrap');window.__lower=c.querySelector('.u-name');window.__drawn=0;
  window.__early=0;window.__moved=-1e9;
  document.addEventListener('pointermove',function(e){if(e.isTrusted)__moved=performance.now()},true);
  document.getElementById('mode-select').addEventListener('change',function(){__drawn++;if(!__up&&performance.now()-__moved<170)__early++});
  window.__up=true;document.addEventListener('pointerdown',function(){__up=false},true);document.addEventListener('pointerup',function(){__up=true},true);
  window.__under=null;document.addEventListener('pointerdown',function(e){var s=e.target.closest('select');__under=s},true);
  c.scrollIntoView({block:'center',inline:'center'});
  window.__open=function(){return !!document.querySelector(".panel-list")||[].some.call(document.querySelectorAll(".optshade"),function(l){return l.getClientRects().length>0})||[].some.call(document.querySelectorAll('select'),function(s){try{return s.matches(':open')}catch(e){return false}})};
})()`

// modelPosition is where the MODEL list stands, and modelName what it says.
func (d *dragsCheck) modelPosition() int { return int(d.number(`__pick.selectedIndex`)) }

func (d *dragsCheck) modelName() string {
	return d.text(`document.getElementById('mode-select').value`)
}

// detentDeg is the turn of a step on a ring r pixels in radius with n stops
// (pkg/controlhand FingerDetentDeg).
func detentDeg(n, r float64) float64 {
	return math.Max(360/n, math.Min(45, 6/r*180/math.Pi))
}

// boxMiddle is the middle of the element js finds.
func (d *dragsCheck) boxMiddle(js string) dragsPoint {
	l, t, w, h := d.boxOf(js)
	return dragsPoint{l + w/2, t + h/2}
}

func (d *dragsCheck) touchesModel(name string) {
	d.c.Eval(modelCellJS)
	time.Sleep(500 * time.Millisecond)
	_, _, w, _ := d.boxOf(`__knob`)
	middle, r, small := d.boxMiddle(`__knob`), w/2, d.boxMiddle(`__small`)
	upper, lower := d.boxMiddle(`__upper`), d.boxMiddle(`__lower`)
	_, _, w, h := d.boxOf(`__lower`)
	_, _, sw, _ := d.boxOf(`__small`)
	fmt.Printf("     the MODEL cell's large knob is %.0f pixels wide, its small one %.0f, its displays %.0f by %.0f\n", 2*r, sw, w, h)
	shot := func(what string) { d.picture(strings.ReplaceAll(name, " ", "-") + "-" + what) }
	shot("rest")

	was := d.modelName()
	for _, tap := range []struct {
		where string
		p     dragsPoint
		of    string // the select whose options the list has
	}{
		{"upper display", upper, `__cat`}, {"under the upper display", dragsPoint{upper.x, upper.y + h/2 + 3}, `__cat`},
		{"middle", middle, `__pick`}, {"edge of the knob", dragsPoint{middle.x, middle.y - r + 1.5}, `__pick`},
		{"lower display", lower, `__pick`}, {"over the lower display", dragsPoint{lower.x, lower.y - h/2 - 3}, `__pick`},
		{"small knob", small, `__pick`}, {"beside the small knob", dragsPoint{small.x - 2, small.y - sw/2 - 3}, `__pick`},
		{"name", d.boxMiddle(`__name`), `__pick`},
	} {
		d.wobbleTap(tap.p)
		opened := d.within(2*time.Second, `__open()`)
		shot("list-" + strings.ReplaceAll(tap.where, " ", "-"))
		d.expect(opened, fmt.Sprintf("%s: a wobbling tap, %s, opens a list", name, tap.where))
		d.expect(d.yes(`!!__under&&__under.options.length===`+tap.of+`.options.length`), fmt.Sprintf("%s: of the %v that %s has, %v", name, d.c.Eval(tap.of+`.options.length`), tap.of, d.c.Eval(`__under&&__under.options.length`)))
		d.expect(d.modelName() == was, fmt.Sprintf("%s: and chooses nothing, %s to %s", name, was, d.modelName()))
		d.escape()
	}

	choose := func(from, value string) {
		d.c.Eval(`(function(){var l=` + from + `;if(!l)return;l.dispatchEvent(new PointerEvent('pointerdown',{bubbles:true,pointerType:'touch'}));l.dispatchEvent(new PointerEvent('pointerup',{bubbles:true,pointerType:'touch'}));l.value='` + value + `';l.dispatchEvent(new Event('change',{bubbles:true}))})()`)
	}
	choose(`__upper.querySelector('select:last-child')`, "Maps")
	d.expect(d.within(5*time.Second, `document.getElementById('mode-select').value==='henon'`), name+": Maps chosen from the categories draws its first, "+d.modelName())
	choose(`__small.querySelector('select')`, "clifford")
	d.expect(d.within(5*time.Second, `document.getElementById('mode-select').value==='clifford'`), name+": the model chosen from its list is drawn, "+d.modelName())
	time.Sleep(time.Second)

	turned := func(what string, steps int, at func() int, turn func()) {
		from := at()
		d.c.Eval(`window.__drawn=__early=0`)
		turn()
		time.Sleep(1200 * time.Millisecond)
		d.expect(at()-from == steps, fmt.Sprintf("%s: %s goes %d, want %d", name, what, at()-from, steps))
		d.expect(d.number(`__early`) == 0, fmt.Sprintf("%s: and draws %v models, %v of them while it still turned", name, d.c.Eval(`__drawn`), d.c.Eval(`__early`)))
		d.expect(!d.yes(`__open()`), name+": and opens no list")
	}
	category := func() int { return int(d.number(`__cat.selectedIndex`)) }
	drag := func(to float64) func() {
		return func() {
			d.touch("touchStart", small)
			d.slide([]dragsPoint{small}, []dragsPoint{{small.x, small.y + to}})
			d.touch("touchEnd")
		}
	}
	turned("the small knob dragged 40 pixels down", 3, d.modelPosition, drag(40))
	turned("and up", -3, d.modelPosition, drag(-40))
	// From the top: at the right a browser gives a finger to the buttons there.
	const fromTop = -90.0
	arc := detentDeg(controlhand.ModelDetents, r)
	turned(fmt.Sprintf("the large knob turned 2.4 detents of %.0f degrees", arc), 2, d.modelPosition, func() { d.arcSteps(middle, r-1, fromTop, 2.4*arc, 7) })
	shot("turned")
	turned("a turn that slides off the knob", 4, d.modelPosition, func() { d.canvasTurnOff(canvasModelCell{knob: middle, radius: r}, fromTop, arc) })
	turned("and back", -6, d.modelPosition, func() { d.arcSteps(middle, r-1, fromTop, -6.4*arc, 20) })

	// A mouse on the same page turns it and opens no list.
	for _, held := range []struct {
		what string
		from float64 // the middle
		at   func() int
	}{{"the models", r - 3, d.modelPosition}, {"the categories by the cap", 4, category}} {
		at := held.at()
		d.mouse("mousePressed", dragsPoint{middle.x + held.from, middle.y})
		d.mouse("mouseMoved", dragsPoint{middle.x + r - 3, middle.y})
		d.mouse("mouseMoved", dragsPoint{middle.x + (r-3)*0.7, middle.y + (r-3)*0.7})
		d.mouse("mouseReleased", dragsPoint{middle.x + (r-3)*0.7, middle.y + (r-3)*0.7})
		time.Sleep(800 * time.Millisecond)
		d.expect(!d.yes(`__open()`) && held.at() > at, fmt.Sprintf("%s: a mouse turns %s from %d to %d and opens no list", name, held.what, at, held.at()))
	}
}

// arcSteps takes one finger deg round middle from a bearing, r out, in moves each
// far enough to be a finger that goes on.
func (d *dragsCheck) arcSteps(middle dragsPoint, r, from, deg float64, moves int) {
	for m := range moves + 1 {
		s, c := math.Sincos((from + deg*float64(m)/float64(moves)) * math.Pi / 180)
		kind := "touchMove"
		if m == 0 {
			kind = "touchStart"
		}
		d.touch(kind, dragsPoint{middle.x + r*c, middle.y + r*s})
	}
	d.touch("touchEnd")
}

// mouse sends one event of the mouse's left button.
func (d *dragsCheck) mouse(kind string, p dragsPoint) {
	if _, err := d.c.Call("Input.dispatchMouseEvent", map[string]any{"type": kind, "x": p.x, "y": p.y, "button": "left", "buttons": 1, "clickCount": 1}); err != nil {
		d.expect(false, kind+": "+err.Error())
	}
}

// escape presses Escape, which closes a list.
func (d *dragsCheck) escape() {
	for _, kind := range []string{"rawKeyDown", "keyUp"} {
		if _, err := d.c.Call("Input.dispatchKeyEvent", map[string]any{"type": kind, "key": "Escape", "code": "Escape", "windowsVirtualKeyCode": 27}); err != nil {
			d.expect(false, "Escape: "+err.Error())
		}
	}
	time.Sleep(300 * time.Millisecond)
}
