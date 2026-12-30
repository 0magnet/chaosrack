//go:build js && wasm && !canvasonly

package attractor

import (
	"math"
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

// slowContextJS is an audio context of a busy browser, which stops 150 ms
// after it is asked to and does what it is asked in order.
const slowContextJS = `
return {
	state: "running", stops: 0, listeners: [], asked: Promise.resolve(),
	addEventListener(name, f) { this.listeners.push(f); },
	turn(state, ms) { this.asked = this.asked.then(() => new Promise(done => setTimeout(() => {
		if (this.state !== state) { this.state = state; this.listeners.forEach(f => f()); }
		done(); }, ms))); },
	suspend() { this.stops++; this.turn("suspended", 150); },
	resume() { if (this.state !== "running") this.turn("running", 1); },
};
`

// toldFeed is a server's feed that has said told, of a page quiet for quiet
// seconds.
type toldFeed struct {
	audiosrc.Silence
	told  audiosrc.OwnWord
	quiet float64
	said  []string
}

func (f *toldFeed) Say(w audiosrc.OwnWord)                { f.said = append(f.said, string(w)) }
func (f *toldFeed) Told() audiosrc.OwnWord                { return f.told }
func (f *toldFeed) Sessions() int                         { return 1 }
func (f *toldFeed) PageQuiet() float64                    { return f.quiet }
func (f *toldFeed) PageSounded(float64) bool              { return false }
func (f *toldFeed) HoldSet(float64)                       {}
func (f *toldFeed) Replay(*int, []float32, []float32) int { return 0 }
func (f *toldFeed) PagePrint() (p audiosrc.OwnPrint, ok bool) {
	x := make([]float32, 9000)
	for i := range x {
		x[i] = float32(math.Sin(float64(i) / 20))
	}
	return audiosrc.OwnPrintOf(x, x, 48000)
}

func (f *toldFeed) count(word string) int {
	n := 0
	for _, w := range f.said {
		if w == word || word == "print" && strings.HasPrefix(w, "print ") {
			n++
		}
	}
	return n
}

// ownSoundOf is an ownSound whose capture is f and whose audio is ctx.
func ownSoundOf(t *testing.T, f *toldFeed) (*ownSound, js.Value) {
	ctx := js.Global().Get("Function").New(slowContextJS).Invoke()
	oldCtx, oldSource, oldMic := sharedAudioCtx, aud.source, aud.micOn
	sharedAudioCtx, aud.source, aud.micOn = ctx, f, false
	audioCtxUsers["ownsound"] = true
	t.Cleanup(func() {
		sharedAudioCtx, aud.source, aud.micOn = oldCtx, oldSource, oldMic
		delete(audioCtxUsers, "ownsound")
	})
	o := &ownSound{}
	o.watch(ctx)
	return o, ctx
}

// A page that sounds is not stopped to find its stream. It sends prints until
// the server knows, fewer after a while.
func TestAPageThatSoundsSendsPrints(t *testing.T) {
	f := &toldFeed{told: audiosrc.OwnUnclear}
	o, ctx := ownSoundOf(t, f)
	for ms := 0.0; ms < 30000; ms += 16 {
		o.frame(ms)
	}
	if n := f.count("print"); n < 8 || n > 12 {
		t.Errorf("%d prints in 30 s, want 8 soon and then one in 10 s", n)
	}
	if n := f.count("playing"); n < 28 {
		t.Errorf("said %d times in 30 s that it plays, want once a second", n)
	}
	if n := ctx.Get("stops").Int(); n != 0 {
		t.Errorf("its sound was stopped %d times", n)
	}
	f.told, f.said = audiosrc.OwnOut, nil
	for ms := 30000.0; ms < 60000; ms += 16 {
		o.frame(ms)
	}
	if n := f.count("print"); n != 0 {
		t.Errorf("%d prints once the server knows", n)
	}
}

// A browser that is slow to stop the page's audio for a trial starts it again
// all the same.
func TestATrialNeverLeavesThePageStopped(t *testing.T) {
	f := &toldFeed{told: audiosrc.OwnUnclear, quiet: 5}
	o, ctx := ownSoundOf(t, f)
	o.frame(100)
	time.Sleep(600 * time.Millisecond)
	if n := ctx.Get("stops").Int(); n != 1 {
		t.Fatalf("%d trials, want 1", n)
	}
	if s := ctx.Get("state").String(); s != "running" || o.trying {
		t.Errorf("after a trial the audio is %s, trying %v", s, o.trying)
	}
	if got := strings.Join(f.said, " "); !strings.HasSuffix(got, "stopping stopped starting started") {
		t.Errorf("the server was told %q", got)
	}
}
