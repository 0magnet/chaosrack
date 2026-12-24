package rackhost

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"
)

// fakeCapture stands in for the machine's audio: it records what it was asked
// for, and each feed hands the rack n samples of a tone on the left and its
// inverse on the right.
type fakeCapture struct {
	source  string
	write   func([]float32) error
	stopped bool
	ph      float64
}

func (f *fakeCapture) start(source string, write func([]float32) error) (func(), error) {
	f.source, f.write, f.stopped = source, write, false
	return func() { f.stopped = true }, nil
}

func (f *fakeCapture) feed(n int, hz float64) {
	p := make([]float32, 2*n)
	for i := range n {
		v := float32(0.5 * math.Sin(2*math.Pi*f.ph))
		p[2*i], p[2*i+1] = v, -v
		f.ph += hz / sampleRate
	}
	_ = f.write(p) //nolint:errcheck // the fake capture's writer never fails
}

// The tests never listen to the machine: a capture opened by a test with no
// fakeCapture of its own is silent.
func init() {
	startCaptureApart = nil
	startCapture = func(string, func([]float32) error) (func(), error) { return func() {}, nil }
	// One pose, so a frame is the same each run.
	openPose = func() [3]float64 { return [3]float64{0.35, 0, 0} }
}

// withCapture puts f in place of the machine's capture for one test.
func withCapture(t *testing.T, f *fakeCapture) {
	t.Helper()
	old := startCapture
	startCapture = f.start
	t.Cleanup(func() { startCapture = old })
}

// idleRack is a rack on a hand-moved clock whose speakers are never asked
// for samples, choosing model.
func idleRack(t *testing.T, model string) (*Rack, *clock) {
	t.Helper()
	r := newRack(t)
	c := &clock{t: time.Unix(1000, 0)}
	r.sound.now = c.now
	r.sound.games.now = c.now
	set(t, r, r.selector, model)
	return r, c
}

// looks moves the clock on secs, the panel looking every 50 ms.
func looks(t *testing.T, r *Rack, c *clock, secs float64) {
	t.Helper()
	for range int(secs / 0.05) {
		c.t = c.t.Add(50 * time.Millisecond)
		look(t, r)
	}
}

// By default the rack's signal is the capture, and an audio model listens to
// it only while it is chosen: chosen, the capture opens on what is playing;
// another model, and it closes.
func TestAnAudioModelListensOnlyWhileChosen(t *testing.T) {
	f := &fakeCapture{}
	withCapture(t, f)
	r, c := idleRack(t, "globe")
	look(t, r)
	if f.write != nil {
		t.Fatal("the capture opened with no audio model chosen")
	}
	set(t, r, r.selector, "xy")
	look(t, r)
	if f.write == nil || f.source != "monitor" {
		t.Fatalf("choosing XY opened the capture on %q, want monitor", f.source)
	}
	f.feed(sampleRate/2, 300)
	looks(t, r, c, 0.5)
	l, rt := r.sound.rack.window(sampleRate / 10)
	if _, p := pitch(l); math.Abs(p-0.5) > 0.01 {
		t.Errorf("RACK L peaks at %.3f; CAP L is on it at 0.5", p)
	}
	for i := range l {
		if l[i] != -rt[i] {
			t.Fatalf("RACK R is not CAP R at sample %d: %v against %v", i, rt[i], l[i])
		}
	}
	set(t, r, r.selector, "globe")
	look(t, r)
	if !f.stopped {
		t.Error("the capture stayed open after leaving XY")
	}
}

// The XY draws the rack's signal: two generators on RACK L and R a fifth
// apart make a Lissajous figure inside the scope's screen.
func TestTheXYDrawsTheRacksSignal(t *testing.T) {
	r, c := idleRack(t, "xy")
	r.opening.off = true // full scale
	set(t, r, "gen-x-wave", "0", "gen-y-wave", "0", "mix-rl-cl", "0", "mix-rr-cr", "0", "mix-rl-g1", "1", "mix-rr-g2", "1",
		"gen-x-lvl", "60", "gen-y-lvl", "60")
	looks(t, r, c, 0.3)
	fig, _, fit := r.audioFigure("xy")
	if len(fig.Points) < 100 {
		t.Fatalf("the XY drew %d points", len(fig.Points))
	}
	var lo, hi [2]float64
	for _, p := range fig.Points {
		for a := range 2 {
			lo[a], hi[a] = math.Min(lo[a], p[a]), math.Max(hi[a], p[a])
		}
	}
	full := reachOf(fit)
	for a := range 2 {
		if hi[a]-lo[a] < 0.8 || hi[a] > full || lo[a] < -full {
			t.Errorf("axis %d spans %.2f..%.2f; two generators at 0.6 should fill most of ±%.1f", a, lo[a], hi[a], full)
		}
	}
	img, err := r.Scene(120, 80, 1)
	if err != nil {
		t.Fatalf("the XY scene: %v", err)
	}
	lit := 0
	for i := 0; i+2 < len(img.Px); i += 3 {
		if int(img.Px[i])+int(img.Px[i+1])+int(img.Px[i+2]) > 120 {
			lit++
		}
	}
	if lit < 40 {
		t.Errorf("the XY scene has %d lit pixels", lit)
	}
}

// While the speakers play, they make the rack's signal, and a look makes
// none of it again.
func TestTheSpeakersMakeTheSignalWhileTheyPlay(t *testing.T) {
	r, c := idleRack(t, "takens")
	set(t, r, "gen-x-wave", "0", "mix-rl-g1", "1")
	l, rt := make([]float32, 4800), make([]float32, 4800)
	r.Fill(l, rt)
	n := r.sound.rack.n
	c.t = c.t.Add(50 * time.Millisecond)
	look(t, r)
	if r.sound.rack.n != n {
		t.Errorf("a look made %d more samples while the speakers were playing", r.sound.rack.n-n)
	}
	c.t = c.t.Add(time.Second)
	look(t, r)
	if got := r.sound.rack.n - n; got != maxIdleMake {
		t.Errorf("a second after the speakers stopped, a look made %d samples, want at most %d", got, maxIdleMake)
	}
}

// The machine's audio comes in chunks on its own clock, and the panel looks
// on another: the rack's signal still carries the capture unbroken, with no
// silence spliced in where a chunk had not arrived yet.
func TestTheCaptureReachesTheBusUnbroken(t *testing.T) {
	f := &fakeCapture{}
	withCapture(t, f)
	r, c := idleRack(t, "xy")
	look(t, r)
	start := c.t
	for ms := 1; ms <= 3000; ms++ {
		c.t = start.Add(time.Duration(ms) * time.Millisecond)
		if ms%20 == 0 {
			f.feed(sampleRate/50, 300)
		}
		if ms%33 == 0 {
			look(t, r)
		}
	}
	l, _ := r.sound.window(sampleRate / 2)
	// A 300 Hz sine at 0.5 moves at most 0.02 a sample.
	for i := 1; i < len(l); i++ {
		if d := math.Abs(float64(l[i] - l[i-1])); d > 0.025 {
			t.Fatalf("the signal jumps by %.3f at sample %d of the last half second", d, i)
		}
	}
	if _, p := pitch(l); p < 0.45 {
		t.Errorf("the capture reaches the bus at %.3f, want 0.5", p)
	}
}

// Where the machine's audio cannot be had, as on a phone, the capture is the
// rack's own speakers: a generator only heard still reaches the audio models
// through CAP.
func TestTheCaptureIsTheRacksOwnSpeakersWithNoMonitor(t *testing.T) {
	old := startCapture
	startCapture = func(string, func([]float32) error) (func(), error) {
		return nil, errors.New("no monitor here")
	}
	t.Cleanup(func() { startCapture = old })
	r, c := idleRack(t, "xy")
	set(t, r, "gen-x-wave", "0", "gen-x-lvl", "60", "mix-sl-g1", "1", "mix-sr-g1", "1")
	looks(t, r, c, 0.5)
	if err := r.SoundErr(); err == nil || !strings.Contains(err.Error(), "no monitor here") {
		t.Errorf("the rack says %v, not that it cannot hear the machine", err)
	}
	l, rt := r.sound.rack.window(sampleRate / 10)
	if _, p := pitch(l); p < 0.3 {
		t.Errorf("RACK L peaks at %.3f; GEN 1 on the speakers should reach it through CAP L", p)
	}
	if _, p := pitch(rt); p < 0.3 {
		t.Errorf("RACK R peaks at %.3f; GEN 1 on the speakers should reach it through CAP R", p)
	}
	set(t, r, r.selector, "globe")
	look(t, r)
	if err := r.SoundErr(); err != nil {
		t.Errorf("with nothing listening the rack still says %v", err)
	}

	// A platform with nothing to capture has nothing wrong with it.
	startCapture = func(string, func([]float32) error) (func(), error) { return nil, errCaptureNone }
	set(t, r, r.selector, "xy")
	looks(t, r, c, 0.5)
	if err := r.SoundErr(); err != nil || !r.sound.capt.loopback {
		t.Errorf("where there is no capture the rack says %v, its own speakers heard: %v", err, r.sound.capt.loopback)
	}
}

// micAsked sets MIC's asking for one test, answering granted.
func micAsked(t *testing.T, granted bool) {
	t.Helper()
	MicPermissionAskSet(func(done func(bool)) { done(granted) })
	t.Cleanup(func() { MicPermissionAskSet(nil) })
}

// micValue is MIC's switch as the panel shows it.
func micValue(r *Rack) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.ctls[r.byID[micSwitch]].Value
}

// A refused microphone turns MIC back off and says why.
func TestMicRefusedGoesBackOff(t *testing.T) {
	micAsked(t, false)
	r, c := idleRack(t, "xy")
	set(t, r, micSwitch, "1")
	for end := time.Now().Add(5 * time.Second); micValue(r) != "0" && time.Now().Before(end); {
		looks(t, r, c, 0.05)
		time.Sleep(time.Millisecond) // js/wasm runs the asking goroutine only while this one waits
	}
	if v := micValue(r); v != "0" {
		t.Fatalf("MIC reads %q after a refusal, want 0", v)
	}
	if err := r.SoundErr(); !errors.Is(err, errMicRefused) {
		t.Errorf("the rack says %v, want %v", err, errMicRefused)
	}
}

// A granted microphone is what the capture records.
func TestMicGrantedRecordsTheMicrophone(t *testing.T) {
	micAsked(t, true)
	opened := make(chan string, 4)
	old := startCapture
	startCapture = func(source string, _ func([]float32) error) (func(), error) {
		opened <- source
		return func() {}, nil
	}
	t.Cleanup(func() { startCapture = old })
	r, c := idleRack(t, "xy")
	set(t, r, micSwitch, "1")
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		looks(t, r, c, 0.05)
		time.Sleep(time.Millisecond) // js/wasm runs the asking goroutine only while this one waits
		select {
		case src := <-opened:
			if src == captureMic {
				return
			}
		default:
		}
	}
	t.Fatal("MIC on and granted, but the capture never opened the microphone")
}

// While the speakers play and just after they stop, the capture goes on
// coming in: what no one took is not left as a delay on all that follows.
func TestTheCaptureStaysInTimeAsTheSpeakersStop(t *testing.T) {
	f := &fakeCapture{}
	withCapture(t, f)
	r, c := idleRack(t, "xy")
	const frame = sampleRate / 50
	step := func(use func()) {
		c.t = c.t.Add(20 * time.Millisecond)
		if f.write != nil {
			f.feed(frame, 440)
		}
		use()
	}
	look := func() { look(t, r) }
	l, rt := make([]float32, frame), make([]float32, frame)
	for range 3 {
		for range 25 {
			step(look)
		}
		for range 25 {
			step(func() { r.Fill(l, rt) })
		}
		for range 100 {
			step(look)
		}
		if late := len(r.sound.capt.fifo[0]); late > sampleRate/10 {
			t.Errorf("2 s after the speakers stop, the capture is %d ms late", late*1000/sampleRate)
		}
	}
}
