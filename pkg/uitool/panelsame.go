//go:build !js

package uitool

// Subcommand panelsame: the panel /hybrid/ paints on its canvases is the panel
// the browser would show (docs/hybrid.md).
//
// The page has both: its elements are there unseen, so they are shown in the
// canvases' place for a moment and the two pictures of each module compared, in
// the same page at the same time. And the painter is asked what it was not told
// of (chaosrackPanelUnseen), which finds a stale part too small for a picture.
//
// It is done as the page comes up, after the controls of each module were set by a program,
// by a link, with a test pattern and a song playing, with the Video monitor put
// dark, and without power.
//
// Usage:
//
//	chaosrack uitool panelsame --serve ./chaosrack --drags-out DIR

import (
	"fmt"
	"image"
	"path/filepath"
	"strings"
	"time"
)

// panelSameScreen is tall, for the docked panel to show whole modules.
var panelSameScreen = [2]int{1920, 1600}

const (
	// panelSameBlock is how wide and high the pieces compared are.
	panelSameBlock = 8
	// panelSameFar is how far apart two pieces' mean colors are, in one channel,
	// when they are not the same. A letter in another face is nearer.
	panelSameFar = 60
	// panelSameFew is how many such pieces a module may have, for its edges, and
	// one more for every panelSameMore it has.
	panelSameFew, panelSameMore = 6, 800
	// panelSameScreenShare is the share of a screen's pieces that is a fault.
	// Less is a trace that moved between the pictures.
	panelSameScreenShare = 0.25
)

const (
	panelSameModulesJS = `JSON.stringify([].filter.call(document.querySelectorAll('.rack-frame .sect'),function(s){return s.offsetWidth>0&&s.offsetHeight>0}).map(function(s,i){s.dataset.same=i;return {n:i,name:s.id||(s.querySelector('.sect-hdr')||{}).textContent||String(i)}}))`
	// panelSameSeenJS scrolls module n into view, and is where it and its screens are.
	panelSameSeenJS = `(function(n){var s=document.querySelector('[data-same="'+n+'"]');s.scrollIntoView({block:'start',inline:'start'});
var b=document.querySelector('.rack-window .rack-frame').parentElement.parentElement.getBoundingClientRect();
function box(e){var r=e.getBoundingClientRect(),x=Math.max(r.left,b.left),y=Math.max(r.top,b.top);return {x:x,y:y,w:Math.max(0,Math.min(r.right,b.right-20)-x),h:Math.max(0,Math.min(r.bottom,b.bottom-20)-y)}}
return JSON.stringify([box(s)].concat([].map.call(s.querySelectorAll('canvas'),box)))})(%d)`
	panelSameBareJS = `(function(bare){document.querySelector('.panel-canvas').hidden=bare;document.documentElement.classList.toggle('panel-drawn',!bare)})(%v)`
	// panelSameMoveJS has every control of module n that starts nothing outside
	// the panel stand elsewhere, and panelSameBackJS puts them back. Four of the
	// Mixer's many alike knobs will do: each costs the sound engine a while. The
	// Voice's feedback switch (syn-fdsw) can stall the engine, on / too.
	panelSameMoveJS = `(function(n){window.__sameBack=[];var s=document.querySelector('[data-same="'+n+'"]');if(!s)return;[].filter.call(s.querySelectorAll('select,input'),function(e){return e.id&&!e.disabled&&!/^(power-sw|fullscreen|desk|term|mixer-mic|syn-fdsw|mix-(?!sl-g)|video-|radio-|webcam|aud-|src-|rec-)/.test(e.id)}).forEach(function(e){
__sameBack.push([e,e.value,e.checked]);
if(e.tagName==='SELECT')e.selectedIndex=(e.selectedIndex+1+(e.options.length>>1))%%e.options.length;
else if(e.type==='checkbox')e.checked=!e.checked;
else if(e.type==='range'||e.type==='number')e.value=(+e.min||0)+((+e.max||1)-(+e.min||0))*.7;
else if(e.type==='color')e.value='#30c0a0';
else return;
e.dispatchEvent(new Event('input',{bubbles:true}));e.dispatchEvent(new Event('change',{bubbles:true}))})})(%d)`
	panelSameBackJS    = `(function(){__sameBack.reverse().forEach(function(b){var e=b[0];e.value=b[1];e.checked=b[2];e.dispatchEvent(new Event('input',{bubbles:true}));e.dispatchEvent(new Event('change',{bubbles:true}))})})()`
	panelSamePatternJS = `(function(){function set(id,v){var s=document.getElementById(id);s.value=v;s.dispatchEvent(new Event('change',{bubbles:true}))}
set('video-band','TEST');setTimeout(function(){set('video-list','0');var c=document.getElementById('video-power');if(!c.checked)c.click()},1000)})()`
	// panelSameSongJS drops ten seconds of a tone on the Radio.
	panelSameSongJS = `(function(){var r=8000,n=r*10,b=new DataView(new ArrayBuffer(44+n*2)),w=function(o,s){[].forEach.call(s,function(c,i){b.setUint8(o+i,c.charCodeAt(0))})};
w(0,'RIFF');b.setUint32(4,36+n*2,true);w(8,'WAVEfmt ');b.setUint32(16,16,true);b.setUint16(20,1,true);b.setUint16(22,1,true);b.setUint32(24,r,true);b.setUint32(28,r*2,true);b.setUint16(32,2,true);b.setUint16(34,16,true);w(36,'data');b.setUint32(40,n*2,true);
for(var i=0;i<n;i++)b.setInt16(44+i*2,9000*Math.sin(i*2*Math.PI*440/r),true);
var d=new DataTransfer(),e=document.getElementById('radio-module');d.items.add(new File([b.buffer],'Test - Tone.wav',{type:'audio/wav'}));
['dragenter','dragover','drop'].forEach(function(t){e.dispatchEvent(new DragEvent(t,{dataTransfer:d,bubbles:true,cancelable:true}))});
setTimeout(function(){var c=document.getElementById('radio-power');if(!c.checked)c.click()},1500)})()`
)

// panelSameDark is the last step, before which the controls are moved.
const panelSameDark = "without power"

// panelSameSteps are what is done to the page, one after another, each followed
// by a look at the modules named, or at all.
var panelSameSteps = []struct {
	name, js string
	only     string
	wait     time.Duration
}{
	{"as it comes up", ``, "", 0},
	{"a pattern and a song on", panelSamePatternJS + ";" + panelSameSongJS, "", 7 * time.Second},
	{"the monitor dark", `document.getElementById('video-monitor').click()`, "video-module", time.Second},
	{"the monitor lit", `document.getElementById('video-monitor').click()`, "video-module", time.Second},
	{"after a link", `location.hash='#rossler&a=0.3'`, "", 3 * time.Second},
	{panelSameDark, `document.getElementById('power-sw').click()`, "", 5 * time.Second},
}

func runPanelSame() {
	c, err := dial()
	if err != nil {
		fail("panelsame: %v", err)
	}
	d := &dragsCheck{}
	d.c, d.screen = c, panelSameScreen
	if _, err := c.Call("Emulation.setDeviceMetricsOverride", map[string]any{"width": d.screen[0], "height": d.screen[1], "deviceScaleFactor": 1, "mobile": false}); err != nil {
		fail("panelsame: %v", err)
	}
	d.open(hybridPage + "#lorenz")
	d.expect(d.within(60*time.Second, `document.documentElement.classList.contains('panel-drawn')`), "the panel is drawn")
	time.Sleep(3 * time.Second)
	for i, step := range panelSameSteps {
		if step.name == panelSameDark {
			d.controlsMoved(i)
		}
		if step.js != "" {
			c.Eval(step.js)
		}
		time.Sleep(step.wait)
		d.unseenNone(step.name)
		d.modulesSame(i, step.name, step.only)
	}
	if d.failed > 0 {
		fmt.Println(d.failed, "failed")
		exit(1)
	}
}

// controlsMoved moves the controls of each module by a program, one module after
// another, and looks at it.
func (d *dragsCheck) controlsMoved(step int) {
	for _, m := range toList(anyJSON(d.c.Eval(panelSameModulesJS))) {
		name := strings.TrimSpace(str(m["name"]))
		n, _ := m["n"].(float64) //nolint:errcheck // the page made it a number
		d.c.Eval(fmt.Sprintf(panelSameMoveJS, int(n)))
		time.Sleep(700 * time.Millisecond)
		d.unseenNone("controls moved: " + name)
		d.moduleSame(fmt.Sprintf("%d-moved-%s", step, strings.ReplaceAll(name, "/", "-")), "controls moved: "+name, int(n))
		d.c.Eval(panelSameBackJS)
	}
	time.Sleep(time.Second)
	d.unseenNone("controls back")
}

// unseenNone expects the painter to know all of the panel as it is now.
func (d *dragsCheck) unseenNone(when string) {
	unseen, ok := anyJSON(d.c.Eval(`chaosrackPanelUnseen()`)).([]any)
	d.expect(ok, when+": the painter answers")
	if !ok {
		return
	}
	d.expect(len(unseen) == 0, fmt.Sprintf("%s: %d parts changed unseen", when, len(unseen)))
	for i, u := range unseen {
		if i == 12 {
			break
		}
		fmt.Println("      ", u)
	}
}

// modulesSame compares the modules, or the one named only, painted and bare.
func (d *dragsCheck) modulesSame(step int, when, only string) {
	for _, m := range toList(anyJSON(d.c.Eval(panelSameModulesJS))) {
		name := strings.TrimSpace(str(m["name"]))
		if only != "" && name != only {
			continue
		}
		n, _ := m["n"].(float64) //nolint:errcheck // the page made it a number
		d.moduleSame(fmt.Sprintf("%d-%s", step, strings.ReplaceAll(name, "/", "-")), when+": "+name, int(n))
	}
}

func (d *dragsCheck) moduleSame(file, name string, n int) {
	d.c.Eval(fmt.Sprintf(panelSameSeenJS, n))
	time.Sleep(700 * time.Millisecond)
	var boxes []image.Rectangle
	for _, b := range toList(anyJSON(d.c.Eval(fmt.Sprintf(panelSameSeenJS, n)))) {
		x, _ := b["x"].(float64) //nolint:errcheck // as above
		y, _ := b["y"].(float64) //nolint:errcheck // as above
		w, _ := b["w"].(float64) //nolint:errcheck // as above
		h, _ := b["h"].(float64) //nolint:errcheck // as above
		boxes = append(boxes, image.Rect(int(x+0.5), int(y+0.5), int(x+w), int(y+h)))
	}
	if len(boxes) == 0 || boxes[0].Dx() < panelSameBlock || boxes[0].Dy() < panelSameBlock {
		return
	}
	painted := d.shot()
	d.c.Eval(fmt.Sprintf(panelSameBareJS, true))
	time.Sleep(250 * time.Millisecond)
	bare := d.shot()
	d.c.Eval(fmt.Sprintf(panelSameBareJS, false))
	time.Sleep(250 * time.Millisecond)
	again := d.shot()
	far := blocksFar(painted, bare, again, boxes[0])
	faults, pieces := blocksCounted(far, boxes[1:]), boxes[0].Dx()*boxes[0].Dy()/panelSameBlock/panelSameBlock
	same := faults <= panelSameFew+pieces/panelSameMore
	d.expect(same, fmt.Sprintf("%s: %d pieces of %d look another way", name, faults, pieces))
	if *dragsOut != "" && !same {
		savePNG(filepath.Join(*dragsOut, "same-"+file+"-painted.png"), painted.SubImage(boxes[0]))
		savePNG(filepath.Join(*dragsOut, "same-"+file+"-bare.png"), bare.SubImage(boxes[0]))
	}
}

// blocksFar are the pieces of area where bare is far from painted, and which
// are the same in painted and again, so did not move.
func blocksFar(painted, bare, again *image.RGBA, area image.Rectangle) []image.Rectangle {
	var out []image.Rectangle
	for y := area.Min.Y; y+panelSameBlock <= area.Max.Y; y += panelSameBlock {
		for x := area.Min.X; x+panelSameBlock <= area.Max.X; x += panelSameBlock {
			r := image.Rect(x, y, x+panelSameBlock, y+panelSameBlock)
			if blockApart(painted, again, r) < panelSameFar/4 && blockApart(painted, bare, r) >= panelSameFar {
				out = append(out, r)
			}
		}
	}
	return out
}

// blockApart is how far apart a and b are in r: of the mean red, green and
// blue, the largest difference.
func blockApart(a, b *image.RGBA, r image.Rectangle) int {
	r = r.Intersect(a.Rect).Intersect(b.Rect)
	if r.Empty() {
		return 0
	}
	var sum [3]int
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			i, j := a.PixOffset(x, y), b.PixOffset(x, y)
			for ch := range sum {
				sum[ch] += int(a.Pix[i+ch]) - int(b.Pix[j+ch])
			}
		}
	}
	most := 0
	for _, s := range sum {
		most = max(most, s, -s)
	}
	return most / (r.Dx() * r.Dy())
}

// blocksCounted is how many of far are a fault: all but those in a screen that
// is the same for the most part.
func blocksCounted(far, screens []image.Rectangle) int {
	in := make([]int, len(screens))
	count := 0
	for _, r := range far {
		at := -1
		for i, s := range screens {
			if r.Overlaps(s) {
				at = i
			}
		}
		if at < 0 {
			count++
		} else {
			in[at]++
		}
	}
	for i, s := range screens {
		all := s.Dx() * s.Dy() / panelSameBlock / panelSameBlock
		if float64(in[i]) > panelSameScreenShare*float64(all) {
			count += in[i]
		}
	}
	return count
}

// shot is the page as it shows now.
func (d *dragsCheck) shot() *image.RGBA {
	m, err := pageShot(d.c)
	if err != nil {
		d.expect(false, "a picture: "+err.Error())
		return image.NewRGBA(image.Rect(0, 0, 1, 1))
	}
	return m
}
