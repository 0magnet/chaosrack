//go:build !js

package uitool

// Subcommand drags: one finger on a phone's screen drags the dots of the
// Rubber Bands and turns the figures, two fingers zoom the model or play two
// of the first minute's keys, and the page itself neither scrolls nor zooms.
// Then the mouse drags a dot in the native rack's window.
//
// The touches are the browser's own (Input.dispatchTouchEvent), so its
// scrolling and zooming have their chance at them. The dots are found in the
// picture, as the finger finds them.
//
// Usage:
//
//	chaosrack uitool drags --serve ./chaosrack-gio

import (
	"context"
	"errors"
	"fmt"
	"image"
	"math"
	"path/filepath"
	"strings"
	"time"

	"github.com/0magnet/cdp"
)

const (
	dragsW, dragsH = 390, 844 // the phone's screen
	dragsScale     = 2        // its pixels to one of the page's
	dragsModelH    = 260      // the model's part of it, over the panel
	// dragsNear is how far a dot may be from the pointer that has it, in the
	// page's pixels.
	dragsNear = 6
)

var dragsOut = fs.String("drags-out", "", "drags: keep the pictures looked at in this folder")

func dragsPrepare() {
	*headless = true
	browserLook.query = ""
	browserLook.scale = "1"
	serveFlags = nil
}

// dragsPoint is a place on the screen, in the page's pixels.
type dragsPoint struct{ x, y float64 }

func (p dragsPoint) to(q dragsPoint) float64 { return math.Hypot(p.x-q.x, p.y-q.y) }

// whiteDots are the middles of the round white spots of m, in m's pixels over
// scale. The letters are white too, and are not round and filled.
func whiteDots(m image.Image, scale float64) []dragsPoint {
	b := m.Bounds()
	w, h := b.Dx(), b.Dy()
	seen := make([]bool, w*h)
	white := func(x, y int) bool {
		r, g, bl, _ := m.At(b.Min.X+x, b.Min.Y+y).RGBA()
		return min(r, g, bl) > 0x7000 && max(r, g, bl)-min(r, g, bl) < 0x1800
	}
	var dots []dragsPoint
	for i := range seen {
		if seen[i] || !white(i%w, i/w) {
			continue
		}
		seen[i] = true
		todo := []int{i}
		x0, x1, y0, y1, n := w, 0, h, 0, 0
		for len(todo) > 0 {
			at := todo[len(todo)-1]
			todo = todo[:len(todo)-1]
			x, y := at%w, at/w
			x0, x1, y0, y1 = min(x0, x), max(x1, x), min(y0, y), max(y1, y)
			n++
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= w || ny >= h || seen[ny*w+nx] || !white(nx, ny) {
					continue
				}
				seen[ny*w+nx] = true
				todo = append(todo, ny*w+nx)
			}
		}
		dw, dh := float64(x1-x0+1), float64(y1-y0+1)
		if dw < 5 || dh < 5 || dw > 40 || dh > 40 || max(dw, dh) > 1.3*min(dw, dh) || float64(n) < 0.65*dw*dh {
			continue
		}
		dots = append(dots, dragsPoint{float64(x0+x1+1) / 2 / scale, float64(y0+y1+1) / 2 / scale})
	}
	return dots
}

// nearestDot is how far the dot nearest p is from it.
func nearestDot(dots []dragsPoint, p dragsPoint) float64 {
	off := math.Inf(1)
	for _, d := range dots {
		off = min(off, d.to(p))
	}
	return off
}

// dotApart is the dot farthest from every other, which a press can only mean.
func dotApart(dots []dragsPoint) dragsPoint {
	var best dragsPoint
	far := -1.0
	for i, d := range dots {
		near := math.Inf(1)
		for j, o := range dots {
			if i != j {
				near = min(near, d.to(o))
			}
		}
		if near > far {
			best, far = d, near
		}
	}
	return best
}

type dragsCheck struct {
	firstMinuteCheck
	tab string // the tab c is on
}

// touch sends the fingers down, moved, or up (none left).
func (d *dragsCheck) touch(kind string, fingers ...dragsPoint) {
	points := []map[string]any{}
	for i, f := range fingers {
		points = append(points, map[string]any{"x": f.x, "y": f.y, "id": i, "radiusX": 8, "radiusY": 8, "force": 1})
	}
	if _, err := d.c.Call("Input.dispatchTouchEvent", map[string]any{"type": kind, "touchPoints": points}); err != nil {
		d.expect(false, kind+": "+err.Error())
	}
}

// slide takes the fingers from one set of places to another, by steps.
func (d *dragsCheck) slide(from, to []dragsPoint) {
	const steps = 12
	for s := 1; s <= steps; s++ {
		k := float64(s) / steps
		at := make([]dragsPoint, len(from))
		for i := range from {
			at[i] = dragsPoint{from[i].x + k*(to[i].x-from[i].x), from[i].y + k*(to[i].y-from[i].y)}
		}
		d.touch("touchMove", at...)
		time.Sleep(30 * time.Millisecond)
	}
	time.Sleep(500 * time.Millisecond)
}

func (d *dragsCheck) picture(name string) image.Image {
	m, err := d.c.Screenshot()
	if err != nil {
		d.expect(false, "a picture: "+err.Error())
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	if *dragsOut != "" {
		savePNG(filepath.Join(*dragsOut, name+".png"), m)
	}
	return m
}

// dragsWatchJS counts what a browser does with a touch it takes for its own.
const dragsWatchJS = `(function(){window.__taken=0;window.__fingers=[];document.addEventListener('pointerdown',function(e){__fingers.push(e.pointerId)},true);document.addEventListener('touchcancel',function(){__taken++},true);document.addEventListener('scroll',function(){__taken++},true);visualViewport.addEventListener('resize',function(){__taken++});visualViewport.addEventListener('scroll',function(){__taken++})})()`

// dragsLongJS makes the page longer and wider than the screen, as a host's
// page around the rack is, so that a drag has something to scroll.
const dragsLongJS = `(function(){var e=document.createElement('div');e.style.cssText='width:200vw;height:300vh;pointer-events:none';document.body.appendChild(e);document.documentElement.style.overflow=document.body.style.overflow='auto'})()`

func (d *dragsCheck) stayed(what string) {
	d.expect(d.yes(`__taken===0&&visualViewport.scale===1&&scrollX===0&&scrollY===0`), what+", and the page stays where it is")
	d.c.Eval(`window.__taken=0`)
}

// phone is a new tab that is a phone's screen. After a pinch and a new page
// the browser's emulated touches reach no page in the same tab.
func (d *dragsCheck) phone() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	b := cdp.Local(*cdpPort)
	was := d.tab
	t, err := b.NewTab(ctx, "about:blank")
	if err != nil {
		fail("drags: a tab: %v", err)
	}
	if d.c != nil {
		_ = d.c.Close()          //nolint:errcheck // done with it
		_ = b.CloseTab(ctx, was) //nolint:errcheck // the browser goes soon
	}
	if d.c, err = cdp.DialWS(ctx, t.WebSocketDebuggerURL); err != nil {
		fail("drags: a tab: %v", err)
	}
	d.tab, d.c.Timeout = t.ID, time.Minute
	for method, params := range map[string]map[string]any{
		"Emulation.setDeviceMetricsOverride": {"width": dragsW, "height": dragsH, "deviceScaleFactor": dragsScale, "mobile": true},
		"Emulation.setTouchEmulationEnabled": {"enabled": true, "maxTouchPoints": 5},
	} {
		if _, err := d.c.Call(method, params); err != nil {
			fail("drags: %s: %v", method, err)
		}
	}
}

// openFigure opens the rack on link and holds the figure still.
func (d *dragsCheck) openFigure(link string) {
	d.phone()
	d.open("/?first=0#" + link)
	d.c.Eval(dragsWatchJS)
	d.c.Eval(dragsLongJS)
	time.Sleep(time.Second)
	d.c.Eval(`window.scrollTo(0,0);window.__taken=0`)
}

// set gives a control its value.
func (d *dragsCheck) set(id string, v float64) {
	d.expect(d.yes(fmt.Sprintf(`(function(){var e=document.getElementById(%q);if(!e)return false;if(e.type==='checkbox')e.checked=%v!==0;else e.value=%v;e.dispatchEvent(new Event('input',{bubbles:true}));e.dispatchEvent(new Event('change',{bubbles:true}));return true})()`, id, v, v)), "there is a control "+id)
}

// poseLinkedJS is the pose the page's address gives. The page writes the
// address now and then, all of it at once.
const poseLinkedJS = `(location.hash.match(/&rot=([^&]*)/)||['',''])[1]`

func (d *dragsCheck) poseLinked() string {
	rot, _ := d.c.Eval(poseLinkedJS).(string) //nolint:errcheck // no pose is the empty one
	return rot
}

// linked turns a control of the Rubber Bands and waits for the address to have it.
func (d *dragsCheck) linked(id string, v float64) {
	d.set(id, v)
	d.expect(d.within(20*time.Second, fmt.Sprintf(`location.hash.split('&').indexOf('p.%s=%v')>=0`, strings.TrimPrefix(id, "bands-"), v)), "the address has "+id)
}

// modelDots are the dots in the model's part of the screen, above the panel
// and its monitor.
func modelDots(m image.Image) []dragsPoint {
	var dots []dragsPoint
	for _, p := range whiteDots(m, dragsScale) {
		if p.y < dragsModelH {
			dots = append(dots, p)
		}
	}
	return dots
}

// dotDragged drags a dot by one finger.
func (d *dragsCheck) dotDragged(dim float64) {
	name := fmt.Sprintf("bands-%.0fd", dim+2)
	d.openFigure("bands&ar=0")
	d.set("bands-dim", dim)
	d.set("bands-look", 1) // whose dots are white
	time.Sleep(1500 * time.Millisecond)
	dots := modelDots(d.picture(name + "-before"))
	d.expect(len(dots) >= 3, fmt.Sprintf("%s: %d dots are seen", name, len(dots)))
	if len(dots) < 3 {
		return
	}
	d.linked("bands-notes", 0)
	pose := d.poseLinked()
	from := dotApart(dots)
	to := dragsPoint{dragsW/2 + 0.3*(from.x-dragsW/2), from.y + 45}
	if dim > 0 { // outward, clear of the nets, which hide a dot behind them
		var middle dragsPoint
		for _, p := range dots {
			middle.x += p.x / float64(len(dots))
			middle.y += p.y / float64(len(dots))
		}
		out := 40 / max(from.to(middle), 1)
		to = dragsPoint{from.x + out*(from.x-middle.x), from.y + out*(from.y-middle.y)}
	}
	d.touch("touchStart", from)
	d.slide([]dragsPoint{from}, []dragsPoint{to})
	now := modelDots(d.picture(name + "-held"))
	off := nearestDot(now, to)
	d.expect(off < dragsNear, fmt.Sprintf("%s: the dot is %.1f from the finger", name, off))
	d.touch("touchEnd")
	d.linked("bands-values", 3)
	d.expect(d.poseLinked() == pose, name+": the view does not turn with it")
	d.stayed(name + ": one finger drags a dot")
}

// figureTurned turns the figure of link with one finger, and zooms it with
// two.
func (d *dragsCheck) figureTurned(name, link string, middle dragsPoint) {
	d.openFigure(link)
	time.Sleep(3 * time.Second) // for the address to have the pose it opened in
	d.picture(name + "-before")
	pose := d.poseLinked()
	from, to := dragsPoint{middle.x - 60, middle.y - 30}, dragsPoint{middle.x + 60, middle.y + 50}
	d.touch("touchStart", from)
	d.slide([]dragsPoint{from}, []dragsPoint{to})
	d.picture(name + "-turned")
	d.touch("touchEnd")
	turned := d.within(20*time.Second, fmt.Sprintf(`%s!==%q`, poseLinkedJS, pose))
	d.expect(turned, fmt.Sprintf("%s: one finger turns the pose from %q to %q", name, pose, d.poseLinked()))
	d.stayed(name + ": one finger turns it")

	zoom := d.c.Eval(`document.getElementById('camera-zoom').value`)
	near := []dragsPoint{{middle.x - 30, middle.y}, {middle.x + 30, middle.y}}
	wide := []dragsPoint{{middle.x - 110, middle.y - 20}, {middle.x + 110, middle.y + 20}}
	d.touch("touchStart", near...)
	d.slide(near, wide)
	d.touch("touchEnd")
	d.expect(d.c.Eval(`document.getElementById('camera-zoom').value`) != zoom, name+": two fingers zoom the model")
	d.stayed(name + ": two fingers zoom it")
}

// keysHeldJS are the first minute's keys that are down.
const keysHeldJS = `[].map.call(document.querySelectorAll('#fm-keys .held'),function(e){return e.dataset.key}).sort().join(' ')`

// keysPlayed plays two of the first minute's keys at once.
func (d *dragsCheck) keysPlayed() {
	d.phone()
	d.open("/?first=1")
	d.c.Eval(dragsWatchJS)
	d.touch("touchStart", d.middleOf("#fm-start"))
	d.touch("touchEnd")
	d.expect(d.within(30*time.Second, `getComputedStyle(document.getElementById('fm-tries')).pointerEvents!=='none'&&`+firstMinuteSeenJS+`('#fm-tries')`), "keys: the suggestions come up")
	d.touch("touchStart", d.middleOf("[data-try=keys]"))
	d.touch("touchEnd")
	d.expect(d.within(20*time.Second, firstMinuteSeenJS+`('#fm-keys')`), "keys: there are keys")
	time.Sleep(time.Second)
	d.c.Eval(`window.__taken=0;window.__fingers=[]`)
	low, high, next := d.lowOf("60"), d.lowOf("64"), d.lowOf("67")
	d.touch("touchStart", low)
	d.touch("touchStart", low, high)
	d.expect(d.within(3*time.Second, keysHeldJS+`==='60 64'`), "keys: two fingers hold two keys")
	d.expect(d.within(5*time.Second, `__loud()>0.005`), "keys: and they sound")
	d.slide([]dragsPoint{low, high}, []dragsPoint{low, next})
	d.picture("keys-held")
	d.expect(d.yes(keysHeldJS+`==='60 67'`), "keys: a finger that slides takes its note along and leaves the other")
	// DevTools lifts all its fingers or none, so this one's own event is sent.
	d.c.Eval(`document.dispatchEvent(new PointerEvent('pointerup',{pointerId:__fingers[1],bubbles:true}))`)
	d.expect(d.within(3*time.Second, keysHeldJS+`==='60'`), "keys: one lifted leaves the other held")
	d.touch("touchEnd")
	d.expect(d.within(3*time.Second, keysHeldJS+`===''`), "keys: and none are held after")
	d.stayed("keys: two fingers play")
}

// middleOf is the middle of the element sel names.
func (d *dragsCheck) middleOf(sel string) dragsPoint {
	p := d.c.EvalJSON(fmt.Sprintf(`(function(){var e=document.querySelector(%q);if(!e)return '{}';var r=e.getBoundingClientRect();return JSON.stringify({x:r.left+r.width/2,y:r.top+r.height/2,b:r.bottom})})()`, sel))
	x, okX := p["x"].(float64)
	y, okY := p["y"].(float64)
	d.expect(okX && okY && x > 0, sel+" is there to touch")
	return dragsPoint{x, y}
}

// lowOf is the low end of a key, where no black one is.
func (d *dragsCheck) lowOf(key string) dragsPoint {
	p := d.middleOf("#fm-keys [data-key='" + key + "']")
	p.y += 35
	return p
}

func runDrags() {
	c, err := dial()
	if err != nil {
		fail("drags: %v", err)
	}
	_ = c.Close() //nolint:errcheck // every check has a tab of its own
	d := &dragsCheck{}
	d.dotDragged(0)
	d.dotDragged(1)
	middle := dragsPoint{dragsW / 2, dragsH / 5}
	d.figureTurned("tree", "padic&ar=0", middle)
	d.figureTurned("unitdist", "unitdist&ar=0", middle)
	d.figureTurned("lorenz", "lorenz&ar=0", middle)
	d.figureTurned("polyhedron", "polyhedron&ar=0", middle)
	d.keysPlayed()
	native := *parityNative
	if native == "" {
		native = *serveBin
	}
	childrenStop()
	if err := d.nativeDotDragged(native); errors.Is(err, errDragsNoWindow) {
		fmt.Println("skip", err)
	} else {
		d.expect(err == nil, fmt.Sprintf("native: the mouse drags a dot in the window (%v)", err))
	}
	if d.failed > 0 {
		fmt.Println(d.failed, "failed")
		exit(1)
	}
}

// errDragsNoWindow is a system the native rack's window is not driven on.
var errDragsNoWindow = errors.New("the native rack's window is driven on Xvfb, on Linux only")
