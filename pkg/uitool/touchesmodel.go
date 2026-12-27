//go:build !js

package uitool

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// The page's MODEL knob under a finger: a tap opens the browser's list, a turn
// of each ring steps it by its angle, and the model follows the finger's rest.

// modelRingsJS finds the MODEL cell's parts, and counts the models drawn.
const modelRingsJS = `(function(){
  var p=document.getElementById('` + canvasModelID + `'),c=p.closest('.catcell');
  window.__pick=p;window.__inner=c.querySelector('.knob-inner');window.__outer=c.querySelector('.knob-ring');
  window.__display=c.querySelector('.selwrap');window.__drawn=0;
  window.__early=0;window.__moved=-1e9;
  document.addEventListener('pointermove',function(e){if(e.isTrusted)__moved=performance.now()},true);
  document.getElementById('mode-select').addEventListener('change',function(){__drawn++;if(!__up&&performance.now()-__moved<170)__early++});
  window.__up=true;document.addEventListener('pointerdown',function(){__up=false},true);document.addEventListener('pointerup',function(){__up=true},true);
  c.scrollIntoView({block:'center',inline:'center'});
  window.__open=function(){return !!document.querySelector(".panel-list")||[].some.call(document.querySelectorAll('select'),function(s){try{return s.matches(':open')}catch(e){return false}})};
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

func (d *dragsCheck) touchesModel(name string) {
	d.c.Eval(modelRingsJS)
	time.Sleep(500 * time.Millisecond)
	l, t, w, h := d.boxOf(`__inner`)
	_, _, ow, _ := d.boxOf(`__outer`)
	middle, inner, outer := dragsPoint{l + w/2, t + h/2}, w/2, ow/2
	l, t, w, h = d.boxOf(`__display`)
	display := dragsPoint{l + w/2, t + h/2}
	fmt.Printf("     the MODEL knob is %.0f pixels wide, its inner ring %.0f, its display %.0f by %.0f\n", 2*outer, 2*inner, w, h)
	shot := func(what string) { d.picture(strings.ReplaceAll(name, " ", "-") + "-" + what) }
	shot("rest")

	was := d.modelName()
	for _, tap := range []struct {
		where string
		p     dragsPoint
	}{
		{"display", display}, {"beside the display", dragsPoint{display.x - w/2 - 4, display.y}}, {"middle", middle},
		{"inner ring", dragsPoint{middle.x + inner - 2, middle.y}}, {"outer ring", dragsPoint{middle.x, middle.y - outer + 1.5}},
	} {
		d.c.Eval(`window.__mouse=[]`)
		d.wobbleTap(tap.p)
		opened := d.within(2*time.Second, `__open()`)
		d.expect(opened, fmt.Sprintf("%s: a wobbling tap, %s, opens the list", name, tap.where))
		d.expect(d.modelName() == was, fmt.Sprintf("%s: and chooses nothing, %s to %s", name, was, d.modelName()))
		d.escape()
	}

	d.c.Eval(`(function(){var l=document.querySelector('.catcell .knobtap');if(!l)return;l.dispatchEvent(new PointerEvent('pointerdown',{bubbles:true,pointerType:'touch'}));l.dispatchEvent(new PointerEvent('pointerup',{bubbles:true,pointerType:'touch'}));l.value='lorenz';l.dispatchEvent(new Event('change',{bubbles:true}))})()`)
	d.expect(d.within(5*time.Second, `document.getElementById('mode-select').value==='lorenz'`), name+": the model chosen from it is drawn, "+d.modelName())
	time.Sleep(time.Second)

	stops := d.number(`__pick.options.length`)
	turned := func(what string, steps int, turn func()) {
		at := d.modelPosition()
		d.c.Eval(`window.__drawn=__early=0`)
		turn()
		time.Sleep(1200 * time.Millisecond)
		now := d.modelPosition()
		d.expect(now-at == steps, fmt.Sprintf("%s: %s goes %d models, want %d", name, what, now-at, steps))
		d.expect(d.number(`__early`) == 0, fmt.Sprintf("%s: and draws %v models, %v of them while it still turned", name, d.c.Eval(`__drawn`), d.c.Eval(`__early`)))
		d.expect(!d.yes(`__open()`), name+": and opens no list")
	}
	arc := detentDeg(stops, inner)
	turned(fmt.Sprintf("the inner ring turned 3.5 detents of %.0f degrees", arc), 3, func() { d.arcSteps(middle, inner-1, 3.5*arc, 7) })
	turned("and back", -3, func() { d.arcSteps(middle, inner-1, -3.5*arc, 7) })
	turned("a turn that slides off the knob", 4, func() { d.canvasTurnOff(canvasModelCell{knob: middle, inner: inner}, arc) })
	const category = `__pick.selectedOptions[0].parentNode.label||''`
	ring := detentDeg(d.number(`document.getElementById('bay-visual-0-cat').options.length`), outer)
	from := d.text(category)
	d.arc(middle, outer-1, 0, 2.4*ring*math.Pi/180)
	time.Sleep(1200 * time.Millisecond)
	d.expect(from == "Attractors" && d.text(category) == "Solids", fmt.Sprintf("%s: the outer ring turned 2.4 detents of %.0f degrees goes from %s to %s", name, ring, from, d.text(category)))
	shot("turned")

	// Beside a printed category, which is a few pixels high.
	l, t, w, h = d.boxOf(`[].find.call(document.querySelectorAll('.catcell .knob-dial-lab'),function(l){return l.textContent==='maps'})`)
	d.wobbleTap(dragsPoint{l + w/2 - 3, t + h + 5})
	time.Sleep(800 * time.Millisecond)
	d.expect(d.text(category) == "Maps", name+": a tap just under maps goes to "+d.text(category))

	// A mouse on the same page has the knob as it was.
	at := d.modelPosition()
	d.mouse("mousePressed", dragsPoint{middle.x + inner - 3, middle.y})
	d.mouse("mouseMoved", dragsPoint{middle.x + (inner-3)*0.7, middle.y + (inner-3)*0.7})
	d.mouse("mouseReleased", dragsPoint{middle.x + (inner-3)*0.7, middle.y + (inner-3)*0.7})
	time.Sleep(800 * time.Millisecond)
	d.expect(!d.yes(`__open()`) && d.modelPosition() > at, fmt.Sprintf("%s: a mouse turns it from %d to %d and opens no list", name, at, d.modelPosition()))
}

// arcSteps takes one finger deg round middle, r out, in that many moves, each
// far enough to be a finger that goes on.
func (d *dragsCheck) arcSteps(middle dragsPoint, r, deg float64, moves int) {
	for m := range moves + 1 {
		s, c := math.Sincos(deg * float64(m) / float64(moves) * math.Pi / 180)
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
