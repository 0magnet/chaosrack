package rackhost

import (
	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
	"math"
	"sync"
	"testing"
	"time"
)

// still is a rack drawing lorenz with nothing turning it, so that what
// changes between frames is the flow.
func still(t *testing.T, kv ...[2]string) *Rack {
	t.Helper()
	r := newRack(t)
	if r.selector == "" {
		t.Fatal("no model selector in the catalog")
	}
	set := append([][2]string{{r.selector, "lorenz"}, {"auto-rotate", "0"},
		{"rotation-controls-x", "0"}, {"rotation-controls-y", "0"}, {"rotation-controls-z", "0"}}, kv...)
	for _, c := range set {
		if err := r.Set(c[0], c[1]); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

// frameW is how wide a test frame is.
const frameW = 120

func frame(t *testing.T, r *Rack) []byte {
	t.Helper()
	m, err := r.Scene(frameW, 60, 2)
	if err != nil {
		t.Fatal(err)
	}
	return m.Px
}

// lit is how many pixels of a frame are drawn, and the mean x of them.
func lit(px []byte) (n int, meanX float64) {
	for i := 0; i+2 < len(px); i += 3 {
		if px[i] != sceneBack.R || px[i+1] != sceneBack.G || px[i+2] != sceneBack.B {
			n++
			meanX += float64((i / 3) % frameW)
		}
	}
	if n > 0 {
		meanX /= float64(n)
	}
	return n, meanX
}

// A flow runs on from frame to frame, as the page's does, and Pause holds it.
func TestTheFlowRunsAndPauseHoldsIt(t *testing.T) {
	r := still(t)
	a, b := frame(t, r), frame(t, r)
	if string(a) == string(b) {
		t.Error("two frames of lorenz are the same: the flow is not running")
	}
	if err := r.Set("pause-sw", "1"); err != nil {
		t.Fatal(err)
	}
	c, d := frame(t, r), frame(t, r)
	if string(c) != string(d) {
		t.Error("paused, the frames still change")
	}
}

// Trail is how long a run each frame draws.
func TestTrailIsTheRunsLength(t *testing.T) {
	r := still(t, [2]string{"trail-slider", "5000"})
	frame(t, r)
	if got := len(r.scene.trail.pts); got != 5000 {
		t.Errorf("a Trail of 5000 drew %d points", got)
	}
	if err := r.Set("trail-slider", "500000"); err != nil {
		t.Fatal(err)
	}
	frame(t, r)
	if got := len(r.scene.trail.pts); got != trailBudget {
		t.Errorf("a Trail past the budget drew %d points, want the budget's %d", got, trailBudget)
	}
}

// View's X slides the model right, and Display's Line draws it thicker.
func TestPanAndLineMoveAndThickenTheModel(t *testing.T) {
	r := still(t, [2]string{"pause-sw", "1"})
	n0, x0 := lit(frame(t, r))
	if err := r.Set("pan-x", "8"); err != nil {
		t.Fatal(err)
	}
	_, x1 := lit(frame(t, r))
	if x1 <= x0+4 {
		t.Errorf("pan X 8 left the model at x %.1f, from %.1f", x1, x0)
	}
	if err := r.Set("line-width", "10"); err != nil {
		t.Fatal(err)
	}
	if n1, _ := lit(frame(t, r)); n1 <= n0 {
		t.Errorf("Line 10 lit %d pixels, no more than Line 1's %d", n1, n0)
	}
}

// Persist keeps the old trails: a rotating model leaves its earlier poses.
func TestPersistKeepsTheOldTrails(t *testing.T) {
	r := still(t, [2]string{"trail-slider", "2000"})
	n0, _ := lit(frame(t, r))
	if err := r.Set("persist-trail", "1"); err != nil {
		t.Fatal(err)
	}
	var n int
	for range 10 {
		n, _ = lit(frame(t, r))
	}
	if n <= n0 {
		t.Errorf("after ten persisted frames %d pixels are lit, no more than one frame's %d", n, n0)
	}
}

// Turning a flow's constant while the model draws is safe: the integrator
// reads the constant the setter writes.
func TestAConstantSetWhileDrawingDoesNotRace(t *testing.T) {
	r := still(t, [2]string{"trail-slider", "2000"})
	var wg sync.WaitGroup
	wg.Go(func() {
		for range 20 {
			frame(t, r)
		}
	})
	for i := range 20 {
		if err := r.Set("lorenz-r", []string{"28", "30"}[i%2]); err != nil {
			t.Error(err)
		}
	}
	wg.Wait()
}

// A frame of lorenz at a large terminal's size, at the page's Trail.
func BenchmarkScene(b *testing.B) {
	r, err := New()
	if err != nil {
		b.Fatal(err)
	}
	if err := r.Set(r.selector, "lorenz"); err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		if _, err := r.Scene(240, 120, 2); err != nil {
			b.Fatal(err)
		}
	}
}

// With Timing's TBC on, the pose turns by the time a frame took; off, by a
// sixtieth of a second a frame, however long it took.
func TestTBCTurnsByTimeOrByFrame(t *testing.T) {
	r := newRack(t)
	set(t, r, "auto-rotate", "1")
	turn := func(frames int, gap time.Duration) float64 {
		r.scene.mu.Lock()
		a := r.scene.angle[1]
		r.scene.mu.Unlock()
		for range frames {
			time.Sleep(gap)
			if _, err := r.Scene(40, 20, 2); err != nil {
				t.Fatal(err)
			}
		}
		r.scene.mu.Lock()
		defer r.scene.mu.Unlock()
		return r.scene.angle[1] - a
	}
	turn(1, 0)
	on := turn(5, 40*time.Millisecond) // about 0.2 s
	set(t, r, "tbc-sw", "0")
	turn(1, 0)
	off := turn(5, 40*time.Millisecond) // five frames: a twelfth of a second's turn
	if math.Abs(off-5*attractor.AutoRotY*attractor.SpinPerUnit/60) > 1e-9 {
		t.Errorf("TBC off: five frames turned %.4f, want %.4f", off, 5*attractor.AutoRotY*attractor.SpinPerUnit/60)
	}
	if on < 1.5*off {
		t.Errorf("TBC on: 0.2 s turned %.4f, no more than five bare frames' %.4f", on, off)
	}
}

// BEHIND puts a picture behind an ordinary model: the animation lights most
// of what Lorenz alone leaves dark. How much Lorenz lights alone depends on
// how far it turned in real time, so the test counts the dark it leaves, not
// a multiple of what it lights. A model that fills the scene itself has none.
func TestABackdropIsBehindTheModel(t *testing.T) {
	r, c := idleRack(t, "lorenz")
	watch(t, r, c, 0.2)
	alone, _ := lit(frame(t, r))
	set(t, r, "bg-visual", "termanim")
	deadline := time.Now().Add(5 * time.Second)
	for {
		watch(t, r, c, 0.05)
		time.Sleep(20 * time.Millisecond)
		if n, _ := lit(frame(t, r)); n-alone > (frameW*60-alone)/2 {
			break
		}
		if time.Now().After(deadline) {
			n, _ := lit(frame(t, r))
			t.Fatalf("with the animation behind, %d lit; alone, %d", n, alone)
		}
	}
	r.mu.Lock()
	bd := r.backdrop("spectrogram", 40, 20)
	r.mu.Unlock()
	if bd != nil {
		t.Error("the spectrogram, a picture of its own, has a backdrop")
	}
}

// The rate knobs turn the model at the page's speed, and Auto-rot adds its
// share to Y whatever they say: Y at 1 with Auto-rot on is 3.3 rad/s.
func TestTheModelSpinsAtThePagesRate(t *testing.T) {
	var s scene
	s.pose("lorenz", false, true, true, [3]float64{0.5, 1, 0}, 1)
	want := [3]float64{1.5, 3.3, 0}
	for i := range want {
		if math.Abs(s.angle[i]-want[i]) > 1e-9 {
			t.Errorf("axis %d turned %.4f in a second, want %.4f", i, s.angle[i], want[i])
		}
	}
}

// The flow runs along its figure at the same speed at any frame rate: after
// a second of frames at 30, 60 or 144 Hz the trail is the same Trail long
// stretch of the same run, its head at the same point of the flow.
func TestTheTrailRunsOnByTimeNotByFrame(t *testing.T) {
	const n = 3000
	second := func(hz float64) trail {
		var tr trail
		tr.advance("lorenz", n, 0, 1) // started, a whole Trail
		for range int(hz) {
			if !tr.advance("lorenz", n, 0, attractor.FramesElapsed(1000/hz)) {
				t.Fatal("lorenz did not run")
			}
		}
		return tr
	}
	at60 := second(60)
	for _, hz := range []float64{30, 144} {
		tr := second(hz)
		if len(tr.pts) != n {
			t.Errorf("at %v Hz the trail is %d points long, want %d", hz, len(tr.pts), n)
		}
		if tr.at != at60.at {
			t.Errorf("after a second at %v Hz the head is at %.4f, at 60 Hz %.4f",
				hz, tr.at, at60.at)
		}
		if tr.pts[0] != at60.pts[0] {
			t.Errorf("after a second at %v Hz the trail's tail is at %v, at 60 Hz %v", hz, tr.pts[0], at60.pts[0])
		}
	}
}

// A dropped frame catches up no further than the budget allows.
func TestADroppedFrameStaysInTheBudget(t *testing.T) {
	var a, b trail
	a.advanceIn("lorenz", 1000, 0, 1, 2000)
	b.advanceIn("lorenz", 1000, 0, 1, 2000)
	a.advanceIn("lorenz", 1000, 0, 6, 2000) // six frames' run, cut to the budget's two
	b.advanceIn("lorenz", 1000, 0, 2, 2000)
	if a.at != b.at {
		t.Errorf("a dropped frame ran past the budget: head %.4f, budget's %.4f", a.at, b.at)
	}
}

// A live frame slower than 30 Hz runs on one Trail past its window at most,
// where a render's runs on by every point the frame stands for.
func TestASlowLiveFrameRunsOnATrailPastItsWindow(t *testing.T) {
	const n = 1000
	var live, at30 trail
	exact, exactSteps := trail{exact: true}, trail{exact: true}
	for _, tr := range []*trail{&live, &at30, &exact, &exactSteps} {
		tr.advance("lorenz", n, 0, 1)
	}
	live.advance("lorenz", n, 0, 6)
	at30.advance("lorenz", n, 0, 2)
	if live.at != at30.at {
		t.Errorf("a live frame of six ran on to %.4f, one of two to %.4f", live.at, at30.at)
	}
	exact.advance("lorenz", n, 0, 6)
	for range 6 {
		exactSteps.advance("lorenz", n, 0, 1)
	}
	if exact.at != exactSteps.at {
		t.Errorf("a render's frame of six ran on to %.4f, six of one to %.4f", exact.at, exactSteps.at)
	}
}

// Turned to HOLD, a flow is seen to settle: the trail goes over to the loop
// in a second or more, at its own pace again afterwards, and the same letting
// go.
func TestHoldIsSeenToCatchTheTrail(t *testing.T) {
	p, _ := dynamics.ParamByID("lorenz" + dynamics.HoldSuffix)
	tr := trail{params: dynamics.NewParamSet()}
	const n = 10000
	moved := func() int { // points of the window that are new since the last frame
		last := tr.pts[n-1]
		tr.advance("lorenz", n, 0, 1)
		for i, at := range tr.pts {
			if at == last {
				return n - 1 - i
			}
		}
		return n
	}
	tr.advance("lorenz", n, 0, 1)
	if k := moved(); k != n {
		t.Fatalf("a free trail moves %d points a frame, want all %d", k, n)
	}
	for _, hold := range []float32{0.5, 0} {
		tr.params.ValuesSet(map[*float32]float32{p.Value: hold})
		frames := 0
		for ; frames < 1000; frames++ {
			if k := moved(); k > n/2 {
				break
			}
		}
		if frames < 60 || frames > 480 {
			t.Errorf("HOLD at %v shows over %d frames, want a second or more", hold, frames)
		}
		if held := tr.holdTexts[0] == "held"; held != (hold > 0) {
			t.Errorf("HOLD at %v reads %q", hold, tr.holdTexts[0])
		}
	}
}

// BEHIND's spectrogram is behind every model that does not fill the scene
// itself, those drawn from the sound too, as on the page.
func TestTheSpectrogramIsBehindTheModelsThatListen(t *testing.T) {
	r, c := idleRack(t, "takens")
	set(t, r, "bg-visual", "spectrogram")
	watch(t, r, c, 0.05)
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, key := range []string{
		"takens", "stereo", "polar", "quad", "harmony", "hilbert", "escape", "mandelbulb", "waterfall", "pitchspiral", "lorenz", "globe",
		"rta", "xfer", "recurrence", "terminal", "termanim", "hostterm", "desk",
	} {
		if r.backdrop(key, 40, 20) == nil {
			t.Errorf("nothing is behind %s", key)
		}
	}
	for _, key := range []string{"spectrogram", "xy", attractor.OscilloscopeModel} {
		if r.backdrop(key, 40, 20) != nil {
			t.Errorf("%s fills the scene and has a picture behind it", key)
		}
	}
}
