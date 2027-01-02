// Subcommand modules: one shot of every module in the rack, plus a manifest
// the module pages are written from.
//
//	chaosrack uitool modules                  # docs/img/module/<id>.jpg + modules.json
//	chaosrack uitool modules --mm record,view  # just these
//
// Every module is switched on first, because half of them are put away by
// default and a module nobody turned on is a module the reference would be
// missing. Each is then scrolled into view and cropped out of a screenshot by
// its own bounding box — the panel scrolls, so most of them are off screen at
// any one time.
//
// The label and the description in the manifest are the module header's own
// text and tooltip, so the reference says what the interface says.

package uitool

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/0magnet/cdp"
	"github.com/0magnet/chaosrack/pkg/meshstl"
	"github.com/0magnet/chaosrack/pkg/rackspec"
)

var (
	modDir    = fs.String("mdir", "docs/img/module", "output directory for the module shots")
	modOnly   = fs.String("mm", "", "comma-separated id filter (default: every module)")
	modPad    = fs.Int("mpad", 6, "padding around a module's box, in px")
	modScale  = fs.Int("mwidth", 0, "scale shots to this width (0 = native)")
	modLayout = fs.String("layout", "docs/stl/layout.json", "also write each module's measured control layout here (empty to skip)")
	modFewer  = fs.Bool("fewer", false, "write the module manifest even when it lists fewer modules than the one it replaces")
)

func runModules() {
	c, err := dial()
	if err != nil {
		fmt.Fprintln(os.Stderr, "modules:", err)
		os.Exit(1)
	}
	if err := os.MkdirAll(*modDir, 0o750); err != nil {
		fmt.Fprintln(os.Stderr, "modules:", err)
		os.Exit(1)
	}

	// A known layout: default dock, default scale, nothing put away by a
	// previous session.
	c.Eval(`Object.keys(localStorage).filter(function(k){return k.indexOf('wasmstuff-')===0;}).forEach(function(k){localStorage.removeItem(k);})`)

	only := map[string]bool{}
	if *modOnly != "" {
		for k := range strings.SplitSeq(*modOnly, ",") {
			only[strings.TrimSpace(k)] = true
		}
	}

	var out []panelModule
	have := map[string]bool{}
	// The general pass, then one pass per mode that brings its own module —
	// the Pong controls only exist while Pong is the model.
	out = append(out, capturePass(c, "lorenz", "", only, have)...)
	for _, mo := range modeOwnedModules {
		out = append(out, capturePass(c, mo.mode, mo.id, only, have)...)
	}

	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "modules:", err)
		os.Exit(1)
	}
	manifest := filepath.Join(*modDir, "modules.json")
	// A capture that comes back short — a module the page had not put up in
	// time, a pass that could not measure — would take whole sections out of
	// the module pages, which are written from this, and readme-check cannot tell.
	// On 2026-10-20 one dropped twelve and was committed. So fewer modules
	// than the manifest already lists is refused unless asked for.
	if prev := manifestLen(manifest); len(out) < prev && !*modFewer {
		fmt.Fprintf(os.Stderr, "modules: found %d modules where %s lists %d; not writing it (--fewer if modules were removed)\n", len(out), manifest, prev)
		os.Exit(1)
	}
	if err := os.WriteFile(manifest, append(data, '\n'), 0o600); err != nil {
		fmt.Fprintln(os.Stderr, "modules:", err)
		os.Exit(1)
	}
	fmt.Printf("modules: %d shots + %s\n", len(out), manifest)

	if *modLayout != "" {
		writeLayouts(c)
	}
}

// writeLayouts measures the rack one more time — with everything switched on,
// in the default mode — and saves it for chaosrack stlgen.
func writeLayouts(c *cdp.Client) {
	c.Eval(`location.hash='#lorenz'`)
	c.Reload(4 * time.Second)
	waitForPanel(c)
	lays := measureLayouts(c)
	if len(lays) == 0 {
		return
	}
	if err := os.MkdirAll(filepath.Dir(*modLayout), 0o750); err != nil {
		fmt.Fprintln(os.Stderr, "modules:", err)
		return
	}
	data, err := json.MarshalIndent(lays, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, "modules:", err)
		return
	}
	if err := os.WriteFile(*modLayout, append(data, '\n'), 0o600); err != nil {
		fmt.Fprintln(os.Stderr, "modules:", err)
		return
	}
	var n int
	for _, l := range lays {
		n += len(l.Controls)
	}
	fmt.Printf("modules: %d layouts, %d controls → %s\n", len(lays), n, *modLayout)
}

// modeOwnedModules are the models whose controls only exist while that model
// is selected — the Equation panel is not put away when you leave Custom, it
// is gone. Each is visited so its module can be photographed. (The demo
// models' panels are bank positions and readouts now: modelparts_js.go.)
//
// The element id is listed with the mode so the pass can wait for THAT
// module rather than for the panel in general. Waiting for the panel is not
// enough: a mode-owned module is added a beat after the rest, and a fixed
// sleep caught a different four of them each run.
var modeOwnedModules = []struct{ mode, id string }{
	{"custom", "eqn-module"},
}

// waitForModule holds until a specific module is on screen with a real box.
func waitForModule(c *cdp.Client, id string) {
	if id == "" {
		return
	}
	for range 40 {
		v, _ := c.Eval(fmt.Sprintf(`(function(){var e=document.getElementById(%q);
		  return !!e && e.getBoundingClientRect().width > 4;})()`, id)).(bool)
		if v {
			return
		}
		time.Sleep(400 * time.Millisecond)
	}
	mode, _ := c.Eval(`(function(){var m=document.getElementById("mode-select");return (m?m.value:"?")+" hash="+location.hash+" sects="+document.querySelectorAll(".rack-frame .sect").length;})()`).(string)
	fmt.Fprintf(os.Stderr, "modules: %s never appeared (app is on %s)\n", id, mode)
}

// capturePass photographs every module visible in one mode that has not been
// photographed already, and returns them in DOM order.
func capturePass(c *cdp.Client, mode, wantID string, only, have map[string]bool) []panelModule {
	// A FRESH URL, NOT A NEW FRAGMENT ON THIS ONE.
	//
	// Setting location.hash and then reloading does not work here, and the way
	// it fails is silent. The app writes its own state back into the fragment
	// on a timer (startPermalinkSync), and a reload is asynchronous — so
	// between the assignment and the navigation committing, the app rewrote the
	// fragment to what was currently on screen, and the reload brought that
	// back instead. The pass then looked for a module that only exists in a
	// mode it was never in, and waited sixteen seconds to not find it.
	//
	// This is the "a different four of them each run" recorded above, with the
	// wrong cause attached: not a module arriving a beat late, but the pass
	// landing in the wrong mode entirely. It was every mode-owned module, every
	// run, by the time this was measured — six modules the module reference
	// simply did not have.
	//
	// Navigating to a URL whose QUERY differs forces a real document load with
	// our fragment in place from the start, and there is no window in which the
	// app can rewrite it because the app is not running yet.
	c.Eval(fmt.Sprintf(
		`(function(){location.replace(location.origin+location.pathname+'?mp=%d'+'#%s&ar=0&rot=25,40,0');})()`,
		time.Now().UnixNano(), mode))
	time.Sleep(4 * time.Second)
	waitForPanel(c)
	waitForModule(c, wantID)

	// Every module is in the rack whatever is switched on: the last switch
	// that revealed any, Audio mod's, is gone, and so is the second round
	// that flipped it.
	return shootRound(c, mode, only, have)
}

// shootRound photographs whatever is on screen and not yet collected.
func shootRound(c *cdp.Client, mode string, only, have map[string]bool) []panelModule {
	mods := listModules(c)
	if len(mods) == 0 {
		fmt.Fprintln(os.Stderr, "modules:", mode, "— found none")
		return nil
	}
	var out []panelModule
	for _, m := range mods {
		if have[m.ID] || (len(only) > 0 && !only[m.ID]) {
			continue
		}
		img, ok := shootModule(c, m.Sel)
		if !ok {
			continue // put away in this mode; another pass will catch it
		}
		rel := filepath.Join(*modDir, m.ID+".jpg")
		saveJPEG(rel, img, 90)
		m.Image = rel
		m.Mode = mode
		m.Sel = ""
		have[m.ID] = true
		out = append(out, m)
		fmt.Printf("  %-18s %s\n", m.ID, m.Label)
	}
	return out
}

// listModules reads every module's identity out of the live DOM and stamps
// each one with a selector to find it again.
//
// The stamp is the point: a third of the modules carry no id attribute, and
// keying on a name synthesized from the header meant getElementById could not
// find them again — the first run photographed six of thirty-one for exactly
// that reason.
func listModules(c *cdp.Client) []panelModule {
	raw, _ := c.Eval(`(function(){
	  var out = [];
	  [].forEach.call(document.querySelectorAll('.sect'), function(s, i){
	    var hdr = s.querySelector('.sect-hdr');
	    if (!hdr || s.closest('.bay-away')) return;
	    var label = (hdr.textContent||'').trim();
	    var stamp = 'm' + i;
	    s.setAttribute('data-uitool', stamp);
	    var id = s.id ? s.id.replace(/-module$/, '') : label.toLowerCase().replace(/[^a-z0-9]+/g,'-');
	    // The cells this module offers, with their own tooltips and — for a
	    // rotary switch — one entry per detent. Read from the panel rather
	    // than written down anywhere, so the reference cannot drift from it.
	    var ctrls = [];
	    [].forEach.call(s.querySelectorAll('.pcell,.punit,label.grp'), function(c){
	      if (c.querySelector('.pcell,.punit')) return;       // a wrapper, not a cell
	      if (c.offsetParent === null) return;                 // a bank position of another model
	      var lab = c.querySelector('.plabel,.u-lbl,.twoway-name');
	      var label = lab ? (lab.textContent||'').trim() : (c.textContent||'').trim();
	      var title = c.getAttribute('title') || '';
	      // An address alone ("5.3.1") says nothing: a part of the cell may.
	      if (/^[0-9a-z.]*$/.test(title)) {
	        var t = [].filter.call(c.querySelectorAll('[title]'), function(e){ return !/^[0-9a-z.]*$/.test(e.getAttribute('title')); })[0];
	        if (t) title = t.getAttribute('title') || '';
	      }
	      if (!title) return;                                  // nothing to say
	      var pos = [];
	      [].forEach.call(c.querySelectorAll('.knob-dial-lab,.knob-dial-dot,.knob-dial-wave,.ph-trace'), function(p){
	        var pt = p.getAttribute('title') || '';
	        if (!pt || pt === title) return;
	        pos.push({label: (p.textContent||'').trim(), title: pt});
	      });
	      ctrls.push({label: label.slice(0, 24), title: title, positions: pos});
	    });
	    out.push({id: id, label: label, title: hdr.getAttribute('title')||'', sel: stamp, controls: ctrls});
	  });
	  return JSON.stringify(out);
	})()`).(string)
	var mods []panelModule
	if err := json.Unmarshal([]byte(raw), &mods); err != nil {
		fmt.Fprintln(os.Stderr, "modules: reading the panel:", err)
		return nil
	}
	return mods
}

// stationsAwait gives the Radio, which looks for its stations once it is seen, up
// to 15 seconds to count them.
func stationsAwait(c *cdp.Client, stamp string) {
	for range 60 {
		searching, _ := c.Eval(fmt.Sprintf(`(function(){
		  var n = document.querySelector("[data-uitool=" + %q + "] #radio-count");
		  return !!n && !/[0-9]|---/.test(n.textContent);
		})()`, stamp)).(bool)
		if !searching {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// shootModule scrolls one module into view and crops it out of a screenshot.
func shootModule(c *cdp.Client, stamp string) (image.Image, bool) {
	raw, _ := c.Eval(fmt.Sprintf(`(function(){
	  var e = document.querySelector("[data-uitool=" + %q + "]");
	  if (!e) return "";
	  e.scrollIntoView({block:'center', inline:'center'});
	  var r = e.getBoundingClientRect();
	  // The ratio between what a screenshot measures and what the DOM
	  // measures: the renderer is devicePixelRatio-native, so on a HiDPI
	  // display the bitmap is larger than the layout box.
	  return JSON.stringify({x:r.left, y:r.top, w:r.width, h:r.height,
	    vw: window.innerWidth, vh: window.innerHeight});
	})()`, stamp)).(string)
	if raw == "" {
		return nil, false
	}
	var box struct{ X, Y, W, H, VW, VH float64 }
	if err := json.Unmarshal([]byte(raw), &box); err != nil || box.W < 4 || box.H < 4 {
		return nil, false
	}
	// scrollIntoView is not instant — it may animate, and the rect above was
	// read before the scroll settled, so re-read it after a beat.
	time.Sleep(400 * time.Millisecond)
	stationsAwait(c, stamp)
	raw2, _ := c.Eval(fmt.Sprintf(`(function(){
	  var e = document.querySelector("[data-uitool=" + %q + "]"); if (!e) return "";
	  var r = e.getBoundingClientRect();
	  return JSON.stringify({x:r.left, y:r.top, w:r.width, h:r.height,
	    vw: window.innerWidth, vh: window.innerHeight});
	})()`, stamp)).(string)
	if raw2 != "" {
		// A re-read that fails leaves the first rect in place, which is the
		// right fallback — it was good enough to get here.
		if err := json.Unmarshal([]byte(raw2), &box); err != nil {
			fmt.Fprintln(os.Stderr, "modules: re-reading the box:", err)
		}
	}

	img, err := c.Screenshot()
	if err != nil {
		return nil, false
	}
	b := img.Bounds()
	scale := 1.0
	if box.VW > 0 {
		scale = float64(b.Dx()) / box.VW
	}
	// Not over its head, where the one above shows.
	pad := float64(*modPad)
	r := image.Rect(
		int((box.X-pad)*scale), int(box.Y*scale),
		int((box.X+box.W+pad)*scale), int((box.Y+box.H+pad)*scale),
	).Intersect(b)
	if r.Dx() < 4 || r.Dy() < 4 {
		return nil, false
	}
	out := cropTo(img, r)
	if *modScale > 0 && r.Dx() > *modScale {
		h := r.Dy() * *modScale / r.Dx()
		out = scaleBox(out, *modScale, h)
	}
	return out, true
}

// measureLayouts reads each module's real control layout out of the DOM and
// writes it as millimeters, for the STL export to build an exact panel from.
//
// This is the difference between a model of the rack and a model of something
// that looks like the rack: the panels were hand-placed before — three knobs
// down the middle on a guessed pitch — which is a plausible module and not
// any actual one.
//
// The conversion is the panel's own declared scale (rackspec.PxPerMM), and
// the Y axis is flipped: the DOM measures down from the top, a panel is
// dimensioned up from the bottom.
func measureLayouts(c *cdp.Client) []meshstl.PanelLayout {
	raw, ok := c.Eval(fmt.Sprintf(`(function(){
	  var MM = %v, HP = %v, SEAM = %v;
	  // What each control is, in the order it should be tested: the first
	  // selector that matches decides the kind.
	  var KINDS = [
	    ['.mxpin',      %d],
	    ['.pslot',      %d],
	    ['.knob-inner', %d],
	    ['.knob-ring',  %d],
	    ['input.sw',    %d],
	    ['.pushbtn',    %d],
	    ['.led',        %d]
	  ];
	  var out = [];
	  [].forEach.call(document.querySelectorAll('.sect'), function(s){
	    var hdr = s.querySelector('.sect-hdr');
	    var r = s.getBoundingClientRect();
	    if (r.width < 4 || r.height < 4) return;
	    var hp = Math.round((r.width/MM + SEAM) / HP);
	    var ctl = [];
	    var seen = [];
	    KINDS.forEach(function(k){
	      [].forEach.call(s.querySelectorAll(k[0]), function(e){
	        if (seen.indexOf(e) >= 0) return;
	        seen.push(e);
	        var b = e.getBoundingClientRect();
	        if (b.width < 1) return;
	        ctl.push({
	          x: (b.left + b.width/2 - r.left) / MM,
	          y: (r.bottom - (b.top + b.height/2)) / MM,
	          kind: k[1],
	          diam: b.width / MM
	        });
	      });
	    });
	    out.push({
	      id: s.id ? s.id.replace(/-module$/,'') : (hdr?hdr.textContent.trim():'').toLowerCase().replace(/[^a-z0-9]+/g,'-'),
	      label: hdr ? hdr.textContent.trim() : '',
	      hp: hp,
	      controls: ctl
	    });
	  });
	  return JSON.stringify(out);
	})()`,
		rackspec.PxPerMM, rackspec.HP, rackspec.Seam,
		meshstl.PinControl, meshstl.ButtonControl,
		meshstl.KnobControl, meshstl.KnobControl,
		meshstl.ToggleControl, meshstl.ButtonControl, meshstl.LEDControl,
	)).(string)
	if !ok {
		fmt.Fprintln(os.Stderr, "modules: could not measure the layouts")
		return nil
	}
	var out []meshstl.PanelLayout
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		fmt.Fprintln(os.Stderr, "modules: reading the layouts:", err)
		return nil
	}
	return out
}

// manifestLen is how many modules the manifest at path lists, 0 for none.
func manifestLen(path string) int {
	data, err := os.ReadFile(path) //nolint:gosec // the manifest this tool writes
	if err != nil {
		return 0
	}
	var mods []json.RawMessage
	if json.Unmarshal(data, &mods) != nil {
		return 0
	}
	return len(mods)
}
