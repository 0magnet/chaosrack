//go:build !js

package uitool

// Subcommand parity: the page's panel against the native rack's, control by
// control.
//
//	chaosrack uitool parity --serve ./chaosrack-gio [--parity-update]
//
// It opens the page in a private headless browser at 1920x1080 and one device
// pixel a CSS pixel, with ?panelgl=off as the catalog is captured, and the
// native rack (chaosrack gio start, from a binary built with -tags gio) in an
// Xvfb of its own at the same size. Both start from the same controls
// (paritySets: the model still, its monitors off), are scrolled through, and
// their panels are stitched into one picture each. Every control's box, from
// the page's own picture (pkg/rackpic), is then compared: the mean difference
// of its pixels, 0 to 255. A control fails when that is over its limit in the
// baseline (testdata/parity.tsv), which records the differences known and
// accepted, so a run passes as things are and fails on anything new.
//
// A part of a control can be wrong and its mean say nothing: a label turned the
// other way, or gone. So every word and every tile of 16 pixels is held to a limit
// too (parityparts.go), with the exceptions in testdata/parity-parts.tsv. A rule
// between two columns that either panel does not show fails, and so does a style of
// the page that the panel's picture neither records nor leaves out by a list
// (pkg/rackpic styles.txt).
//
// The captures are kept in --parity-out, and --parity-from DIR compares those of
// another run again, with no browser and no native rack.
//
// The ranked list (rank.tsv), the worst controls side by side (page, native,
// their difference) and both stitched pictures are written to --parity-out.

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/rackpic"
)

var (
	parityNative   = fs.String("native", "", "parity: the chaosrack binary built with -tags gio that draws the native rack (default --serve's)")
	parityOut      = fs.String("parity-out", "parity-out", "parity: where the ranked differences, the worst crops and both stitched panels go")
	parityBaseline = fs.String("parity-baseline", "pkg/uitool/testdata/parity.tsv", "parity: each control's accepted difference")
	parityUpdate   = fs.Bool("parity-update", false, "parity: write the baseline from this run instead of checking against it")
	parityCrops    = fs.Int("parity-crops", 24, "parity: how many of the worst controls to write side by side")
	parityPartsOf  = fs.String("parity-parts", "pkg/uitool/testdata/parity-parts.tsv", "parity: the words and tiles that may be more unlike than the rest, and why")
	parityFrom     = fs.String("parity-from", "", "parity: compare the captures that another run left in this folder, and start nothing")
	parityLimit    = fs.Float64("parity-limit", 3, "parity: the limit of a control the baseline does not name")
)

// The screen both front ends are shown on, as the catalog is captured.
const (
	parityW = 1920
	parityH = 1080
)

// paritySets are the controls both front ends start on: the model held
// still, and the monitors, which show the turning model, off.
var paritySets = []string{
	"auto-rotate=0",
	"view-mon-on=0",
	"rec-mon-on=0",
	"bay-visual-0-mon-on=0",
}

// parityPose is the model's pose on both, X, Y and Z in degrees: the
// page's link (rot=) and the native rack's --pose set it.
const parityPose = "20,30,0"

// parityPrepare sets the browser up as parity needs it, before setUp starts it.
func parityPrepare() {
	if *parityFrom != "" {
		return // nothing is started
	}
	*headless = true
	browserLook.window = strconv.Itoa(parityW) + "," + strconv.Itoa(parityH)
	browserLook.scale = "1"
	browserLook.angle = *parityAngle
	browserLook.query = "?panelgl=off#globe&rot=" + parityPose
}

// childrenStop stops everything started so far, so the page and the native
// rack never run at once.
func childrenStop() {
	for i := len(atExit) - 1; i >= 0; i-- {
		atExit[i]()
	}
	atExit = nil
}

// parityPanel is one front end's panel stitched from its scrolled screens, in
// the screen's columns and the frame's rows: row y is the frame's row y, whatever was
// scrolled. rows says which rows a screen filled.
type parityPanel struct {
	img  *image.RGBA
	rows []bool
}

func parityPanelNew(h int) *parityPanel {
	return &parityPanel{img: image.NewRGBA(image.Rect(0, 0, parityW, h)), rows: make([]bool, h)}
}

// paste copies screen rows y0..y1 of shot, where the frame's top is at
// screen row top, into the panel.
func (p *parityPanel) paste(shot *image.RGBA, y0, y1, top int) {
	for y := y0; y < y1; y++ {
		py := y - top
		if py < 0 || py >= len(p.rows) || y >= shot.Rect.Dy() {
			continue
		}
		copy(p.img.Pix[py*p.img.Stride:py*p.img.Stride+parityW*4], shot.Pix[y*shot.Stride:y*shot.Stride+parityW*4])
		p.rows[py] = true
	}
}

// filledTo is one past the last row a screen filled.
func (p *parityPanel) filledTo() int {
	for y := len(p.rows) - 1; y >= 0; y-- {
		if p.rows[y] {
			return y + 1
		}
	}
	return 0
}

// parityPage is what the page capture gives: its stitched panel, where the
// panel's window is on the screen, and every control's box.
type parityPage struct {
	passes     [2]*parityPanel
	frameLeft  int // the frame's left edge on the screen
	frameTop0  int // the frame's top on the screen, scrolled to the top
	view0      int // the screen rows the panel is seen through
	view1      int
	boxes      map[string]image.Rectangle // in the panel's pixels
	frameWidth float64
	picture    *rackpic.Picture
	left, k    float64  // where the picture's left edge is, and the screen's pixels to one of its
	unknown    []string // the styles that the picture does not have and no list says so of
}

func runParity() {
	if *parityFrom != "" {
		page, nat, err := parityCaptureRead(*parityFrom)
		if err != nil {
			fail("parity: %v", err)
		}
		if err := os.MkdirAll(*parityOut, 0o750); err != nil {
			fail("parity: %v", err)
		}
		parityHold(page, nat)
		return
	}
	if *serveBin == "" {
		fail("parity: --serve BIN is needed, a chaosrack built with -tags gio")
	}
	native := *parityNative
	if native == "" {
		native = *serveBin
	}
	if err := os.MkdirAll(*parityOut, 0o750); err != nil {
		fail("parity: %v", err)
	}
	start := time.Now()
	page, err := parityPageCapture()
	childrenStop()
	if err != nil {
		fail("parity: the page: %v", err)
	}
	fmt.Printf("parity: page captured in %s, %d controls, the frame at %d, %d, seen through rows %d to %d, %d rows\n", time.Since(start).Round(time.Second), len(page.boxes), page.frameLeft, page.frameTop0, page.view0, page.view1, len(page.passes[0].rows))
	start = time.Now()
	nat, err := parityNativeCapture(native, page)
	childrenStop()
	if err != nil {
		fail("parity: the native rack: %v", err)
	}
	fmt.Printf("parity: native captured in %s\n", time.Since(start).Round(time.Second))
	if err := parityCaptureWrite(*parityOut, page, nat); err != nil {
		fail("parity: %v", err)
	}
	parityHold(page, nat)
}

// parityHold holds the two panels against each other, reports, and exits with 1 when
// they differ more than they may.
func parityHold(page *parityPage, nat [2]*parityPanel) {
	live := parityLive(page.passes[0], page.passes[1], nat[0], nat[1])
	scores := parityCompare(page.passes[0], nat[0], live, page.boxes)
	base, err := parityBaselineRead(*parityBaseline)
	if err != nil && !*parityUpdate {
		fail("parity: the baseline: %v", err)
	}
	failed := parityJudge(scores, base)
	if err := parityReport(scores, page.passes[0], nat[0], failed); err != nil {
		fail("parity: %v", err)
	}
	partBase, err := parityPartsRead(*parityPartsOf)
	if err != nil {
		fail("parity: the parts' baseline: %v", err)
	}
	parts := parityParts(page.passes[0], nat[0], live, parityWords(page.picture.Items, page.left, page.k), page.boxes)
	partsOver := parityPartsJudge(parts, partBase)
	if err := parityPartsReport(parts, page.passes[0], nat[0], min(max(partsOver, 6), *parityCrops)); err != nil {
		fail("parity: %v", err)
	}
	rules := parityRules(page.picture.Items, page.left, page.k)
	gone := parityRulesMissing(page.passes[0], nat[0], rules)
	fmt.Printf("parity: %d words and tiles, %d over their limit; %d rules between columns, %d missing; %d styles unknown to the picture\n", len(parts), partsOver, len(rules), len(gone), len(page.unknown))
	for _, s := range append(gone, page.unknown...) {
		fmt.Println("  ", s)
	}
	for i := range min(partsOver, 40) {
		fmt.Printf("   %.2f of %.2f  %s\n", parts[i].Unlike, parts[i].Limit, parts[i].key())
	}
	// The baseline this run would write, to take from CI's artifact when a
	// difference is meant.
	if err := parityBaselineWrite(filepath.Join(*parityOut, "parity.tsv"), scores, base); err != nil {
		fail("parity: %v", err)
	}
	if *parityUpdate {
		if err := parityBaselineWrite(*parityBaseline, scores, base); err != nil {
			fail("parity: %v", err)
		}
		fmt.Printf("parity: baseline of %d controls written to %s\n", len(scores), *parityBaseline)
		return
	}
	if failed+partsOver+len(gone)+len(page.unknown) > 0 {
		fmt.Printf("parity: %d of %d controls differ more than their limit; see %s\n", failed, len(scores), *parityOut)
		exit(1)
	}
	fmt.Printf("parity: %d controls within their limits\n", len(scores))
}

// parityFilledJS is whether the page's terminal, which holds the panel, fills
// the window to within a row.
const parityFilledJS = `(function(){
	var s=document.querySelector('.xterm-screen');
	return innerHeight===%d && !!s && Math.abs(s.getBoundingClientRect().height-innerHeight)<20;
})()`

// parityPageFit waits for the page to have taken the window's new size. The
// terminal refits a frame or more after the resize, which on a runner without
// a GPU can be seconds, and until then the panel is 100 rows too high.
func parityPageFit(eval func(string) any, height int, wait time.Duration) error {
	for deadline := time.Now().Add(wait); ; time.Sleep(100 * time.Millisecond) {
		if filled, _ := eval(fmt.Sprintf(parityFilledJS, height)).(bool); filled { //nolint:errcheck // anything else is not yet
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("the page did not fill its window in %s", wait)
		}
	}
}

// parityPageCapture opens the page as parityPrepare set up, starts it on
// paritySets, and stitches its panel from screens scrolled through it.
func parityPageCapture() (*parityPage, error) {
	c, err := dial()
	if err != nil {
		return nil, err
	}
	defer c.Close() //nolint:errcheck // done with the page
	if _, err := c.Call("Emulation.setDeviceMetricsOverride", map[string]any{"width": parityW, "height": parityH, "deviceScaleFactor": 1, "mobile": false}); err != nil {
		return nil, err
	}
	if err := parityPageFit(c.Eval, parityH, 30*time.Second); err != nil {
		return nil, err
	}
	c.Eval(`document.fonts.ready.then(function(){return 1})`)
	for _, s := range paritySets {
		id, v, _ := strings.Cut(s, "=")
		c.Eval(fmt.Sprintf(`window.rackctl.set(%q,%q)`, id, v))
	}
	time.Sleep(2 * time.Second)
	c.Eval(rackpic.Script())
	raw, ok := c.Eval(rackpic.CallPicture).(string)
	if !ok {
		return nil, errors.New("no picture from the page")
	}
	pic, err := rackpic.ParsePicture(raw)
	if err != nil {
		return nil, err
	}
	var geo struct {
		Left, Top, Width, View0, View1, Max float64
		Note                                string
	}
	g := c.Eval(`(function(){
		var f=document.querySelector('.rack-frame'), s=f.parentElement;
		while(s&&s.scrollHeight<=s.clientHeight+1)s=s.parentElement;
		window.__parityScroll=s; s.scrollTop=0;
		var fr=f.getBoundingClientRect(), sr=s.getBoundingClientRect();
		var m=document.createElement("span");m.style.cssText="font:13px monospace;position:absolute";m.textContent="MMMMMMMMMM";document.body.appendChild(m);var mw=m.getBoundingClientRect();m.remove();
		var chain=[];for(var e=f;e&&chain.length<8;e=e.parentElement){var r=e.getBoundingClientRect();chain.push((e.className||e.tagName).toString().slice(0,24)+"@"+r.left.toFixed(1)+","+r.top.toFixed(1)+" "+r.width.toFixed(1)+"x"+r.height.toFixed(1));}
		return JSON.stringify({Left:fr.left,Top:fr.top,Width:fr.width,View0:sr.top+s.clientTop,View1:sr.top+s.clientTop+s.clientHeight,Max:s.scrollHeight-s.clientHeight,Note:"mono "+mw.width.toFixed(2)+"x"+mw.height.toFixed(2)+" scrollbar "+(s.offsetWidth-s.clientWidth)+" | "+chain.join(" < ")});
	})()`)
	gs, _ := g.(string)
	if err := json.Unmarshal([]byte(gs), &geo); err != nil {
		return nil, fmt.Errorf("the panel's geometry: %v (%v)", err, g)
	}
	k := geo.Width / pic.W
	fmt.Println("parity: page frame", geo.Width, "wide, picture", pic.W, "x", pic.H, "|", geo.Note)
	p := &parityPage{
		frameLeft: int(math.Round(geo.Left)), frameTop0: int(math.Round(geo.Top)),
		view0: max(0, int(math.Ceil(geo.View0))), view1: min(parityH, int(math.Floor(geo.View1))),
		boxes: map[string]image.Rectangle{}, frameWidth: geo.Width,
	}
	p.picture, p.left, p.k = pic, geo.Left, k
	unknown, err := rackpic.StylesUnknownCall()
	if err != nil {
		return nil, err
	}
	answer := c.Eval("(function(){try{return " + unknown + "}catch(e){return {wrong:String(e)}}})()")
	said, ok := answer.(string)
	if !ok {
		return nil, fmt.Errorf("the page did not say what styles its panel has: %v", answer)
	}
	if err := json.Unmarshal([]byte(said), &p.unknown); err != nil {
		return nil, fmt.Errorf("the panel's styles: %v", err)
	}
	h := int(math.Ceil(pic.H*k)) + 2
	for id, b := range pic.Ctls {
		x := geo.Left
		r := image.Rect(int(math.Floor(x+b[0]*k)), int(math.Floor(b[1]*k)), int(math.Ceil(x+(b[0]+b[2])*k)), int(math.Ceil((b[1]+b[3])*k)))
		p.boxes[id] = r
	}
	step := p.view1 - p.view0 - 40
	// Twice, so what moves by itself between the two is known (parityLive).
	for pass := range p.passes {
		p.passes[pass] = parityPanelNew(h)
		for top := 0; ; top += step {
			top = min(top, int(geo.Max))
			got, _ := c.Eval(fmt.Sprintf(`new Promise(function(ok){window.__parityScroll.scrollTop=%d;requestAnimationFrame(function(){requestAnimationFrame(function(){setTimeout(function(){ok(window.__parityScroll.scrollTop)},250)})})})`, top)).(float64)
			shot, err := pageShot(c)
			if err != nil {
				return nil, err
			}
			p.passes[pass].paste(shot, p.view0, p.view1, p.frameTop0-int(got))
			if top >= int(geo.Max) {
				break
			}
		}
	}
	return p, nil
}

// parityRegister finds the screen row at which the frame's top sits in a
// native screen: the one, within from..to, whose panel rows match the page's
// panel best.
func parityRegister(page *parityPanel, shot *image.RGBA, view0, view1, from, to int) (top int, mean float64) {
	best, bestTop := math.Inf(1), from
	for top := from; top <= to; top++ {
		var s float64
		n := 0
		for y := view0; y < view1; y += 4 {
			py := y - top
			if py < 0 || py >= len(page.rows) || !page.rows[py] {
				continue
			}
			for x := 2; x < parityW; x += 7 {
				a, b := page.img.Pix[py*page.img.Stride+x*4:], shot.Pix[y*shot.Stride+x*4:]
				s += math.Abs(float64(a[0])-float64(b[0])) + math.Abs(float64(a[1])-float64(b[1])) + math.Abs(float64(a[2])-float64(b[2]))
				n++
			}
		}
		if n > 2000 && s/float64(n) < best {
			best, bestTop = s/float64(n), top
		}
	}
	return bestTop, best
}

// parityScore is how far one control is from the page.
type parityScore struct {
	ID    string
	Box   image.Rectangle
	Mean  float64 // mean difference of its still pixels, 0 to 255
	Shift float64 // the least mean difference with the native moved up to 2 pixels
	DX    int
	DY    int
	Live  float64 // the share of its pixels that moved by themselves
	Limit float64
	Note  string
}

// parityLiveMost is the share of a box's pixels moving by themselves past
// which it is not compared at all.
const parityLiveMost = 0.6

// parityLive marks the pixels that moved by themselves: different between
// either front end's two passes, and two pixels around them. A meter's
// readout or a scope's trace is left out of the comparison so.
func parityLive(passes ...*parityPanel) []bool {
	img := passes[0].img
	w, h := img.Rect.Dx(), img.Rect.Dy()
	moved := make([]bool, w*h)
	for i := 0; i+1 < len(passes); i += 2 {
		a, b := passes[i].img.Pix, passes[i+1].img.Pix
		for p := range moved {
			o := p * 4
			if absInt(int(a[o])-int(b[o])) > 6 || absInt(int(a[o+1])-int(b[o+1])) > 6 || absInt(int(a[o+2])-int(b[o+2])) > 6 {
				moved[p] = true
			}
		}
	}
	live := make([]bool, w*h)
	const grow = 2
	for y := range h {
		for x := range w {
			if !moved[y*w+x] {
				continue
			}
			for yy := max(0, y-grow); yy <= min(h-1, y+grow); yy++ {
				for xx := max(0, x-grow); xx <= min(w-1, x+grow); xx++ {
					live[yy*w+xx] = true
				}
			}
		}
	}
	return live
}

// parityCompare scores every box both panels show whole, leaving out the
// pixels live marks.
func parityCompare(page, nat *parityPanel, live []bool, boxes map[string]image.Rectangle) []parityScore {
	var out []parityScore
	for id, r := range boxes {
		r = r.Intersect(page.img.Rect).Intersect(nat.img.Rect.Inset(2))
		if r.Dx() < 3 || r.Dy() < 3 || !rowsFilled(page.rows, r) || !rowsFilled(nat.rows, r.Inset(-2)) {
			continue
		}
		s := parityScore{ID: id, Box: r}
		var moved int
		s.Mean, moved = meanDiffStill(page.img, nat.img, live, r, image.Point{})
		s.Live = float64(moved) / float64(r.Dx()*r.Dy())
		s.Shift = s.Mean
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				if v, _ := meanDiffStill(page.img, nat.img, live, r, image.Pt(dx, dy)); v < s.Shift-0.01 {
					s.Shift, s.DX, s.DY = v, dx, dy
				}
			}
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// meanDiffStill is meanDiff over the pixels of r that live does not mark,
// and how many it does.
func meanDiffStill(a, b *image.RGBA, live []bool, r image.Rectangle, d image.Point) (mean float64, moved int) {
	var s, n int
	w := a.Rect.Dx()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		pa := a.Pix[y*a.Stride:]
		pb := b.Pix[(y+d.Y)*b.Stride:]
		for x := r.Min.X; x < r.Max.X; x++ {
			if live[y*w+x] {
				moved++
				continue
			}
			i, j := x*4, (x+d.X)*4
			s += absInt(int(pa[i])-int(pb[j])) + absInt(int(pa[i+1])-int(pb[j+1])) + absInt(int(pa[i+2])-int(pb[j+2]))
			n++
		}
	}
	if n == 0 {
		return 0, moved
	}
	return float64(s) / float64(3*n), moved
}

func rowsFilled(rows []bool, r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		if y < 0 || y >= len(rows) || !rows[y] {
			return false
		}
	}
	return true
}

// parityLimitLive marks a control the baseline leaves out: one whose pixels
// move by themselves, run to run.
const parityLimitLive = -1

// parityBaselineEntry is a control's line in the baseline.
type parityBaselineEntry struct {
	Limit float64
	Note  string
}

// parityBaselineRead reads the baseline: a line a control, its id, its
// limit ("live" to leave it out) and a note, tab separated; # starts a
// comment.
func parityBaselineRead(path string) (map[string]parityBaselineEntry, error) {
	f, err := os.Open(path) //nolint:gosec // the baseline named by a flag
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // read only
	out := map[string]parityBaselineEntry{}
	sc := bufio.NewScanner(f)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		fields := strings.SplitN(line, "\t", 3)
		if len(fields) < 2 {
			return nil, fmt.Errorf("%s:%d: want id, limit and a note, tab separated", path, n)
		}
		e := parityBaselineEntry{}
		if len(fields) == 3 {
			e.Note = fields[2]
		}
		if fields[1] == "live" {
			e.Limit = parityLimitLive
		} else if e.Limit, err = strconv.ParseFloat(fields[1], 64); err != nil {
			return nil, fmt.Errorf("%s:%d: %v", path, n, err)
		}
		out[fields[0]] = e
	}
	return out, sc.Err()
}

// parityBaselineFor is the limit a measured difference gets: room for the
// last bit of noise between runs, and no more, so a pixel's shift still
// shows.
func parityBaselineFor(mean float64) float64 {
	return math.Ceil((mean+max(0.6, mean*0.06))*10) / 10
}

// parityBaselineWrite writes the baseline from scores, keeping old's notes
// and its live controls.
func parityBaselineWrite(path string, scores []parityScore, old map[string]parityBaselineEntry) error {
	var b strings.Builder
	b.WriteString("# The page's panel against the native rack's, control by control: chaosrack\n")
	b.WriteString("# uitool parity. A control's limit is the mean difference of its pixels\n")
	b.WriteString("# (0 to 255) allowed, written by --parity-update from a run on CI. \"live\"\n")
	b.WriteString("# leaves a control out. A note says why a difference is accepted.\n")
	for _, s := range scores {
		e, ok := old[s.ID]
		limit := strconv.FormatFloat(max(parityBaselineFor(s.Mean), *parityLimit), 'f', 1, 64)
		if ok && e.Limit == parityLimitLive {
			limit = "live"
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\n", s.ID, limit, e.Note)
	}
	return os.WriteFile(path, []byte(b.String()), 0o600)
}

// parityJudge gives each score its limit and counts those over it.
func parityJudge(scores []parityScore, base map[string]parityBaselineEntry) int {
	failed := 0
	for i := range scores {
		s := &scores[i]
		s.Limit = *parityLimit
		if e, ok := base[s.ID]; ok {
			s.Limit, s.Note = e.Limit, e.Note
		}
		if s.Limit != parityLimitLive && s.Live <= parityLiveMost && s.Mean > s.Limit {
			failed++
		}
	}
	return failed
}

// parityReport writes rank.tsv, worst first, both panels, and the worst
// controls side by side.
func parityReport(scores []parityScore, page, nat *parityPanel, failed int) error {
	ranked := append([]parityScore(nil), scores...)
	over := func(s parityScore) float64 {
		if s.Limit == parityLimitLive || s.Live > parityLiveMost {
			return math.Inf(-1)
		}
		return s.Mean - s.Limit
	}
	sort.SliceStable(ranked, func(i, j int) bool { return over(ranked[i]) > over(ranked[j]) })
	var b strings.Builder
	b.WriteString("rank\tid\tmean\tlimit\tover\tshifted\tlive\tdx\tdy\tx\ty\tw\th\tnote\n")
	for i, s := range ranked {
		limit := strconv.FormatFloat(s.Limit, 'f', 1, 64)
		if s.Limit == parityLimitLive {
			limit = "live"
		}
		fmt.Fprintf(&b, "%d\t%s\t%.2f\t%s\t%.2f\t%.2f\t%.2f\t%d\t%d\t%d\t%d\t%d\t%d\t%s\n", i+1, s.ID, s.Mean, limit, over(s), s.Shift, s.Live, s.DX, s.DY,
			s.Box.Min.X, s.Box.Min.Y, s.Box.Dx(), s.Box.Dy(), s.Note)
	}
	if err := os.WriteFile(filepath.Join(*parityOut, "rank.tsv"), []byte(b.String()), 0o600); err != nil {
		return err
	}
	n := *parityCrops
	if failed == 0 && !*parityUpdate {
		n = min(n, 6)
	}
	for i := 0; i < len(ranked) && i < n; i++ {
		s := ranked[i]
		paritySide(page.img, nat.img, s.Box.Inset(-6), 4, filepath.Join(*parityOut, fmt.Sprintf("%03d-%s.png", i+1, s.ID)))
	}
	return nil
}

// paritySide writes r of a and of b, each z times, side by side, and their
// difference three times as strong beside them.
func paritySide(a, b *image.RGBA, r image.Rectangle, z int, out string) {
	r = r.Intersect(a.Rect).Intersect(b.Rect)
	w, h := r.Dx()*z, r.Dy()*z
	m := image.NewRGBA(image.Rect(0, 0, 3*w+2*z, h))
	draw.Draw(m, m.Rect, &image.Uniform{color.RGBA{0, 90, 160, 255}}, image.Point{}, draw.Src)
	for y := range r.Dy() {
		for x := range r.Dx() {
			p, q := a.RGBAAt(r.Min.X+x, r.Min.Y+y), b.RGBAAt(r.Min.X+x, r.Min.Y+y)
			d := func(u, v uint8) uint8 { return uint8(min(255, 3*absInt(int(u)-int(v)))) } //nolint:gosec // clamped
			dc := color.RGBA{d(p.R, q.R), d(p.G, q.G), d(p.B, q.B), 255}
			for yy := range z {
				for xx := range z {
					m.SetRGBA(x*z+xx, y*z+yy, p)
					m.SetRGBA(w+z+x*z+xx, y*z+yy, q)
					m.SetRGBA(2*(w+z)+x*z+xx, y*z+yy, dc)
				}
			}
		}
	}
	savePNG(out, m)
}
