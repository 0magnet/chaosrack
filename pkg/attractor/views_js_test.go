//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/go-gl/mathgl/mgl32"
)

// One view is the whole canvas; two split it with a gutter and must tile it
// exactly — a rounding error here is a column of pixels one view clears and
// the other never draws into.
func TestViewRectsTileTheCanvas(t *testing.T) {
	savedW, savedH, savedSplit := gpu.width, gpu.height, grid.countF
	defer func() { gpu.width, gpu.height, grid.countF = savedW, savedH, savedSplit }()

	gpu.width, gpu.height = 1281, 720 // odd, so the halves cannot be equal

	grid.countF = 0 // one cell
	one := viewRects()
	if len(one) != 1 {
		t.Fatalf("unsplit gave %d rects", len(one))
	}
	if one[0] != [4]int{0, 0, gpu.width, gpu.height} {
		t.Errorf("unsplit rect = %v, want the whole canvas", one[0])
	}

	grid.countF = 1 // two cells
	two := viewRects()
	if len(two) != 2 {
		t.Fatalf("split gave %d rects", len(two))
	}
	l, r := two[0], two[1]
	if l[0] != 0 || l[1] != 0 || r[1] != 0 {
		t.Errorf("rects are not flush with the canvas: %v %v", l, r)
	}
	if l[3] != gpu.height || r[3] != gpu.height {
		t.Errorf("a view is not full height: %v %v", l, r)
	}
	if got := r[0] + r[2]; got != gpu.width {
		t.Errorf("the right view ends at %d, want the canvas edge %d", got, gpu.width)
	}
	if gap := r[0] - (l[0] + l[2]); gap != viewGap {
		t.Errorf("gutter is %d, want %d", gap, viewGap)
	}
	// Neither view may be wider than the other by more than the rounding
	// the odd width forces.
	if d := l[2] - r[2]; d > 1 || d < -1 {
		t.Errorf("views differ in width by %d: %v %v", d, l, r)
	}
}

// A canvas too narrow to split must still give usable rects rather than a
// zero or negative width, which GL rejects.
func TestViewRectsSurviveATinyCanvas(t *testing.T) {
	savedW, savedH, savedSplit := gpu.width, gpu.height, grid.countF
	defer func() { gpu.width, gpu.height, grid.countF = savedW, savedH, savedSplit }()

	grid.countF = 1 // two cells
	for _, w := range []int{0, 1, 2, 3, 4} {
		gpu.width, gpu.height = w, 100
		for i, r := range viewRects() {
			if r[2] < 1 || r[3] < 1 {
				t.Errorf("width %d: rect %d is %v, which GL will reject", w, i, r)
			}
		}
	}
}

// The grid tiles without leaving a cell off the edge, at every size the
// dial offers.
func TestGridTilesAtEverySize(t *testing.T) {
	savedW, savedH, savedN := gpu.width, gpu.height, grid.countF
	defer func() { gpu.width, gpu.height, grid.countF = savedW, savedH, savedN }()
	gpu.width, gpu.height = 1281, 721 // odd both ways

	for idx, want := range viewCounts {
		grid.countF = float32(idx)
		rects := viewRects()
		if want == 1 {
			if len(rects) != 1 {
				t.Errorf("size %d gave %d rects", want, len(rects))
			}
			continue
		}
		if len(rects) != want {
			t.Fatalf("size %d gave %d rects", want, len(rects))
		}
		cols, rows := GridShape(want)
		if cols*rows < want {
			t.Errorf("size %d: a %dx%d grid cannot hold it", want, cols, rows)
		}
		for i, r := range rects {
			if r[2] < 1 || r[3] < 1 {
				t.Errorf("size %d cell %d is %v, which GL will reject", want, i, r)
			}
			if r[0] < 0 || r[1] < 0 || r[0]+r[2] > gpu.width || r[1]+r[3] > gpu.height {
				t.Errorf("size %d cell %d is %v, outside the canvas %dx%d",
					want, i, r, gpu.width, gpu.height)
			}
		}
	}
}

// A sweep spreads a parameter over its own range, ends included: the first
// cell is the minimum and the last the maximum, or a contact sheet is not
// showing the range it claims to.
func TestSweepSpansTheRangeEndToEnd(t *testing.T) {
	if got := SweepFrac(0, 9); got != 0 {
		t.Errorf("first cell sits at %v, want 0", got)
	}
	if got := SweepFrac(8, 9); got != 1 {
		t.Errorf("last cell sits at %v, want 1", got)
	}
	if got := SweepFrac(4, 9); got < 0.49 || got > 0.51 {
		t.Errorf("middle cell sits at %v, want about 0.5", got)
	}
	// One cell has nowhere to be but the start, and must not divide by zero.
	if got := SweepFrac(0, 1); got != 0 {
		t.Errorf("single cell sits at %v", got)
	}
	// Out of range indices clamp rather than running off the ramp.
	if got := SweepFrac(-3, 4); got != 0 {
		t.Errorf("negative index gave %v", got)
	}
	if got := SweepFrac(99, 4); got != 1 {
		t.Errorf("index past the end gave %v", got)
	}
}

// The dial's tables have to line up, as every other rotary's do.
func TestSweepAndGridTablesLineUp(t *testing.T) {
	if len(grid.sweepIDs) != len(grid.sweepNames) || len(grid.sweepIDs) != len(grid.sweepRing) {
		t.Errorf("sweep: %d ids, %d names, %d ring",
			len(grid.sweepIDs), len(grid.sweepNames), len(grid.sweepRing))
	}
	if len(viewCounts) != len(viewCountNames) || len(viewCounts) != len(viewCountRing) {
		t.Errorf("grid: %d counts, %d names, %d ring",
			len(viewCounts), len(viewCountNames), len(viewCountRing))
	}
	// Every numeric sweep target must name a real field, or the sweep
	// silently does nothing.
	inst := newStereoInst()
	for i, id := range grid.sweepIDs {
		if id == "" || id[0] == '#' {
			continue
		}
		if inst.field(id) == nil {
			t.Errorf("sweep target %d (%s) names no field", i, id)
		}
	}
}

// A sweep is only running when there is more than one cell to spread it
// over; announcing one on a single view would mark a knob that is still
// setting the value.
func TestSweepActiveNeedsBothATargetAndAGrid(t *testing.T) {
	savedN, savedP := grid.countF, grid.sweepParamF
	defer func() { grid.countF, grid.sweepParamF = savedN, savedP }()

	for _, c := range []struct {
		n, p float32
		want bool
	}{
		{0, 0, false}, // one view, no target
		{0, 1, false}, // one view, a target: nothing to spread it over
		{2, 0, false}, // four views, no target: four copies
		{2, 1, true},  // four views and a target
	} {
		grid.countF, grid.sweepParamF = c.n, c.p
		if got := sweepActive(); got != c.want {
			t.Errorf("grid %v target %v: active = %v, want %v", c.n, c.p, got, c.want)
		}
	}
}

// The dial, its labels and its options are three lists bound by index, and
// every one of the three has been the site of a bug: a dial with more
// options than labels silently loses its last positions, one with more
// labels than options points at nothing. They are built in one loop now,
// so what this guards is that the loop keeps them equal for every mode —
// including the modes that contribute no numeric target at all.
func TestSweepTablesLineUpForEveryMode(t *testing.T) {
	savedIDs, savedNames, savedRing := grid.sweepIDs, grid.sweepNames, grid.sweepRing
	savedMode, savedP := grid.sweepDialMode, grid.sweepParamF
	defer func() {
		grid.sweepIDs, grid.sweepNames, grid.sweepRing = savedIDs, savedNames, savedRing
		grid.sweepDialMode, grid.sweepParamF = savedMode, savedP
	}()

	for mode := range modeInfo {
		grid.sweepDialMode = "" // force the rebuild
		grid.setSweepTargets(mode)
		if len(grid.sweepIDs) != len(grid.sweepNames) || len(grid.sweepIDs) != len(grid.sweepRing) {
			t.Errorf("%s: %d ids, %d names, %d ring labels",
				mode, len(grid.sweepIDs), len(grid.sweepNames), len(grid.sweepRing))
		}
		if len(grid.sweepIDs) < 3 {
			t.Errorf("%s: %d targets, want at least none + the two colorings",
				mode, len(grid.sweepIDs))
		}
		if grid.sweepIDs[0] != "" {
			t.Errorf("%s: the first target is %q, want none", mode, grid.sweepIDs[0])
		}
		// The colorings after the parameters, then a flow's start, then the
		// numeric color settings: a permalink holds a position, so they must
		// not move.
		all := len(grid.sweepIDs)
		if LoopSweepable(mode) {
			all-- // the Looper's layers come after everything a link of before could hold
			if grid.sweepIDs[all] != SweepLoop {
				t.Errorf("%s: the last target is %q, want %q", mode, grid.sweepIDs[all], SweepLoop)
			}
		}
		for all > 0 && GridSweepsPath(mode, grid.sweepIDs[all-1]) {
			all-- // a flow's or a map's constants, which came later too
		}
		end := all - len(GridColorParams)
		for i, p := range GridColorParams {
			if grid.sweepIDs[end+i] != p.ID {
				t.Errorf("%s: target %d is %q, want %q", mode, end+i, grid.sweepIDs[end+i], p.ID)
			}
		}
		if startSweepable(mode) {
			if grid.sweepIDs[end-1] != "#start" {
				t.Errorf("%s: a flow's target before the color settings is %q, want #start", mode, grid.sweepIDs[end-1])
			}
			end--
		} else if slices.Contains(grid.sweepIDs, "#start") {
			t.Errorf("%s is not a flow, but offers a start sweep", mode)
		}
		last := grid.sweepIDs[end-2 : end]
		if last[0] != "#src" || last[1] != "#map" {
			t.Errorf("%s: the colorings do not follow the parameters: %v", mode, last)
		}
		// Every numeric target must name a real parameter with a real
		// range, or the sweep silently does nothing.
		for _, id := range grid.sweepIDs[1 : end-2] {
			lo, hi, ok := paramRange(mode, id)
			if !ok {
				t.Errorf("%s: target %s is in no parameter table", mode, id)
			} else if hi <= lo {
				t.Errorf("%s: target %s has an empty range %v..%v", mode, id, lo, hi)
			}
		}
	}
}

// A sweep of a model that goes on from the last frame would show each cell the
// one before it, so the dial offers it only for a flow or a map whose cells
// each run a path of their own. The colorings, which are recomputed per pass,
// are offered everywhere.
func TestNumericSweepsOnlyWhereTheyAreTrue(t *testing.T) {
	savedIDs, savedNames, savedRing := grid.sweepIDs, grid.sweepNames, grid.sweepRing
	savedMode, savedP := grid.sweepDialMode, grid.sweepParamF
	defer func() {
		grid.sweepIDs, grid.sweepNames, grid.sweepRing = savedIDs, savedNames, savedRing
		grid.sweepDialMode, grid.sweepParamF = savedMode, savedP
	}()

	numeric := func(mode string) int {
		grid.sweepDialMode = ""
		grid.setSweepTargets(mode)
		n := 0
		for _, id := range grid.sweepIDs {
			if id != "" && !SweepColors(id) && id != SweepStart {
				n++
			}
		}
		return n
	}
	for mode, info := range modeInfo {
		n := numeric(mode)
		switch info.Class {
		case ClassFlow3D, ClassFlow4D, ClassMap:
			if n != 0 && !GridPathed(mode) {
				t.Errorf("%s integrates, so its %d numeric sweep targets would "+
					"each show the cell before it", mode, n)
			}
		case ClassParametric:
			// The delay embeddings live here too, and they rebuild from
			// the audio window rather than integrating.
			if n != 0 && !isAudioEmbedding(mode) {
				t.Errorf("%s traces a curve in time, so its %d numeric sweep "+
					"targets would each show the cell before it", mode, n)
			}
		}
		if n < 0 {
			t.Errorf("%s: the colorings are missing", mode)
		}
	}
	// And at least one mode does offer numeric targets, or the gate above
	// is passing by switching the whole feature off.
	if numeric("stereo") < 3 {
		t.Errorf("the stereo embedding offers %d numeric sweep targets", numeric("stereo"))
	}
}

// Switching modes must not leave the dial pointed at position 4 of a list
// it is no longer showing.
func TestModeChangeResetsTheSweep(t *testing.T) {
	savedIDs, savedNames, savedRing := grid.sweepIDs, grid.sweepNames, grid.sweepRing
	savedMode, savedP := grid.sweepDialMode, grid.sweepParamF
	defer func() {
		grid.sweepIDs, grid.sweepNames, grid.sweepRing = savedIDs, savedNames, savedRing
		grid.sweepDialMode, grid.sweepParamF = savedMode, savedP
	}()

	grid.sweepDialMode = ""
	grid.setSweepTargets("stereo")
	grid.sweepParamF = 2
	target := grid.sweepTarget()
	if target == "" {
		t.Fatal("nothing at position 2 of the stereo list")
	}
	// The same mode again changes nothing and must leave the dial alone.
	if grid.setSweepTargets("stereo") {
		t.Error("the same mode rebuilt the dial")
	}
	if grid.sweepTarget() != target {
		t.Errorf("the dial moved to %q on a no-op rebuild", grid.sweepTarget())
	}
	if !grid.setSweepTargets("lorenz") {
		t.Fatal("a mode with different parameters did not rebuild the dial")
	}
	if grid.sweepParamF != 0 {
		t.Errorf("the dial stayed at %v across a mode change", grid.sweepParamF)
	}
	// And the index is always in range, whatever it was before.
	if grid.sweepTarget() != "" {
		t.Errorf("after a mode change the dial reads %q, want none", grid.sweepTarget())
	}
}

// The range knobs the sweep reads have to exist in the markup, or from and
// to are package variables nothing can move.
func TestSweepMarkupCarriesItsControls(t *testing.T) {
	for _, id := range []string{"sweep-p", "sweep-p-stack", "sweep-lo", "sweep-hi",
		"sweep-lo-cell", "sweep-hi-cell", "slider-value-swlo", "slider-value-swhi",
		"rst-swlo", "rst-swhi", "view-n", "view-n-stack"} {
		if !strings.Contains(controlsBody, `id="`+id+`"`) {
			t.Errorf("no %s in the panel markup", id)
		}
	}
	// The grid dial's options ARE static, so they still have to be counted
	// against its table.
	i := strings.Index(controlsBody, `id="view-n"`)
	end := strings.Index(controlsBody[i:], "</select>")
	if got := strings.Count(controlsBody[i:i+end], "<option "); got != len(viewCounts) {
		t.Errorf("the grid dial offers %d options and the table has %d sizes",
			got, len(viewCounts))
	}
}

// sweepTo points the dial at a target by id, which is how a test names one
// now that the positions are per mode.
func sweepTo(t *testing.T, mode, id string) {
	t.Helper()
	grid.sweepDialMode = ""
	grid.setSweepTargets(mode)
	for i, got := range grid.sweepIDs {
		if got == id {
			grid.sweepParamF = float32(i)
			return
		}
	}
	t.Fatalf("%s offers no sweep target %s", mode, id)
}

// The sweep is a SOURCE, not a value: it must put the knob's own setting
// back when the pass is over, or turning the sweep off would leave the
// last cell's value behind.
func TestSweepRestoresTheKnob(t *testing.T) {
	savedIDs, savedNames, savedRing := grid.sweepIDs, grid.sweepNames, grid.sweepRing
	savedMode, savedP := grid.sweepDialMode, grid.sweepParamF
	defer func() {
		grid.sweepIDs, grid.sweepNames, grid.sweepRing = savedIDs, savedNames, savedRing
		grid.sweepDialMode, grid.sweepParamF = savedMode, savedP
	}()

	inst := newStereoInst()
	prev := stereo
	stereo = inst
	defer func() { stereo = prev }()

	inst.tau = 123
	sweepTo(t, "stereo", "stereo-tau")
	restore := applySweep("stereo", 3, 9)
	if inst.tau == 123 {
		t.Error("the sweep did not set the cell's value")
	}
	restore()
	if inst.tau != 123 {
		t.Errorf("the knob's value came back as %v, want 123", inst.tau)
	}

	// Each cell gets a DIFFERENT value, or a sweep is nine copies.
	seen := map[float32]bool{}
	for i := range 9 {
		r := applySweep("stereo", i, 9)
		seen[inst.tau] = true
		r()
	}
	if len(seen) < 9 {
		t.Errorf("nine cells produced %d distinct values", len(seen))
	}

	// With no sweep selected nothing is touched at all.
	grid.sweepParamF = 0
	inst.tau = 55
	applySweep("stereo", 3, 9)()
	if inst.tau != 55 {
		t.Errorf("a sweep of none changed the value to %v", inst.tau)
	}
}

// The color sweeps step through their lists and restore the globals.
func TestColorSweepStepsAndRestores(t *testing.T) {
	savedIDs, savedNames, savedRing := grid.sweepIDs, grid.sweepNames, grid.sweepRing
	savedMode, savedP := grid.sweepDialMode, grid.sweepParamF
	savedSrc, savedCols := style.gradientSource, style.gradientColors
	defer func() {
		grid.sweepIDs, grid.sweepNames, grid.sweepRing = savedIDs, savedNames, savedRing
		grid.sweepDialMode, grid.sweepParamF = savedMode, savedP
		style.gradientSource, style.gradientColors = savedSrc, savedCols
	}()

	sweepTo(t, "stereo", "#src")
	style.gradientSource = 2
	sources := SweepColorSources("stereo")
	n := len(sources)

	first := applySweep("stereo", 0, n)
	got := style.gradientSource
	first()
	if got != sources[0] {
		t.Errorf("first cell used source %d, want %d", got, sources[0])
	}
	if style.gradientSource != 2 {
		t.Errorf("the source was left at %d instead of restored", style.gradientSource)
	}

	last := applySweep("stereo", n-1, n)
	got = style.gradientSource
	last()
	if got != sources[n-1] {
		t.Errorf("last cell used source %d, want %d", got, sources[n-1])
	}

	// The colorings sweep in EVERY mode, including the ones with no
	// numeric target: a coloring is recomputed per pass wherever it is.
	sweepTo(t, "lorenz", "#map")
	style.gradientColors = 0
	r := applySweep("lorenz", 8, 9)
	got = style.gradientColors
	r()
	if got != SweepColorMaps[8] {
		t.Errorf("a flow's map sweep used %d, want %d", got, SweepColorMaps[8])
	}
	if style.gradientColors != 0 {
		t.Errorf("the map was left at %d instead of restored", style.gradientColors)
	}

	// A numeric color setting is given back too.
	sweepTo(t, "lorenz", "palette-shift")
	was := gradientShift
	gradientShift = 0.25
	defer func() { gradientShift = was }()
	r = applySweep("lorenz", 0, 9)
	at := gradientShift
	r()
	if at != -1 || gradientShift != 0.25 {
		t.Errorf("the shift was %v in the first cell and %v after, want -1 and 0.25", at, gradientShift)
	}
}

// The from and to knobs bound the sweep inside the parameter's range: with
// them turned in, the cells cover a slice in detail instead of the whole
// range coarsely, which is the whole reason they exist.
func TestSweepRangeKnobsBoundIt(t *testing.T) {
	savedIDs, savedNames, savedRing := grid.sweepIDs, grid.sweepNames, grid.sweepRing
	savedMode, savedP := grid.sweepDialMode, grid.sweepParamF
	savedLo, savedHi := grid.sweepLo, grid.sweepHi
	defer func() {
		grid.sweepIDs, grid.sweepNames, grid.sweepRing = savedIDs, savedNames, savedRing
		grid.sweepDialMode, grid.sweepParamF = savedMode, savedP
		grid.sweepLo, grid.sweepHi = savedLo, savedHi
	}()

	inst := newStereoInst()
	prev := stereo
	stereo = inst
	defer func() { stereo = prev }()

	sweepTo(t, "stereo", "stereo-tau")
	lo, hi, ok := paramRange("stereo", "stereo-tau")
	if !ok {
		t.Fatal("no range for stereo-tau")
	}

	read := func(i, n int) float32 {
		r := applySweep("stereo", i, n)
		v := inst.tau
		r()
		return v
	}

	grid.sweepLo, grid.sweepHi = 0, 1
	if got := read(0, 4); got != lo {
		t.Errorf("the first cell is %v, want the parameter's minimum %v", got, lo)
	}
	if got := read(3, 4); got != hi {
		t.Errorf("the last cell is %v, want the parameter's maximum %v", got, hi)
	}

	// Half the range, from the middle up.
	grid.sweepLo, grid.sweepHi = 0.5, 1
	mid := lo + (hi-lo)*0.5
	if got := read(0, 4); got != mid {
		t.Errorf("with from at 0.5 the first cell is %v, want %v", got, mid)
	}

	// Backwards, which is deliberate: neither knob clamps against the other.
	grid.sweepLo, grid.sweepHi = 1, 0
	if read(0, 4) <= read(3, 4) {
		t.Error("to below from did not run the sweep backwards")
	}
}

// A figure that fits the stage fits a cell of the grid: whichever way it is
// turned, a sphere of the reach the camera was fitted to stays inside the
// cell, however the cells are laid out.
func TestAFittedFigureStaysInsideItsCell(t *testing.T) {
	savedN, savedOvl, w, h := grid.countF, grid.overlay, gpu.width, gpu.height
	defer func() { grid.countF, grid.overlay, gpu.width, gpu.height = savedN, savedOvl, w, h }()
	grid.overlay = false
	const reach = 7
	for _, size := range [][2]int{{1600, 900}, {900, 1600}, {1000, 1000}} {
		gpu.width, gpu.height = size[0], size[1]
		for f := range viewCounts {
			grid.countF = float32(f)
			dist := fitDistFor(reach)
			// The sphere's outline, seen from dist with a 45° field: how far up
			// the view it comes, and across a view narrower than tall.
			up := reach / math.Sqrt(float64(dist*dist)-reach*reach) / math.Tan(math.Pi/8)
			r := viewRects()[0]
			across := up / (float64(r[2]) / float64(r[3]))
			if up > 1 || across > 1 {
				t.Errorf("%d cells on %dx%d: the figure reaches %.2f up and %.2f across its cell",
					grid.n(), size[0], size[1], up, across)
			}
		}
	}
}

// sweep2To points the down axis at a target, the way sweepTo points the
// across one. It does NOT reset the target lists: the two axes share them,
// and resetting would undo the across axis the caller just set.
func sweep2To(t *testing.T, id string) {
	t.Helper()
	for i, got := range grid.sweepIDs {
		if got == id {
			grid.sweep2ParamF = float32(i)
			return
		}
	}
	t.Fatalf("no sweep target %s to put on the down axis", id)
}

func saveSweepState(t *testing.T) {
	t.Helper()
	ids, names, ring := grid.sweepIDs, grid.sweepNames, grid.sweepRing
	mode, a, b := grid.sweepDialMode, grid.sweepParamF, grid.sweep2ParamF
	t.Cleanup(func() {
		grid.sweepIDs, grid.sweepNames, grid.sweepRing = ids, names, ring
		grid.sweepDialMode, grid.sweepParamF, grid.sweep2ParamF = mode, a, b
	})
}

// A lone sweep must keep spending the whole grid on itself — nine cells are
// nine values. It is only when a second axis needs the other direction that
// the first one gives up resolution for it, and the test is that it gives up
// exactly then and not before.
func TestALoneSweepSpendsEveryCellOnItself(t *testing.T) {
	saveSweepState(t)
	sweepTo(t, "stereo", "stereo-tau")
	grid.sweep2ParamF = 0 // none

	seen := map[float32]bool{}
	for i := range 9 {
		across, down := sweepCellT(i, 9)
		seen[across] = true
		if down != 0 {
			t.Errorf("cell %d: down axis is %v with nothing on it, want 0", i, down)
		}
	}
	if len(seen) != 9 {
		t.Errorf("a lone sweep over 9 cells produced %d distinct values, want 9", len(seen))
	}
}

// With both axes set, the grid's own shape is the sweep: a column is one
// value of across and a row is one value of down. If that is not true the
// sheet is not a comparison — it is two variables scrambled together.
func TestTwoSweepsBecomeTheColumnsAndTheRows(t *testing.T) {
	saveSweepState(t)
	sweepTo(t, "stereo", "stereo-tau")
	sweep2To(t, "#map")

	// Square and oblong sheets alike: 6 is three by two, 12 four by three.
	for _, n := range []int{6, 9, 12} {
		twoSweepsCheck(t, n)
	}
}

func twoSweepsCheck(t *testing.T, n int) {
	t.Helper()
	cols, rows := GridShape(n)
	for i := range n {
		across, down := sweepCellT(i, n)
		wantAcross := SweepFrac(i%cols, cols)
		wantDown := SweepFrac(i/cols, rows)
		if across != wantAcross || down != wantDown {
			t.Errorf("cell %d of %dx%d: got (%v,%v), want (%v,%v)",
				i, cols, rows, across, down, wantAcross, wantDown)
		}
	}
	// Every cell in a column shares its across value, every cell in a row
	// its down value, and no two cells share both.
	pairs := map[[2]float32]bool{}
	for i := range n {
		p := [2]float32{}
		p[0], p[1] = sweepCellT(i, n)
		if pairs[p] {
			t.Errorf("cell %d repeats the pair %v — a cell of the sheet says nothing new", i, p)
		}
		pairs[p] = true
	}
}

// Rows and columns varying the same parameter is not a comparison: the
// diagonal would be the only honest cell and the rest would be duplicates.
// The down axis yields, and must read as OFF everywhere — including to the
// code that marks knobs and shows the range pair.
func TestTheTwoAxesRefuseToShareATarget(t *testing.T) {
	saveSweepState(t)
	sweepTo(t, "stereo", "stereo-tau")
	sweep2To(t, "stereo-tau")

	if got := grid.sweepTarget2(); got != "" {
		t.Errorf("down axis reports %q while across has the same target, want it off", got)
	}
	// And with it off, the across axis gets the whole grid back.
	seen := map[float32]bool{}
	for i := range 9 {
		a, _ := sweepCellT(i, 9)
		seen[a] = true
	}
	if len(seen) != 9 {
		t.Errorf("across axis fell back to %d values, want the full 9", len(seen))
	}
}

// Both axes are sources, so both have to put their knobs back — and the
// undo has to run in reverse, or two axes that ever touched one value
// would restore the wrong one.
func TestBothAxesRestoreWhatTheyChanged(t *testing.T) {
	saveSweepState(t)

	inst := newStereoInst()
	prev := stereo
	stereo = inst
	t.Cleanup(func() { stereo = prev })

	prevCols := style.gradientColors
	t.Cleanup(func() { style.gradientColors = prevCols })

	inst.tau = 123
	style.gradientColors = 1
	sweepTo(t, "stereo", "stereo-tau")
	sweep2To(t, "#map")

	restore := applySweep("stereo", 5, 9)
	if inst.tau == 123 {
		t.Error("the across axis did not set the cell's parameter")
	}
	if style.gradientColors == 1 {
		t.Error("the down axis did not set the cell's color map")
	}
	restore()
	if inst.tau != 123 {
		t.Errorf("the across axis left %v behind, want the knob's 123", inst.tau)
	}
	if style.gradientColors != 1 {
		t.Errorf("the down axis left color map %d behind, want the knob's 1", style.gradientColors)
	}
}

// paramRange is a parameter's range in the model's own table.
func paramRange(mode, id string) (lo, hi float32, ok bool) {
	for _, pd := range attractorParams[mode] {
		if pd.ID == id {
			return pd.Min, pd.Max, true
		}
	}
	return 0, 0, false
}

// The Lattice was fitted to the model before it, a dot after the Lorenz.
func TestTheLatticeIsFittedToItsOwnVolume(t *testing.T) {
	saved, center := gpu.verts, sim.centerOffset
	defer func() { gpu.verts, sim.centerOffset = saved, center }()
	gpu.verts = []float32{50, 0, 90, -50, 0, 10}
	sim.centerOffset = [3]float32{0, 0, 24}
	var o openingView
	s, middle := o.measure("lattice", 2)
	if s == nil || s.Span() > 2 || middle != (mgl32.Vec3{}) {
		t.Errorf("the lattice is fitted about %v to %+v", middle, s)
	}
}
