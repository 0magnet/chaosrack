// Subcommand portraits: one still and one short loop per model, for the
// README's model reference — every entry of every category of the mode
// selector, not just the attractors the contact sheets cover.
//
//	chaosrack uitool portraits                       # docs/img/model/<key>.{jpg,gif}
//	chaosrack uitool portraits --pm turtle,globe      # just these
//	chaosrack uitool portraits --pgif=false           # stills only
//
// The list comes from attractor.Catalog(), so a model added to the registry
// gets an image here and a section in the README without either being edited.
//
// How each model is pictured is in portraittable.go. What the rack can draw
// natively it draws here, in process (portraitrack.go); a fault of a picture
// (picturecheck.go) ends the run with an error. The gallery GIFs next door are
// 8-11 MB each, so a portrait is a few seconds, small.

package uitool

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/cdp"
	"github.com/0magnet/chaosrack/pkg/attractor"
)

var (
	portDir    = fs.String("pdir", "docs/img/model", "output directory for the per-model portraits")
	portModels = fs.String("pm", "", "comma-separated model filter (default: every model in the catalog)")
	portStillP = fs.Int("pstill", 520, "still size in px")
	portGifP   = fs.Int("pgif-px", 260, "GIF frame size in px")
	portFrames = fs.Int("pframes", 96, "frames per portrait GIF")
	portWantGi = fs.Bool("pgif", true, "also write the loop GIF")
	portResume = fs.Bool("presume", false, "skip models whose still already exists")
	portColors = fs.Bool("pcolors", true, "walk the palette knob's four positions instead of shooting the default coloring")
	portExtras = fs.Bool("pextras", false, "capture ONLY the per-model Parameters shots, in the browser, and draw nothing")
)

// colorVariation is one setting of the Colors module's two knobs: gc is the
// PALETTE ring (1 mono, 2 two-color, 3 three-color, 4 rainbow) and gs is the
// gradient SOURCE ring (0 X, 1 Y, 2 Z, 3 trail).
type colorVariation struct{ gc, gs int }

// portraitVariations is what a portrait walks: all four positions of the
// palette ring, each on a different position of the source ring, so one loop
// shows both knobs rather than one model's default coloring fifty-seven times.
// Mono is last because it ignores the source entirely.
//
// The starting rotation follows the model's index, so consecutive entries in
// the README are not all photographed in the same color for their still.
func portraitVariations(idx int) []colorVariation {
	all := []colorVariation{{4, 3}, {3, 2}, {2, 0}, {1, 2}}
	out := make([]colorVariation, len(all))
	for i := range all {
		out[i] = all[(i+idx)%len(all)]
	}
	return out
}

func runPortraits() {
	if err := os.MkdirAll(*portDir, 0o750); err != nil {
		fmt.Fprintln(os.Stderr, "portraits:", err)
		os.Exit(1)
	}
	models := attractor.CatalogKeys()
	if *portModels != "" {
		models = strings.Split(*portModels, ",")
	}
	if *portExtras {
		captureParamsAll(models)
		return
	}
	var faults []string
	for i, m := range models {
		if *portResume && fileExists(filepath.Join(*portDir, m+".jpg")) {
			fmt.Printf("[%2d/%2d] %s — have it\n", i+1, len(models), m)
			continue
		}
		// Its colors by its place in the catalog, not in this run's list, so
		// a model looks the same however it is asked for.
		if why, ok := pagePictures[m]; ok {
			fmt.Printf("[%2d/%2d] %s  left as it is: %s\n", i+1, len(models), m, why)
			continue
		}
		idx := max(slices.Index(attractor.CatalogKeys(), m), 0)
		err := renderPortrait(m, idx)
		if err == nil {
			// A model that is many figures behind one knob: a still of each.
			err = renderForms(m, idx)
		}
		if err != nil {
			faults = append(faults, m+": "+err.Error())
			fmt.Printf("[%2d/%2d] %s: %v\n", i+1, len(models), m, err)
			continue
		}
		fmt.Printf("[%2d/%2d] %s  rendered\n", i+1, len(models), m)
	}
	if len(faults) > 0 {
		fmt.Fprintf(os.Stderr, "portraits: %d of %d models have no good picture:\n  %s\n", len(faults), len(models), strings.Join(faults, "\n  "))
		exit(1)
	}
	fmt.Println("portraits: done →", *portDir)
}

// captureParamsAll photographs the bank of every one of models that has one,
// in the browser: the only picture of a model that is of the page.
func captureParamsAll(models []string) {
	c, err := dial()
	if err != nil {
		fmt.Fprintln(os.Stderr, "portraits:", err)
		exit(1)
	}
	// Normalize persisted layout so framing does not depend on how the tab
	// was left.
	c.Eval(`Object.keys(localStorage).filter(function(k){return k.indexOf('wasmstuff-')===0;}).forEach(function(k){localStorage.removeItem(k);})`)
	gotoModel(c, "lorenz&ar=0&rot=20,0,0")
	waitForPanel(c)
	for i, m := range models {
		c.Eval(fmt.Sprintf(`(function(){var s=document.getElementById('mode-select'); s.value=%q; s.dispatchEvent(new Event('change',{bubbles:true}));})()`, m))
		waitForModelShown(c, m)
		got := captureParams(c, m)
		fmt.Printf("[%2d/%2d] %s  params %t\n", i+1, len(models), m, got)
	}
}

// waitForModelShown holds until the panel names model key on its MODEL
// display, which it rolls to a moment after the panel is up.
func waitForModelShown(c *cdp.Client, key string) {
	for range 40 {
		if v, _ := c.Eval(`(document.getElementById('mode-select')||{}).value`).(string); v == key {
			time.Sleep(1500 * time.Millisecond)
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
	fmt.Printf(" [%s never shown]", key)
}

// gotoModel puts the tab on one model by a fresh load of the page, so that
// nothing of the last one is left.
func gotoModel(c *cdp.Client, hash string) {
	c.Eval(fmt.Sprintf(`location.replace(location.origin+"/?mp=%d#"+%q)`, time.Now().UnixNano(), hash))
	time.Sleep(2 * time.Second)
}

// renderPortrait writes key's still and loop with chaosrack render, this
// binary's own: the same flags anyone can run.
//
// The pose is the page portraits': 20° about x. The loop tumbles it through
// six eased quarter turns, right and down by turns (--tumble), while the model
// runs as the page draws it at its defaults — each frame the next stretch of
// the 20 000-point trail (--live), so new trajectory redraws the figure
// every frame and the loop has no seam to hide — cropped to what is drawn
// across every frame (--crop) — and the colors walk the palette knob's
// positions (portraitVariations), one to a turn, each change falling where
// the camera is settled. The still is the whole figure, in the walk's first
// position.
func renderPortrait(key string, idx int) error {
	for _, v := range modelVariants[key] {
		v.stillOnly = true
		if err := renderRackPortrait(key, "-"+v.suffix, &v.rackPortrait); err != nil {
			return fmt.Errorf("%s: %w", v.suffix, err)
		}
	}
	rack, racked := rackPortraitOf(key)
	if racked {
		if err := renderRackPortrait(key, "", &rack); err != nil || !rack.figureLoop {
			return err
		}
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	var steps []string
	if *portColors {
		// One coloring a turn, so each change falls while the figure is
		// settled between turns.
		vars := portraitVariations(idx)
		for k := range portraitTurns {
			v := vars[k%len(vars)]
			steps = append(steps, fmt.Sprintf("%d/%s", v.gc, [...]string{"x", "y", "z", "trail"}[v.gs]))
		}
	}
	base := []string{"render", "--model", key, "--crop"}
	for _, s := range portraitSets[key] {
		base = append(base, "--set", s)
	}
	// A 3-D figure tumbles: six eased quarter turns, right and down by turns,
	// which come back to the start and show it from several sides. A map is
	// flat and drawn face-on; it holds still and its colors walk.
	turn := []string{"--tumble", strconv.Itoa(portraitTurns)}
	if f, ok := attractor.StaticFigure(key, 2); ok && f.Kind == attractor.FigurePoints {
		turn = nil
	} else {
		angle := "0.349066,0,0"
		if a, ok := portraitAngles[key]; ok {
			angle = a
		}
		base = append(base, "--angle", angle)
	}
	run := func(args ...string) error {
		out, err := exec.Command(self, append(base, args...)...).CombinedOutput() //nolint:gosec // this binary, with arguments built here
		if err != nil {
			return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	still := []string{"-o", filepath.Join(*portDir, key+".jpg"),
		"--width", strconv.Itoa(*portStillP), "--height", strconv.Itoa(*portStillP)}
	if len(steps) > 0 {
		still = append(still, "--walk", steps[0])
	}
	if racked {
		still = still[:0] // the rack drew it
	} else if err := run(still...); err != nil {
		return err
	}
	if !*portWantGi {
		return nil
	}
	loop := []string{"-o", filepath.Join(*portDir, key+".gif"),
		"--width", strconv.Itoa(*portGifP), "--height", strconv.Itoa(*portGifP),
		"--frames", strconv.Itoa(*portFrames), "--fps", "20", "--live"}
	if f, static := attractor.StaticFigure(key, 2); !static || f.Kind == attractor.FigurePoints || key == "sprottmorph" {
		// A flow or a map runs on — the Sprott Morph is a flow, built as a
		// figure because its coefficients are blended rather than registered: each frame the next stretch of the
		// page's default trail, 20 000 points, so the run is that many a
		// frame. A curve or a wireframe is drawn whole, as the page does.
		loop = append(loop, "--trail", "20000", "--points", strconv.Itoa(20000**portFrames))
	}
	loop = append(loop, turn...)
	if len(steps) > 0 {
		loop = append(loop, "--walk", strings.Join(steps, ","))
	}
	if err := run(loop...); err != nil {
		return err
	}
	return portraitFilesFault(key)
}

// waitForPanel holds until the wasm has built the control panel. A navigation
// returns a page whose DOM the Go side has not populated yet, and hiding the
// furniture before it exists hides nothing — which is how the first live
// spectrogram capture came back with the whole rack in shot.
// It waits for a MODULE, not for the shell. The shell exists as soon as the
// wasm starts building the panel and the modules appear a moment later, so
// waiting on the shell returns too early — which silently cost the module
// capture its four mode-owned modules once the app grew slow enough to boot
// for the gap to matter.
func waitForPanel(c *cdp.Client) {
	for range 60 {
		if n, ok := c.Eval(`document.querySelectorAll('.sect').length`).(float64); ok && n > 0 {
			// One more beat: the first module existing does not mean the last
			// one does.
			time.Sleep(600 * time.Millisecond)
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}

// hideChrome / showChrome leave the canvas and hide every other child of the
// body — the panel shell, the dock handle, the wasm switch, the overlays.
//
// Named-element hiding is what the older gallery captures do, and it rots:
// they still hide #controls-panel, which the panel-shell refactor replaced, so
// the dock button stayed on screen and dragged the bright bbox off-center.
// Whatever the furniture is called, it is not the canvas.
//
// The resize event afterwards matters: with the panel docked the renderer has
// centered the model in the space left over, and hiding the panel does not by
// itself tell it the space is back.
func hideChrome(c *cdp.Client) {
	c.Eval(`(function(){
	  // Each element's original display is recorded ONCE. Hiding twice — which
	  // the audio models do, because turning the generator on brings the panel
	  // back — would otherwise record 'none' as the original and leave the
	  // interface hidden for good. Re-hiding still happens; only the record
	  // of what to put back is kept from the first pass.
	  if (!window.__uitoolHidden) { window.__uitoolHidden = []; }
	  var known = window.__uitoolHidden.map(function(p){ return p[0]; });
	  // Everything but the model's canvas, however deep it is: from the
	  // canvas up, every sibling at every level. The canvas used to be the
	  // body's own child, and the panel another; now both are placements in
	  // the instrument's terminal (seat), and hiding the body's children
	  // but one left the panel over the portrait.
	  var hide = function(e){
	    if (e.tagName === 'SCRIPT' || e.tagName === 'STYLE') return;
	    if (known.indexOf(e) < 0) { window.__uitoolHidden.push([e, e.style.display]); known.push(e); }
	    e.style.display = 'none';
	  };
	  var keep = document.getElementById('gocanvas');
	  for (var a = keep; a && a.parentElement && a !== document.body; a = a.parentElement) {
	    [].forEach.call(a.parentElement.children, function(e){ if (e !== a) hide(e); });
	  }
	  window.dispatchEvent(new Event('resize'));
	})()`)
	time.Sleep(700 * time.Millisecond)
}

func showChrome(c *cdp.Client) {
	c.Eval(`(function(){
	  (window.__uitoolHidden || []).forEach(function(p){ p[0].style.display = p[1]; });
	  window.__uitoolHidden = null;
	  window.dispatchEvent(new Event('resize'));
	})()`)
}

// setColors turns the Colors module's two rings. The hidden <select>s behind
// the knobs are what the app listens to, which is also how the contact-sheet
// and gallery captures drive them.
func setColors(c *cdp.Client, gc, gs int) {
	c.Eval(fmt.Sprintf(`(function(){
	  var s=document.getElementById('gradient-source');
	  if(s){ s.value='%d'; s.dispatchEvent(new Event('change',{bubbles:true})); }
	  var g=document.getElementById('gradient-colors');
	  if(g){ g.value='%d'; g.dispatchEvent(new Event('change',{bubbles:true})); }
	})()`, gs, gc))
}

// captureParams photographs the Parameters module as it stands for one model.
//
// The module is not one thing: its knobs are the current system's, so the
// Lorenz entry's σ/ρ/β and the turtle's mod/seq/dim are different panels
// under the same header. A model reference that shows the figure without the
// controls that shape it is half an entry.
//
// Returns false when the model has no parameters of its own — the polyhedra
// and most of the geometry — in which case there is nothing to photograph and
// the README simply has no column for it.
func captureParams(c *cdp.Client, mode string) bool {
	// The model's parameters are positions of its bay's bank, programmed for
	// it (data-bank), so the module photographed is the bank they are shown
	// in. This looked for a module headed Parameters, and since the banks
	// replaced that module no model had had a Parameters shot taken.
	raw, _ := c.Eval(fmt.Sprintf(`(function(){
	  var cells = [].filter.call(document.querySelectorAll('[data-bank=%q]'), function(e){
	    return e.offsetParent !== null;
	  });
	  var s = cells.length ? cells[0].closest('.sect') : null;
	  if (!s) return '';
	  s.scrollIntoView({block:'center', inline:'center'});
	  var r = s.getBoundingClientRect();
	  // A module with a header and nothing under it is an empty module.
	  var knobs = s.querySelectorAll('.knob-ring, .knob-inner, input.numin, .led').length;
	  return JSON.stringify({x:r.left, y:r.top, w:r.width, h:r.height,
	    vw: window.innerWidth, knobs: knobs});
	})()`, mode)).(string)
	if raw == "" {
		return false
	}
	var box struct {
		X, Y, W, H, VW float64
		Knobs          int
	}
	if err := json.Unmarshal([]byte(raw), &box); err != nil || box.W < 8 || box.Knobs == 0 {
		return false
	}
	time.Sleep(350 * time.Millisecond) // let the scroll settle before measuring for real
	img, err := c.Screenshot()
	if err != nil {
		return false
	}
	b := img.Bounds()
	scale := 1.0
	if box.VW > 0 {
		scale = float64(b.Dx()) / box.VW
	}
	// Its sides and foot padded, its head not: over the bank is the model's
	// own canvas, and a margin there was a strip of whatever it was drawing.
	const pad = 6
	r := image.Rect(
		int((box.X-pad)*scale), int(box.Y*scale),
		int((box.X+box.W+pad)*scale), int((box.Y+box.H+pad)*scale),
	).Intersect(b)
	if r.Dx() < 8 || r.Dy() < 8 {
		return false
	}
	saveJPEG(filepath.Join(*portDir, mode+"-params.jpg"), cropTo(img, r), 88)
	return true
}

// portraitTurns is how many quarter turns a rendered portrait makes: six is
// the fewest, right and down by turns, that come back to the start.
const portraitTurns = 6

// portraitSets are knobs a model's portrait is drawn at other than its
// defaults: the turtle's whole trail is too long to make a picture of, so it
// is drawn with the short one.
var portraitSets = map[string][]string{
	"turtle": {"turtle-trail=2"},
}

// portraitAngles are the poses of models that 20° about x shows badly: a
// surface repeating along the axes has its sheets one behind another there.
var portraitAngles = map[string]string{"gyroid": "0.4,0.5,0", "algebraic": "0.4,0.5,0"}
