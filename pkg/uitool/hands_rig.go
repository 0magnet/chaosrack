//go:build !js

package uitool

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/cdp"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/rackcatalog"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// handBrowser is a mouse and a keyboard on a browser's tab.
type handBrowser struct {
	c       *cdp.Client
	down    bool
	pressed time.Time // the last press, for a double-click's count
	clicks  int
	fault   error
}

func (b *handBrowser) mouse(kind string, x, y float64, mods int, more map[string]any) {
	p := map[string]any{"type": kind, "x": x, "y": y, "modifiers": 0}
	if mods&handShift != 0 {
		p["modifiers"] = 8
	}
	if mods&handCtrl != 0 {
		p["modifiers"] = 2
	}
	if b.down {
		// Chromium ends a pointer's capture at a move that names no button.
		p["buttons"], p["button"] = 1, "left"
		if mods&handRight != 0 {
			p["buttons"], p["button"] = 2, "right"
		}
	}
	for k, v := range more {
		p[k] = v
	}
	if _, err := b.c.Call("Input.dispatchMouseEvent", p); err != nil && b.fault == nil {
		b.fault = fmt.Errorf("%s: %w", kind, err)
	}
}

// handNotchPx is how far a wheel's notch scrolls in Chromium on Linux.
const handNotchPx = 120

func (b *handBrowser) do(s handStep, x, y float64) {
	switch s.kind {
	case "move":
		b.mouse("mouseMoved", x, y, s.mods, nil)
	case "down":
		b.clicks++
		if time.Since(b.pressed) > 400*time.Millisecond {
			b.clicks = 1
		}
		b.mouse("mouseMoved", x, y, s.mods, nil)
		b.down, b.pressed = true, time.Now()
		b.mouse("mousePressed", x, y, s.mods, map[string]any{"clickCount": b.clicks})
	case "up":
		b.mouse("mouseReleased", x, y, s.mods, map[string]any{"clickCount": b.clicks, "buttons": 0})
		b.down = false
	case "wheel", "slide":
		b.mouse("mouseMoved", x, y, s.mods, nil)
		n, by := s.n, -float64(handNotchPx)
		if n < 0 {
			n, by = -n, -by
		}
		gap := 60 * time.Millisecond
		if s.kind == "slide" {
			by, gap = by/20, 16*time.Millisecond
		}
		d := map[string]any{"deltaX": 0.0, "deltaY": by}
		if s.mods&handShift != 0 {
			d = map[string]any{"deltaX": by, "deltaY": 0.0} // as Chromium turns it
		}
		for range n {
			b.mouse("mouseWheel", x, y, s.mods, d)
			time.Sleep(gap)
		}
	case "key":
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		if err := b.c.Press(ctx, "Arrow"+strings.ToUpper(s.key[:1])+s.key[1:]); err != nil && b.fault == nil {
			b.fault = err
		}
	}
}

func (b *handBrowser) text(js string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	raw, err := b.c.Evaluate(ctx, js)
	if err != nil {
		return "", err
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", fmt.Errorf("%s: %w", raw, err)
	}
	return s, nil
}

// handPage is the standard page, the reference.
type handPage struct {
	handBrowser
	pic      *rackpic.Picture
	controls map[string]racktui.Control
}

// handPageJS is what the harness asks the page with. The scroller is the one
// around the rack's frame.
const handPageJS = `(function(){
	var f=document.querySelector('.rack-frame'), s=f.parentElement;
	while(s&&s.scrollHeight<=s.clientHeight+1)s=s.parentElement;
	var ids=JSON.parse(rackctl.list()).map(function(c){return c.id});
	function later(n,ok){requestAnimationFrame(function(){n?later(n-1,ok):setTimeout(ok,0)})}
	function shades(){return [].filter.call(document.querySelectorAll('.optshade'),function(l){return l.getClientRects().length>0})}
	window.__hand={
		place:function(w,b){return new Promise(function(ok){
			var k=f.getBoundingClientRect().width/w;
			s.scrollTop=(b[1]+b[3]/2)*k-s.clientHeight/2;
			later(1,function(){var r=f.getBoundingClientRect();ok(JSON.stringify({X:r.left+b[0]*k,Y:r.top+b[1]*k,Scale:k}))})})},
		values:function(){var o={};ids.forEach(function(i){var v=rackctl.get(i);if(v!==null)o[i]=String(v)});return JSON.stringify(o)},
		quiet:function(){return new Promise(function(ok){later(2,function(){
			var a=document.activeElement, open=!!a&&!a.classList.contains('xterm-helper-textarea')&&(a.tagName==='SELECT'||a.tagName==='INPUT'&&a.type!=='range'||a.tagName==='TEXTAREA');
			ok(open||shades().length?'open':'')})})},
		shut:function(){shades().forEach(function(l){l.click()});document.activeElement.blur()},
		options:function(){var o={};ids.forEach(function(i){var e=document.getElementById(i);if(e&&e.tagName==='SELECT')o[i]=[].filter.call(e.options,function(p){return !p.disabled&&!p.hidden}).map(function(p){return [p.value,p.text.trim()]})});return JSON.stringify(o)}
	}})()`

func handPageOpen() (*handPage, error) {
	c, err := dial()
	if err != nil {
		return nil, err
	}
	p := &handPage{handBrowser: handBrowser{c: c}, controls: map[string]racktui.Control{}}
	if _, err := c.Call("Emulation.setDeviceMetricsOverride", map[string]any{"width": handW, "height": handH, "deviceScaleFactor": 1, "mobile": false}); err != nil {
		return nil, err
	}
	if err := parityPageFit(c.Eval, handH, time.Minute); err != nil {
		return nil, err
	}
	c.Eval(`document.fonts.ready.then(function(){return 1})`)
	for _, s := range handSets() {
		id, v, _ := strings.Cut(s, "=")
		p.set(id, v)
	}
	time.Sleep(3 * time.Second)
	c.Eval(rackpic.Script())
	raw, ok := c.Eval(rackpic.CallPicture).(string)
	if !ok {
		return nil, errors.New("no picture")
	}
	if p.pic, err = rackpic.ParsePicture(raw); err != nil {
		return nil, err
	}
	var ctls []racktui.Control
	list, _ := c.Eval(`rackctl.list()`).(string) //nolint:errcheck // "" does not parse
	if err := handJSON(list, &ctls); err != nil {
		return nil, err
	}
	c.Eval(handPageJS)
	// The number typed into over a display is not what the display says.
	c.Eval(`document.head.insertAdjacentHTML('beforeend','<style>.dmdmirror{opacity:0!important}</style>')`)
	var options map[string][][2]string
	text, err := p.text(`__hand.options()`)
	if err == nil {
		err = handJSON(text, &options)
	}
	if err != nil {
		return nil, err
	}
	cat, err := rackcatalog.Load()
	if err != nil {
		return nil, err
	}
	pUnits := map[string]bool{}
	for _, k := range cat.Controls {
		pUnits[k.ID] = k.PUnit
	}
	for _, k := range ctls {
		for _, o := range options[k.ID] {
			k.Options, k.Labels = append(k.Options, o[0]), append(k.Labels, o[1])
		}
		if s := attractor.SettingOf(k.ID); s.Names != nil && len(k.Options) == 0 {
			// The page keeps it as a number, with a selector of the names over it.
			k.IsSelect, k.Labels = true, s.Names
			for at := range s.Names {
				k.Options = append(k.Options, strconv.Itoa(at))
			}
		}
		k.PUnit = pUnits[k.ID]
		p.controls[k.ID] = k
	}
	return p, nil
}

func (p *handPage) place(s *handSpot) (rackcanvas.ProbePlace, error) {
	p.inFront()
	box, err := json.Marshal(s.box)
	if err != nil {
		return rackcanvas.ProbePlace{}, err
	}
	return handPlaced(p.text(fmt.Sprintf(`__hand.place(%v,%s)`, p.pic.W, box)))
}

func handPlaced(answer string, err error) (at rackcanvas.ProbePlace, _ error) {
	if err == nil {
		err = handJSON(answer, &at)
	}
	if err == nil && at.Err != "" {
		err = errors.New(at.Err)
	}
	return at, err
}

func handValued(answer string, err error) (values map[string]string, _ error) {
	if err == nil {
		err = handJSON(answer, &values)
	}
	return values, err
}

func (p *handPage) values() (map[string]string, error) { return handValued(p.text(`__hand.values()`)) }

func (p *handPage) set(id, value string) {
	p.c.Eval(fmt.Sprintf(`window.rackctl.set(%q,%q)`, id, value))
}

func (p *handPage) whole() bool { return false }

func (p *handPage) looks(s *handSpot) string {
	raw, err := p.text(rackpic.WithinCall(s.box))
	if err != nil {
		return err.Error()
	}
	pic, err := rackpic.ParsePicture(raw)
	if err != nil {
		return err.Error()
	}
	return pic.Looks(s.box)
}

func (p *handPage) settle() (bool, error) {
	if p.fault != nil {
		err := p.fault
		p.fault = nil
		return false, err
	}
	said, err := p.text(`__hand.quiet()`)
	if said == "open" {
		p.c.Eval(`__hand.shut()`)
	}
	return said == "open", err
}

// handProbed is a rack drawn by pkg/rackcanvas, asked through its probe.
type handProbed struct {
	ask func(line string) (string, error)
	// sent is what the harness did, which the rack has to have heard.
	sent rackcanvas.ProbeHeard
}

func (g *handProbed) place(s *handSpot) (rackcanvas.ProbePlace, error) {
	g.sent, _ = g.heard() //nolint:errcheck // the next question says it again
	at, err := handPlaced(g.ask("place " + s.watch[0]))
	// s is measured on the page now, whose rack may be a little larger than the
	// catalog's that the window draws.
	at.Scale = at.W / s.box[2]
	return at, err
}

func (g *handProbed) values() (map[string]string, error) { return handValued(g.ask("values")) }

func (g *handProbed) looks(s *handSpot) string {
	said, err := g.ask("looks " + s.watch[0])
	if err != nil {
		return err.Error()
	}
	return said
}

func (g *handProbed) set(id, value string) { _, _ = g.ask("set " + id + " " + value) } //nolint:errcheck // values says what came of it

func (g *handProbed) heard() (h rackcanvas.ProbeHeard, err error) {
	answer, err := g.ask("heard")
	if err == nil {
		err = handJSON(answer, &h)
	}
	return h, err
}

func (g *handProbed) note(s handStep) {
	switch s.kind {
	case "down":
		g.sent.Presses++
	case "up":
		g.sent.Releases++
	case "key":
		g.sent.Keys++
	case "wheel":
		g.sent.Wheels += max(s.n, -s.n)
	}
}

func (g *handProbed) settle() (bool, error) {
	var was rackcanvas.ProbeHeard
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(60 * time.Millisecond) {
		h, err := g.heard()
		if err != nil {
			return false, err
		}
		all := h.Presses >= g.sent.Presses && h.Releases >= g.sent.Releases && h.Keys >= g.sent.Keys && h.Wheels >= g.sent.Wheels
		if all && h == was {
			if h.Open {
				_, err = g.ask("close")
			}
			return h.Open, err
		}
		if was = h; time.Now().After(deadline) {
			return false, fmt.Errorf("heard %+v of %+v", h, g.sent)
		}
	}
}

// handUp waits for the rack behind ask and sets its controls.
func (g *handProbed) handUp() error {
	for deadline := time.Now().Add(3 * time.Minute); ; time.Sleep(time.Second) {
		if _, err := g.heard(); err == nil {
			break
		} else if time.Now().After(deadline) {
			return fmt.Errorf("the rack never answered: %w", err)
		}
	}
	for _, s := range handSets() {
		id, v, _ := strings.Cut(s, "=")
		g.set(id, v)
	}
	time.Sleep(3 * time.Second)
	return nil
}

// handWeb is Gio's window in a browser (docs/gio-wasm.md).
type handWeb struct {
	handBrowser
	handProbed
}

func handWebOpen() (*handWeb, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	t, err := cdp.Local(*cdpPort).NewTab(ctx, "http://"+*target+"/gio/?probe")
	if err != nil {
		return nil, err
	}
	c, err := cdp.DialWS(ctx, t.WebSocketDebuggerURL)
	if err != nil {
		return nil, err
	}
	c.Timeout = time.Minute
	g := &handWeb{handBrowser: handBrowser{c: c}}
	g.ask = func(line string) (string, error) { return g.text(fmt.Sprintf("rackprobe(%q)", line)) }
	if _, err := c.Call("Emulation.setDeviceMetricsOverride", map[string]any{"width": handW, "height": handH, "deviceScaleFactor": 1, "mobile": false}); err != nil {
		return nil, err
	}
	err = g.handUp()
	return g, err
}

func (g *handWeb) do(s handStep, x, y float64) {
	g.note(s)
	g.handBrowser.do(s, x, y)
}

func (g *handWeb) whole() bool { return false }

func (g *handWeb) place(s *handSpot) (rackcanvas.ProbePlace, error) {
	g.inFront()
	return g.handProbed.place(s)
}

// inFront brings the tab up: a browser draws no other.
func (b *handBrowser) inFront() {
	if _, err := b.c.Call("Page.bringToFront", nil); err != nil && b.fault == nil {
		b.fault = err
	}
}

// do is handBrowser's, and looks at what of the page is under the pointer: a
// window over the panel would take the hand from it.
func (p *handPage) do(s handStep, x, y float64) {
	if s.kind == "key" {
		// The instrument's terminal has the keyboard, and takes the arrows from the knobs.
		p.c.Eval(`document.activeElement.blur()`)
	}
	if s.kind == "down" || s.kind == "wheel" {
		if at, err := p.text(fmt.Sprintf(`(function(){var e=document.elementFromPoint(%v,%v);return e&&e.closest('.rack-frame')?'':'the pointer is on '+(e?e.tagName+'.'+e.className+'#'+e.id:'nothing')+' at %.0f,%.0f'})()`, x, y, x, y)); err != nil || at != "" {
			p.fault = cmp.Or(err, errors.New(at))
		}
	}
	p.handBrowser.do(s, x, y)
}

func (b *handBrowser) screen() (image.Image, error) { return pageShot(b.c) }
