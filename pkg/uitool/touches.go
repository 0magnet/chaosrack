//go:build !js

package uitool

// Subcommand touches: a tablet's fingers on the rack, at 1024x768 and at
// 768x1024. Three fingers play a chord and two glide apart, a finger turns a
// knob from on it and from beside it, bare panel scrolls, the title bar and
// the edges move and size the window, a tap elsewhere and Enter let a text
// field go, a list opens, a tap on the MODEL knob lists the models and a turn
// steps them, and two fingers size the rack. On the canvas-only
// rack (/canvas/) a tap lists the models and a turn steps them. The page with
// its panel on canvases (/hybrid/) has all that the page at / has, and what a
// finger does shows on them.
//
// The touches are the browser's own (Input.dispatchTouchEvent), in Chromium.
// What an iPad's WebKit does with them is not shown by this.
//
// Usage:
//
//	chaosrack uitool touches --serve ./chaosrack

import (
	"fmt"
	"math"
	"strings"
	"time"
)

var touchesOnly = fs.String("touches-only", "", "touches: the checks whose names begin so, all when empty")

var touchesPages = fs.String("touches-pages", "/ /hybrid/ /canvas/", "touches: the pages checked")

// touchesScreens are an iPad's screen, both ways round.
var touchesScreens = [][2]int{{1024, 768}, {768, 1024}}

// touchesWindowJS is the rack's window on the page, and touchesScrollJS the
// box in it that scrolls.
const (
	touchesWindowJS = `document.querySelector('.rack-window')`
	touchesScrollJS = `document.querySelector('.rack-window .rack-frame').parentElement.parentElement`
)

// touchesSetUpJS counts what the browser takes for its own, and finds knobs
// by the select or slider they turn.
const touchesSetUpJS = `(function(){
  window.__cancels=0;document.addEventListener('pointercancel',function(e){if(e.isTrusted)__cancels++},true);
  window.__mouse=[];document.addEventListener('mousedown',function(e){setTimeout(function(){__mouse.push([e.target,e.defaultPrevented])},0)},true);
  window.__scroll=function(){var s=` + touchesScrollJS + `;return s.scrollTop+','+s.scrollLeft};
})()`

// number is what js makes, or NaN.
func (d *dragsCheck) number(js string) float64 {
	if v, ok := d.c.Eval(js).(float64); ok {
		return v
	}
	return math.NaN()
}

func (d *dragsCheck) text(js string) string {
	s, _ := d.c.Eval(js).(string) //nolint:errcheck // nothing is the empty text
	return s
}

// seen scrolls the panel to have sel in its middle, and is where it is.
func (d *dragsCheck) seen(sel string) dragsPoint {
	d.c.Eval(fmt.Sprintf(`document.querySelector(%q).scrollIntoView({block:'center',inline:'center'})`, sel))
	time.Sleep(300 * time.Millisecond)
	return d.middleOf(sel)
}

// boxOf is the box of the element js names: its left, top, width and height.
func (d *dragsCheck) boxOf(js string) (l, t, w, h float64) {
	r := `(` + js + `).getBoundingClientRect()`
	return d.number(r + `.left`), d.number(r + `.top`), d.number(r + `.width`), d.number(r + `.height`)
}

// middleOf is the middle of the element sel names, which has to be there.
func (d *dragsCheck) middleOf(sel string) dragsPoint {
	p := d.c.EvalJSON(fmt.Sprintf(`(function(){var e=document.querySelector(%q);if(!e)return '{}';var r=e.getBoundingClientRect();return JSON.stringify({x:r.left+r.width/2,y:r.top+r.height/2})})()`, sel))
	x, okX := p["x"].(float64)
	y, okY := p["y"].(float64)
	d.expect(okX && okY && x > 0, sel+" is there to touch")
	return dragsPoint{x, y}
}

func (d *dragsCheck) tap(p dragsPoint) {
	d.touch("touchStart", p)
	time.Sleep(60 * time.Millisecond)
	d.touch("touchEnd")
	time.Sleep(500 * time.Millisecond)
}

// arc takes one finger round middle from angle from by turn radians, r out.
func (d *dragsCheck) arc(middle dragsPoint, r, from, turn float64) {
	at := func(a float64) dragsPoint {
		return dragsPoint{middle.x + r*math.Cos(a), middle.y + r*math.Sin(a)}
	}
	d.touch("touchStart", at(from))
	const steps = 14
	for s := 1; s <= steps; s++ {
		d.touch("touchMove", at(from+turn*float64(s)/steps))
		time.Sleep(25 * time.Millisecond)
	}
	d.touch("touchEnd")
	time.Sleep(300 * time.Millisecond)
}

// keysDownJS are the piano's held keys.
const keysDownJS = `[].map.call(document.querySelectorAll('#keys-bed .held'),function(e){return e.dataset.midi}).sort().join(' ')`

// pianoKey is the low end of a white key.
func (d *dragsCheck) pianoKey(midi int) dragsPoint {
	sel := fmt.Sprintf(`#keys-bed [data-midi="%d"]`, midi)
	p := d.middleOf(sel)
	_, _, _, h := d.boxOf(`document.querySelector('` + sel + `')`)
	return dragsPoint{p.x, p.y + 0.35*h}
}

func (d *dragsCheck) touchesKeys(name string) {
	d.seen(`#keys-bed [data-midi="64"]`)
	c, e, g := d.pianoKey(60), d.pianoKey(64), d.pianoKey(67)
	d.touch("touchStart", c)
	d.touch("touchStart", c, e)
	d.touch("touchStart", c, e, g)
	d.expect(d.within(3*time.Second, keysDownJS+`==='60 64 67'`), name+": three fingers hold a chord, held "+d.text(keysDownJS))
	d.expect(d.within(5*time.Second, `__loud()>0.003`), name+": and it sounds")
	// DevTools lifts all its fingers or none, so one's own end is sent.
	d.c.Eval(`(function(){var k=document.querySelector('#keys-bed [data-midi="64"]'),t=new Touch({identifier:1,target:k});k.dispatchEvent(new TouchEvent('touchend',{changedTouches:[t],bubbles:true,cancelable:true}))})()`)
	d.expect(d.within(2*time.Second, keysDownJS+`==='60 67'`), name+": one finger lifted leaves two keys, held "+d.text(keysDownJS))
	d.touch("touchEnd")
	d.expect(d.within(2*time.Second, keysDownJS+`===''`), name+": and none are held after")

	from := []dragsPoint{d.pianoKey(60), d.pianoKey(72)}
	d.touch("touchStart", from[0])
	d.touch("touchStart", from...)
	d.slide(from, []dragsPoint{d.pianoKey(55), d.pianoKey(77)})
	d.expect(d.yes(keysDownJS+`==='55 77'`), name+": two fingers glide apart, held "+d.text(keysDownJS))
	d.slide([]dragsPoint{d.pianoKey(55), d.pianoKey(77)}, []dragsPoint{d.pianoKey(55), d.pianoKey(55)})
	d.expect(d.yes(keysDownJS+`==='55'`), name+": two fingers on one key are one note, held "+d.text(keysDownJS))
	d.touch("touchEnd")
	d.expect(d.within(2*time.Second, keysDownJS+`===''`), name+": and it ends with them")

	d.seen(`#drm-pads [data-drum]`)
	d.c.Eval(`window.__hits=0;[].forEach.call(document.querySelectorAll('[data-drum]'),function(p){var a=p.animate;p.animate=function(){__hits++;return a.apply(this,arguments)}})`)
	pads := []dragsPoint{d.middleOf(`#drm-pads [data-drum]:nth-child(1)`), d.middleOf(`#drm-pads [data-drum]:nth-child(3)`)}
	d.touch("touchStart", pads...)
	d.touch("touchEnd")
	d.expect(d.yes(`__hits===2`), fmt.Sprintf("%s: two fingers strike two drums, %v struck", name, d.c.Eval(`__hits`)))
}

// touchesKnob turns the knob of sel, whose value value reads, and has the
// panel stay where it is.
func (d *dragsCheck) touchesKnob(name, sel, value string) {
	middle := d.seen(sel)
	_, _, w, _ := d.boxOf(`document.querySelector("` + sel + `")`)
	for _, at := range []struct {
		where string
		r     float64
	}{{"on its rim", 0.4 * w}, {"just beside it", w/2 + 7}} {
		was, scroll := d.text(value), d.text(`__scroll()`)
		d.c.Eval(`window.__cancels=0`)
		d.arc(middle, at.r, -2.4, 2)
		now := d.text(value)
		d.expect(now != was, fmt.Sprintf("%s: a finger %s turns it, %q to %q", name, at.where, was, now))
		d.expect(d.text(`__scroll()`) == scroll && d.yes(`__cancels===0`), fmt.Sprintf("%s: and the panel stays, %s to %s", name, scroll, d.text(`__scroll()`)))
	}
}

func (d *dragsCheck) touchesKnobs(name string) {
	d.c.Eval(`document.querySelector('#gen-freq,#tm-tempo').closest('.pcell').querySelector('.knob').id='touches-knob'`)
	d.touchesKnob(name+": knob", "#touches-knob", `String(document.querySelector('#gen-freq,#tm-tempo').value)`)
	d.seen("#radio-tune-hold .knob")
	stations := d.within(20*time.Second, `document.getElementById('radio-list').options.length>4`)
	if !stations {
		// No directory: stations of its own.
		d.c.Eval(`(function(){var l=document.getElementById('radio-list');for(var i=0;i<12;i++)l.add(new Option('s'+i,String(i)));l.selectedIndex=0})()`)
	}
	d.touchesKnob(name+": TUNE", "#radio-tune-hold .knob", `String(document.getElementById('radio-list').selectedIndex)`)

	d.c.Eval(`document.querySelector('#drm-lvl,#tm-lvl').closest('.pcell').querySelector('.knob').id='touches-other'`)
	d.c.Eval(`document.querySelector('#touches-knob').scrollIntoView({block:'center',inline:'center'})`)
	time.Sleep(300 * time.Millisecond)
}

func (d *dragsCheck) touchesScroll(name string) {
	d.seen(".sect-hdr")
	d.c.Eval(touchesScrollJS + `.scrollTop=300`)
	time.Sleep(200 * time.Millisecond)
	l, t, w, h := d.boxOf(touchesScrollJS)
	// Bare panel is where no control is, nor within a finger's reach of one.
	p := d.c.EvalJSON(fmt.Sprintf(`(function(){for(var y=%v;y<%v;y+=6)for(var x=%v;x<%v;x+=6){var ok=true;for(var i=0;i<9&&ok;i++){var e=document.elementFromPoint(x+(i%%3-1)*20,y+((i/3|0)-1)*20);ok=!!e&&!!e.closest('.rack-frame')&&!e.closest('.knob,.stepknob,button,input,select,canvas,label,.knobwrap,.knobstack,[data-midi],[data-drum]')}if(ok)return JSON.stringify({x:x,y:y})}return '{}'})()`, t+h*0.6, t+h-20, l+20, l+w-20))
	x, okX := p["x"].(float64)
	y, okY := p["y"].(float64)
	d.expect(okX && okY, name+": there is bare panel")
	from := dragsPoint{x, y}
	was := d.number(touchesScrollJS + `.scrollTop`)
	d.touch("touchStart", from)
	d.slide([]dragsPoint{from}, []dragsPoint{{x, y - 150}})
	d.touch("touchEnd")
	time.Sleep(600 * time.Millisecond)
	now := d.number(touchesScrollJS + `.scrollTop`)
	d.expect(now > was+80, fmt.Sprintf("%s: a swipe from bare panel scrolls it, %.0f to %.0f", name, was, now))
}

func (d *dragsCheck) touchesWindow(name string) {
	l, t, w, h := d.boxOf(touchesWindowJS)
	// Docked: the bar is the drawer's handle.
	bar := dragsPoint{l + w/3, t + 8}
	d.touch("touchStart", bar)
	d.slide([]dragsPoint{bar}, []dragsPoint{{bar.x, bar.y + 120}})
	d.touch("touchEnd")
	time.Sleep(time.Second)
	_, _, _, h1 := d.boxOf(touchesWindowJS)
	d.expect(math.Abs(h-h1-120) < 25, fmt.Sprintf("%s: a finger sizes the docked panel, %.0f to %.0f high", name, h, h1))

	fx, fy, fw, fh := d.boxOf(`[].find.call(document.querySelectorAll('.rack-window span'),function(e){return e.textContent==='⧉'})`)
	d.tap(dragsPoint{fx + fw/2, fy + fh + 6}) // a finger's width of it
	time.Sleep(700 * time.Millisecond)
	l, t, _, _ = d.boxOf(touchesWindowJS)
	d.expect(d.yes(`localStorage.getItem('wasmstuff-dock')==='float'`), name+": a tap beside the float button detaches it")

	bar = dragsPoint{l + w/3, t + 8}
	d.touch("touchStart", bar)
	d.slide([]dragsPoint{bar}, []dragsPoint{{bar.x + 150, bar.y + 40}})
	d.touch("touchEnd")
	time.Sleep(700 * time.Millisecond)
	l1, t1, _, _ := d.boxOf(touchesWindowJS)
	d.expect(math.Abs(l1-l-150) < 25, fmt.Sprintf("%s: a finger moves the window, %.0f,%.0f to %.0f,%.0f", name, l, t, l1, t1))

	l, t, w, h = d.boxOf(touchesWindowJS)
	edge := dragsPoint{l - 10, t + h/2}
	d.touch("touchStart", edge)
	d.slide([]dragsPoint{edge}, []dragsPoint{{edge.x - 80, edge.y}})
	d.touch("touchEnd")
	time.Sleep(700 * time.Millisecond)
	_, _, w1, _ := d.boxOf(touchesWindowJS)
	d.expect(math.Abs(w1-w-80) < 25, fmt.Sprintf("%s: a finger beside its edge sizes the window, %.0f to %.0f wide", name, w, w1))
	d.expect(d.yes(`__scroll()!==''&&visualViewport.scale===1`), name+": and the page is not zoomed")
	d.picture(strings.ReplaceAll(name, " ", "-") + "-window")
}

func (d *dragsCheck) touchesKeyboard(name string) {
	const field = `#tm-tempo-led`
	const active = `document.activeElement===document.querySelector('` + field + `')`
	at := d.seen(field)
	d.tap(at)
	d.expect(d.yes(active), name+": a tap on a readout is in it")
	d.tap(dragsPoint{float64(at.x), 40}) // the model
	d.expect(!d.yes(active), name+": a tap on the model lets it go")
	d.tap(at)
	d.expect(d.yes(active), name+": a tap is in it again")
	knob := d.middleOf(`#touches-tempo`)
	d.tap(knob)
	d.expect(!d.yes(active), name+": a knob touched lets it go")
	d.tap(at)
	for _, kind := range []string{"rawKeyDown", "keyUp"} {
		if _, err := d.c.Call("Input.dispatchKeyEvent", map[string]any{"type": kind, "key": "Enter", "code": "Enter", "windowsVirtualKeyCode": 13}); err != nil {
			d.expect(false, "Enter: "+err.Error())
		}
	}
	time.Sleep(300 * time.Millisecond)
	d.expect(!d.yes(active), name+": Enter lets it go")
}

// touchesUnlistedJS are the selectors with no list of their positions, by id.
const touchesUnlistedJS = `(function(){
  var listed=[].map.call(document.querySelectorAll('.ledpick:not(.knobtap)'),function(p){return p.previousElementSibling&&p.previousElementSibling.ledSel});
  return [].filter.call(document.querySelectorAll('.rack-frame .knobsel'),function(k){
    return k.knobSel&&listed.indexOf(k.knobSel)<0&&!(k.closest('.catcell')&&k.classList.contains('knob-inner'));
  }).map(function(k){return k.knobSel.id}).join(' ')})()`

func (d *dragsCheck) touchesLists(name string) {
	d.expect(d.yes(`!![].find.call(document.querySelectorAll('.knobsel'),function(k){return k.knobSel})`), name+": a knob says what it selects")
	un := d.text(touchesUnlistedJS)
	d.expect(un == "", name+": every selector has a list, without: "+un)
	d.c.Eval(`[].find.call(document.querySelectorAll('#radio-module .ledpick:not(.knobtap)'),function(){return true}).id='touches-list'`)
	at := d.seen("#touches-list")
	d.c.Eval(`window.__mouse=[]`)
	d.tap(at)
	if d.yes(`!!document.querySelector('.panel-canvas')`) {
		d.expect(d.yes(`!!document.querySelector('.panel-list')`), name+": a tap on a display opens the list on a canvas")
		d.escape()
		d.expect(d.yes(`!document.querySelector('.panel-list')`), name+": and Escape closes it")
	} else {
		d.expect(d.yes(`__mouse.some(function(m){return m[0].id==='touches-list'&&!m[1]})`), name+": a tap on a display's list is left to open it")
	}
	d.expect(d.yes(`document.querySelector('#touches-list').options.length>1`), name+": with its positions in it")
	d.c.Eval(`(function(){var l=document.querySelector('#touches-list');l.selectedIndex=1;l.dispatchEvent(new Event('change',{bubbles:true}))})()`)
	d.expect(d.yes(`document.activeElement!==document.querySelector('#touches-list')&&document.querySelector('#touches-list').previousElementSibling.ledSel.selectedIndex===1`), name+": a choice from it is taken, and it lets the keyboard go")
}

func (d *dragsCheck) touchesPinch(name string) {
	const width = `document.querySelector('.rack-frame').getBoundingClientRect().width`
	d.seen("#tm-grid,#tm-module .sect-hdr")
	d.c.Eval(touchesScrollJS + `.scrollTop=300`)
	time.Sleep(200 * time.Millisecond)
	l, t, w, h := d.boxOf(touchesScrollJS)
	bare := fmt.Sprintf(`(function(){var ok=function(x,y){var e=document.elementFromPoint(x,y);return !!e&&!!e.closest('.rack-frame')&&!e.closest('.knob,.knob-fine,.stepknob,button,input,select,canvas,label,[data-midi],[data-drum],[data-tmc]')};for(var y=%v;y<%v;y+=8)for(var x=%v;x<%v;x+=8)if(ok(x,y)&&ok(x+60,y))return JSON.stringify({x:x,y:y});return '{}'})()`, t+h/3, t+h-30, l+w/4, l+w*0.7)
	p := d.c.EvalJSON(bare)
	x, okX := p["x"].(float64)
	y, okY := p["y"].(float64)
	d.expect(okX && okY, name+": there is room for two fingers")
	was, zoom := d.number(width), d.c.Eval(`document.getElementById('camera-zoom').value`)
	near, wide := []dragsPoint{{x, y}, {x + 60, y}}, []dragsPoint{{x - 60, y}, {x + 120, y}}
	d.touch("touchStart", near...)
	d.slide(near, wide)
	d.touch("touchEnd")
	time.Sleep(500 * time.Millisecond)
	now := d.number(width)
	d.expect(now > 2*was, fmt.Sprintf("%s: two fingers draw the rack bigger, %.0f to %.0f wide", name, was, now))
	d.expect(d.yes(`visualViewport.scale===1`), fmt.Sprintf("%s: and not the page, at %v", name, d.c.Eval(`visualViewport.scale`)))
	d.expect(d.c.Eval(`document.getElementById('camera-zoom').value`) == zoom, name+": nor the model")
	d.picture(strings.ReplaceAll(name, " ", "-") + "-pinched")
	d.expect(d.number(`+localStorage.getItem('wasmstuff-panelzoom')`) > 1.5, name+": the size is kept")
	p = d.c.EvalJSON(bare)
	x, okX = p["x"].(float64)
	y, okY = p["y"].(float64)
	d.expect(okX && okY, name+": and still room for two fingers")
	near = []dragsPoint{{x, y}, {x + 60, y}}
	tap := time.Now()
	for range 2 {
		d.touchAt(tap, "touchStart", near...)
		time.Sleep(40 * time.Millisecond)
		d.touchAt(tap.Add(40*time.Millisecond), "touchEnd")
		time.Sleep(150 * time.Millisecond)
		tap = tap.Add(190 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond)
	d.expect(math.Abs(d.number(width)-was) < 2, fmt.Sprintf("%s: two taps of two fingers put it back, %.0f wide", name, d.number(width)))
}

// touchesDesk moves and sizes the page's own window of the rack, on the desk.
func (d *dragsCheck) touchesDesk(name string) {
	const window = `document.getElementById('panel-window')`
	d.c.Eval(`document.getElementById('desk-contain').click()`)
	d.expect(d.within(20*time.Second, `!!`+window+`&&`+window+`.offsetWidth>0`), name+": the window is up")
	time.Sleep(2 * time.Second)
	l, t, _, _ := d.boxOf(window)
	bar := d.middleOf("#panel-window .wb-title")
	to := []dragsPoint{{bar.x + 60, bar.y}, {bar.x + 20, bar.y + 250}}
	d.touch("touchStart", bar)
	d.touch("touchStart", bar, dragsPoint{bar.x, bar.y + 200}) // the other hand rests on the panel
	d.slide([]dragsPoint{bar, {bar.x, bar.y + 200}}, to)
	d.touch("touchEnd")
	time.Sleep(500 * time.Millisecond)
	l1, t1, w, h := d.boxOf(window)
	d.expect(math.Abs(l1-l-60) < 15 && math.Abs(t1-t) < 15, fmt.Sprintf("%s: a finger moves it, %.0f,%.0f to %.0f,%.0f", name, l, t, l1, t1))
	edge := dragsPoint{l1 + w + 16, t1 + h/2}
	d.touch("touchStart", edge)
	d.slide([]dragsPoint{edge}, []dragsPoint{{edge.x + 90, edge.y}})
	d.touch("touchEnd")
	time.Sleep(500 * time.Millisecond)
	_, _, w1, _ := d.boxOf(window)
	d.expect(math.Abs(w1-w-90) < 25, fmt.Sprintf("%s: a finger past its edge sizes it, %.0f to %.0f wide", name, w, w1))
	d.picture(strings.ReplaceAll(name, " ", "-"))
}

// touchesCheck is one of the checks, by its name.
type touchesCheck struct {
	name string
	run  func(string)
}

func runTouches() {
	c, err := dial()
	if err != nil {
		fail("touches: %v", err)
	}
	_ = c.Close() //nolint:errcheck // every check has a tab of its own
	d := &dragsCheck{}
	page := []touchesCheck{
		{"keys", d.touchesKeys}, {"knobs", d.touchesKnobs}, {"scroll", d.touchesScroll}, {"keyboard", d.touchesKeyboard},
		{"lists", d.touchesLists}, {"pinch", d.touchesPinch}, {"window", d.touchesWindow}, {"desk", d.touchesDesk},
		{"model", d.touchesModel},
	}
	checks := map[string][]touchesCheck{
		"/": page, hybridPage: append(page[:len(page):len(page)], touchesCheck{"painted", d.touchesPainted}),
		"/canvas/": {{"canvas", d.touchesCanvas}},
	}
	for _, screen := range touchesScreens {
		d.screen = screen
		for _, path := range strings.Fields(*touchesPages) {
			for _, check := range checks[path] {
				if !strings.HasPrefix(check.name, *touchesOnly) {
					continue
				}
				d.phone()
				if path == "/canvas/" {
					d.visit(path)
				} else {
					d.open(path)
				}
				d.touchesUp(path, check.name)
				check.run(strings.TrimSpace(fmt.Sprintf("%s %dx%d %s", strings.Trim(path, "/"), screen[0], screen[1], check.name)))
				d.c.Eval(`localStorage.clear()`)
			}
		}
	}
	if d.failed > 0 {
		fmt.Println(d.failed, "failed")
		exit(1)
	}
}

// touchesUp waits for the page at path, and sets it up for a check.
func (d *dragsCheck) touchesUp(path, name string) {
	if path == "/canvas/" {
		d.expect(d.within(60*time.Second, canvasModelJS+`!==''`), "canvas: the rack runs")
		return
	}
	d.expect(d.within(60*time.Second, `!!window.__crBootDone&&!!`+touchesWindowJS), name+": the rack is up")
	if path == hybridPage {
		d.expect(d.within(20*time.Second, `document.documentElement.classList.contains('panel-drawn')`), name+": and drawn")
	}
	d.c.Eval(touchesSetUpJS)
	d.c.Eval(`document.querySelector('#tm-tempo').closest('.pcell').querySelector('.knob').id='touches-tempo'`)
	time.Sleep(2 * time.Second)
}
