// Subcommand power: the rack without power is dark, and comes back as it was.
//
// Every element of the panel is looked at with the Power switch off, not a
// list of the displays there are, so a new module cannot be left out: what
// glows, blinks, is brightly colored, or is a picture is a fault unless it is
// among the prints of powerWalkJS. What a hand may do without power is tried
// too, and the settings and the link are compared before and after. The native
// rack's twin is pkg/rackhost's power_test.go.
//
// Usage:
//
//	chaosrack uitool power --headless --serve ./chaosrack

package uitool

import (
	"fmt"
	"sort"
	"time"
)

// powerWalkJS answers what gives light on the panel, each with why.
const powerWalkJS = `(function(){
  var PRINT = ".radio-band,.radio-mark,.radio-tick,.radio-mem,.knob-dial-dot,.ph-trace,.ph-dial,.loop-name,.loop-layers .plabel,.angle-dial-ticks,.lad-bar,.runit-ear,.knob,.stepknob,.pushbtn,.rst,.knob-cap,.scene-bar";
  function rgba(s){ var m=/rgba?\(([^)]+)\)/.exec(s||""); if(!m) return null; var p=m[1].split(/[ ,\/]+/).map(Number); return [p[0],p[1],p[2],p.length>3?p[3]:1]; }
  function vivid(c,op){ if(!c) return false; var a=c[3]*op, mx=Math.max(c[0],c[1],c[2]), mn=Math.min(c[0],c[1],c[2]); return a*mx>95 && (mx-mn)/mx>0.55; }
  function all(s){ return (s||"").match(/rgba?\([^)]+\)/g)||[]; }
  var out=[], els=document.querySelectorAll(".modules *");
  function fault(e,why){ var id=e.id||(e.closest("[id]")||{}).id||"?"; out.push({why:why, at:id+" ."+(e.getAttribute("class")||e.tagName).toString().slice(0,60)}); }
  function opacity(e){ var v=1; for(;e&&e.nodeType===1;e=e.parentElement) v*=parseFloat(getComputedStyle(e).opacity); return v; }
  function look(e,pseudo){
    var cs=getComputedStyle(e,pseudo);
    if(pseudo&&(cs.content==="none"||cs.content==="normal")) return;
    if(cs.visibility==="hidden"||cs.display==="none") return;
    var op=opacity(e)*(pseudo?parseFloat(cs.opacity):1); if(op<0.02) return;
    var w=pseudo||"";
    if(/^(CANVAS|VIDEO|IMG)$/.test(e.tagName)&&!/^-20000px/.test(cs.objectPosition)) fault(e,"a picture");
    if(cs.animationName!=="none") fault(e,"animation"+w);
    var words=pseudo||[].some.call(e.childNodes,function(n){return n.nodeType===3&&n.data.trim()})||/^(INPUT|SELECT)$/.test(e.tagName)&&e.type!=="checkbox"&&e.type!=="range";
    if(words&&all(cs.textShadow).some(function(c){return vivid(rgba(c),op)})) fault(e,"glowing words"+w);
    if(words&&(/DSEG|Share Tech/.test(cs.fontFamily)||/^(INPUT|SELECT)$/.test(e.tagName))&&(rgba(cs.color)||[0,0,0,0])[3]>0.01) fault(e,"a readout"+w);
    if(cs.outlineStyle!=="none"&&parseFloat(cs.outlineWidth)>0&&e!==document.activeElement&&(rgba(cs.outlineColor)||[0,0,0,1])[3]*op>0.01) fault(e,"a lit outline"+w);
    if(e.classList.contains("dmd-on")&&parseFloat(cs.opacity)>0.08) fault(e,"lit dots");
    if(/drop-shadow/.test(cs.filter)&&all(cs.filter).some(function(c){return vivid(rgba(c),op)})) fault(e,"a glow"+w);
    (cs.boxShadow||"").split(/,(?![^(]*\))/).forEach(function(s){ if(!/inset/.test(s)&&vivid(rgba(s),op)) fault(e,"a glow round it"+w); });
    if(e.closest(PRINT)) return;
    if(!/^(path|svg|line|circle|polyline|g)$/i.test(e.tagName)&&!/^url/.test(cs.maskImage)){
      if(vivid(rgba(cs.backgroundColor),op)) fault(e,"a bright fill"+w);
      if(cs.backgroundImage!=="none"&&all(cs.backgroundImage).some(function(c){return vivid(rgba(c),op)})) fault(e,"a bright shade"+w);
      if(parseFloat(cs.borderTopWidth)>0&&cs.borderTopStyle!=="none"&&vivid(rgba(cs.borderTopColor),op)) fault(e,"a bright edge"+w);
      if(words&&vivid(rgba(cs.color),op)&&!powerPrintInk(cs.color)) fault(e,"bright words"+w);
    }
  }
  // The panel's print is a few pale blues, which no lamp is.
  function powerPrintInk(c){ var p=rgba(c); return p[2]>=p[0]&&p[2]>=p[1]; }
  for(var i=0;i<els.length;i++){ if(!els[i].getClientRects().length) continue; look(els[i],""); look(els[i],"::before"); look(els[i],"::after"); }
  return JSON.stringify(out);
})()`

// powerLitJS gives each kind of lamp its lit class, whatever plays now, and
// powerUnlitJS takes the ones it gave away again.
const (
	powerLitJS = `(function(){var L={".radio-lamp":"lit blink",".radio-needle":"lit",".counter-gate":"lit",".rhythm-beat":"lit",".rec-tally":"live",".rec-counter":"live",
".recbtn-rec":"armed",".recbtn-wav":"armed",".loop-cell":"on ph loop-struck",".loop-press":"loop-playing",".tm-cell":"on",".tm-col":"ph",".mxpin":"on",".pslot":"full",".pk-key":"lit held",
".trio-btn":"trio-on",".rhythm-tab":"down",".knob-dial-lab":"lab-active",".knob-dial-wave":"wave-active",".knob-dial-dot":"dot-active",".mxpage":"on mxpage-routed",".mxleg":"mxsel",".punit":"swept routed cellset"};
window.__powerLit=[];for(var s in L)document.querySelectorAll(".modules "+s).forEach(function(e){L[s].split(" ").forEach(function(c){if(!e.classList.contains(c)){e.classList.add(c);window.__powerLit.push([e,c])}})});return window.__powerLit.length})()`
	// powerSwatchesJS answers where the color swatches are, which the browser
	// draws and no style of theirs tells of.
	powerSwatchesJS = `(function(){var s=[].slice.call(document.querySelectorAll('.modules input[type=color]'));s[0].scrollIntoView({block:"center"});
return JSON.stringify(s.map(function(e){var r=e.getBoundingClientRect();return {x:r.x+r.width/2,y:r.y+r.height/2}}))})()`
	powerUnlitJS    = `(function(){window.__powerLit.forEach(function(p){p[0].classList.remove(p[1])});window.__powerLit=null})()`
	powerSettingsJS = `(function(){var o={};JSON.parse(rackctl.list()).forEach(function(c){o[c.id]=rackctl.get(c.id)});return JSON.stringify(o)})()`
)

// powerHandsJS does by hand what a rack without power still takes and what it
// does not, and answers what went wrong.
const powerHandsJS = `(function(){
  var bad=[], on=function(id){return document.getElementById(id).checked};
  function wheel(knob){ knob.dispatchEvent(new WheelEvent("wheel",{deltaY:-120,bubbles:true,cancelable:true,composed:true})); }
  function turn(sel){ var n=0; document.querySelectorAll(sel).forEach(function(k){ if(n>4||!k.getClientRects().length) return; n++; wheel(k); }); return n; }
  var was=JSON.stringify([].map.call(document.querySelectorAll(".modules input[type=range]"),function(e){return e.value}));
  var n=turn(".modules :is(.dmdcell,.ledsel,.ledring) .knobb");
  if(!n) bad.push("no encoder found");
  var now=JSON.stringify([].map.call(document.querySelectorAll(".modules input[type=range]"),function(e){return e.value}));
  if(was!==now) bad.push("an encoder turned without power");
  document.getElementById("reset-all-btn").click();
  var mon=on("rec-mon-on"); document.getElementById("rec-mon-on").click();
  if(on("rec-mon-on")===mon) bad.push("a module's own switch did not move");
  return bad.join("; ");
})()`

func runPower() {
	c, err := dial()
	if err != nil {
		fmt.Println("power:", err)
		exit(1)
	}
	defer c.Close() //nolint:errcheck // the process is ending
	wait := func(d time.Duration) { time.Sleep(d) }
	for range 60 {
		if ok, _ := c.Eval(`!!window.rackctl&&document.querySelectorAll('.modules .sect').length>40`).(bool); ok {
			break
		}
		wait(time.Second)
	}
	wait(3 * time.Second)
	fails := 0
	fault := func(format string, a ...any) { fails++; fmt.Printf("  FAIL "+format+"\n", a...) }
	settings := func() map[string]any { m, _ := anyJSON(c.Eval(powerSettingsJS)).(map[string]any); return m }
	link := func() string { return str(c.Eval(`location.href`)) }
	flip := func() { c.Eval(`document.getElementById('power-sw').click()`); wait(600 * time.Millisecond) }
	walk := func(name string) int {
		kinds := map[string]int{}
		found := toList(anyJSON(c.Eval(powerWalkJS)))
		for _, f := range found {
			kinds[str(f["why"])+" at "+str(f["at"])]++
		}
		names := make([]string, 0, len(kinds))
		for k := range kinds {
			names = append(names, k)
		}
		sort.Strings(names)
		if name != "" {
			for _, k := range names {
				fault("%s: %s (%d)", name, k, kinds[k])
			}
		}
		return len(found)
	}
	// The link is written at the first change, by its own clock, and the
	// model's angles only stand still while it does.
	c.Eval(`rackctl.set('auto-rotate','0');document.getElementById('rec-mon-on').click();document.getElementById('rec-mon-on').click()`)
	wait(2 * time.Second)
	before, at := settings(), link()
	if n := walk(""); n < 100 {
		fault("with the power on only %d parts give light: the walk sees nothing", n)
	}
	swatches := func() (lit int) {
		found := toList(anyJSON(c.Eval(powerSwatchesJS)))
		wait(500 * time.Millisecond)
		m, err := parityPageShot(c)
		if err != nil {
			fault("no picture of the page: %v", err)
			return 0
		}
		for _, s := range found {
			x, _ := s["x"].(float64)
			y, _ := s["y"].(float64)
			p := m.RGBAAt(int(x), int(y))
			most, least := max(p.R, p.G, p.B), min(p.R, p.G, p.B)
			if most > 95 && most-least > 50 {
				lit++
			}
		}
		return lit
	}
	if swatches() == 0 {
		fault("with the power on no color swatch is lit")
	}
	flip()
	if n := swatches(); n > 0 {
		fault("power off: %d color swatches are lit", n)
	}
	walk("power off")
	c.Eval(powerLitJS)
	walk("power off, every lamp lit")
	c.Eval(powerUnlitJS)
	if s := str(c.Eval(powerHandsJS)); s != "" {
		fault("%s", s)
	}
	off := settings()
	for id, v := range before {
		if off[id] != v && id != "power-sw" && id != "rec-mon-on" {
			fault("without power %s went from %v to %v", id, v, off[id])
		}
	}
	flip()
	if mon := settings()["rec-mon-on"]; mon == before["rec-mon-on"] {
		fault("the monitor's switch, moved without power, went back")
	}
	c.Eval(`document.getElementById('rec-mon-on').click()`)
	wait(1500 * time.Millisecond)
	after := settings()
	for id, v := range before {
		if after[id] != v {
			fault("%s was %v and is %v after the power was off and on", id, v, after[id])
		}
	}
	if now := link(); now != at {
		fault("the link was %s and is %s", at, now)
	}
	if n := walk(""); n < 100 {
		fault("with the power back only %d parts give light", n)
	}
	if fails > 0 {
		fmt.Printf("power: %d faults\n", fails)
		exit(1)
	}
	fmt.Println("power: dark without power, and back as it was")
}
