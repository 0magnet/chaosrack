//go:build js

// Package hostaudio plays a stereo source on the speakers. In a browser that
// is Web Audio: an AudioWorklet plays what fill makes, which is made here on
// a timer a little ahead of the audio clock and posted to it.
package hostaudio

import (
	"errors"
	"sync"
	"syscall/js"
	"time"
	"unsafe"

	"github.com/0magnet/chaosrack/pkg/eventloop"
)

// lead is how far ahead of the audio clock the samples are made: room for a
// frame the page draws slowly, which holds up the timer that makes them.
const lead = 0.4

// queueMost is the most the worklet holds, in seconds; past it the oldest go,
// so a stall is not heard late for ever after.
const queueMost = 0.8

// chunkFrames is how many frames each post carries.
const chunkFrames = 1024

// pumpEvery is how often the samples are made.
const pumpEvery = 20 * time.Millisecond

// workletName is the registered processor's name.
const workletName = "chaosrack-play"

// workletSource is the processor: a queue of posted chunks, played in order,
// silence when it runs dry. It reports what it played to the page's
// chaosrackSpeaker, for a look at whether sound is going out.
const workletSource = `
class ChaosrackPlay extends AudioWorkletProcessor {
  constructor(opts) {
    super();
    const o = (opts && opts.processorOptions) || {};
    this.most = o.most || 24000;
    this.q = []; this.off = 0; this.queued = 0;
    this.played = 0; this.peak = 0; this.since = 0; this.dry = 0;
    this.port.onmessage = (e) => {
      const d = e.data;
      if (d === 'clear') { this.q = []; this.off = 0; this.queued = 0; return; }
      this.q.push(d); this.queued += d.l.length;
      while (this.queued > this.most && this.q.length > 1) {
        this.queued -= this.q[0].l.length - this.off;
        this.q.shift(); this.off = 0;
      }
    };
  }
  process(inputs, outputs) {
    const out = outputs[0];
    const L = out[0], R = out.length > 1 ? out[1] : out[0];
    for (let k = 0; k < L.length; k++) {
      if (this.q.length === 0) { L[k] = 0; R[k] = 0; this.dry++; continue; }
      const f = this.q[0];
      L[k] = f.l[this.off]; R[k] = f.r[this.off];
      const a = Math.max(Math.abs(L[k]), Math.abs(R[k]));
      if (a > this.peak) this.peak = a;
      this.off++; this.queued--;
      if (this.off === f.l.length) { this.q.shift(); this.off = 0; }
    }
    this.played += L.length; this.since += L.length;
    if (this.since >= 12000) {
      this.port.postMessage({played: this.played, peak: this.peak, dry: this.dry, queued: this.queued});
      this.since = 0; this.peak = 0;
    }
    return true;
  }
}
registerProcessor('` + workletName + `', ChaosrackPlay);
`

// Player plays what fill makes, from the first Play to Close. The audio
// context is made on the first Play, and starts once the page has had a key
// or a click, as browsers ask.
type Player struct {
	fill func(l, r []float32)
	rate int

	mu      sync.Mutex
	ctx     js.Value // the AudioContext, or undefined
	node    js.Value // the worklet's node, once it is made
	err     error    // why the worklet could not be made
	stop    chan struct{}
	funcs   []js.Func
	stats   js.Value // the page's chaosrackSpeaker
	resume  js.Value // the gesture listener that starts the context
	closing bool
}

// gestureEvents are the events a browser lets an audio context start on.
var gestureEvents = []string{"keydown", "pointerdown"}

// New is a player of fill, which makes len(l) samples a side at rate.
func New(fill func(l, r []float32), rate int) *Player {
	return &Player{fill: fill, rate: rate, ctx: js.Undefined(), node: js.Undefined(), resume: js.Undefined()}
}

// Play starts the sound, or carries on with it.
func (p *Player) Play() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closing {
		return errors.New("the player is closed")
	}
	if p.err != nil {
		return p.err
	}
	if p.ctx.IsUndefined() {
		if err := p.contextOpen(); err != nil {
			p.err = err
			return err
		}
	}
	p.ctx.Call("resume") //nolint:errcheck // a promise; a page with no key or click yet resumes on its first
	if p.stop == nil {
		p.stop = make(chan struct{})
		go p.pump(p.stop)
	}
	return nil
}

// Pause silences the sound at once.
func (p *Player) Pause() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.pumpStop()
	if !p.ctx.IsUndefined() {
		p.ctx.Call("suspend") //nolint:errcheck // a promise; Play resumes it
	}
}

// Close stops the sound and lets go of the audio context.
func (p *Player) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.pumpStop()
	p.closing = true
	if p.resume.Truthy() {
		for _, ev := range gestureEvents {
			js.Global().Call("removeEventListener", ev, p.resume, map[string]any{"capture": true})
		}
	}
	if p.node.Truthy() {
		p.node.Get("port").Set("onmessage", js.Null())
		p.node.Call("disconnect")
		p.node = js.Undefined()
	}
	if !p.ctx.IsUndefined() {
		p.ctx.Call("close")
		p.ctx = js.Undefined()
	}
	if p.stats.Truthy() {
		p.stats.Set("state", "closed")
	}
	for _, f := range p.funcs {
		f.Release()
	}
	p.funcs = nil
}

// pumpStop stops making samples and drops those queued. Called with p.mu held.
func (p *Player) pumpStop() {
	if p.stop != nil {
		close(p.stop)
		p.stop = nil
	}
	if p.node.Truthy() {
		p.node.Get("port").Call("postMessage", "clear")
	}
}

// contextOpen makes the audio context and starts loading the worklet.
// Called with p.mu held.
func (p *Player) contextOpen() error {
	ctor := js.Global().Get("AudioContext")
	if !ctor.Truthy() {
		return errors.New("no Web Audio in this browser")
	}
	p.ctx = ctor.New(map[string]any{"sampleRate": p.rate, "latencyHint": "interactive"})
	p.stats = js.Global().Get("Object").New()
	p.stats.Set("context", p.ctx)
	p.stats.Set("framesSent", 0)
	js.Global().Set("chaosrackSpeaker", p.stats)

	// Browsers start a context suspended until the page has had a gesture; a
	// playing one resumes on the first.
	p.resume = p.funcAdd(func(js.Value, []js.Value) any {
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.stop != nil && !p.ctx.IsUndefined() && p.ctx.Get("state").String() == "suspended" {
			p.ctx.Call("resume")
		}
		return nil
	}).Value
	for _, ev := range gestureEvents {
		js.Global().Call("addEventListener", ev, p.resume, map[string]any{"capture": true})
	}

	aw := p.ctx.Get("audioWorklet")
	if !aw.Truthy() {
		return errors.New("no AudioWorklet here (the page needs a secure context: https or localhost)")
	}
	blob := js.Global().Get("Blob").New([]any{workletSource}, map[string]any{"type": "application/javascript"})
	url := js.Global().Get("URL").Call("createObjectURL", blob)
	var ok, fail js.Func
	settled := func() {
		js.Global().Get("URL").Call("revokeObjectURL", url)
		ok.Release()
		fail.Release()
	}
	ok = js.FuncOf(func(js.Value, []js.Value) any {
		settled()
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.closing {
			return nil
		}
		p.node = js.Global().Get("AudioWorkletNode").New(p.ctx, workletName, map[string]any{
			"numberOfInputs":     0,
			"numberOfOutputs":    1,
			"outputChannelCount": []any{2},
			"processorOptions":   map[string]any{"most": int(queueMost * float64(p.rate))},
		})
		p.node.Get("port").Set("onmessage", p.funcAdd(func(_ js.Value, args []js.Value) any {
			d := args[0].Get("data")
			for _, k := range []string{"played", "peak", "dry", "queued"} {
				p.stats.Set(k, d.Get(k))
			}
			return nil
		}))
		p.node.Call("connect", p.ctx.Get("destination"))
		return nil
	})
	fail = js.FuncOf(func(_ js.Value, args []js.Value) any {
		settled()
		p.mu.Lock()
		defer p.mu.Unlock()
		p.err = errors.New("the audio worklet did not load: " + args[0].Call("toString").String())
		p.stats.Set("error", p.err.Error())
		return nil
	})
	aw.Call("addModule", url).Call("then", ok).Call("catch", fail)
	return nil
}

// funcAdd is f as a JS function, released on Close. Called with p.mu held.
func (p *Player) funcAdd(f func(js.Value, []js.Value) any) js.Func {
	fn := js.FuncOf(f)
	p.funcs = append(p.funcs, fn)
	return fn
}

// pump makes the samples, lead seconds ahead of the audio clock, until stop.
func (p *Player) pump(stop <-chan struct{}) {
	t := time.NewTicker(pumpEvery)
	defer t.Stop()
	l, r := make([]float32, chunkFrames), make([]float32, chunkFrames)
	b := make([]byte, 4*chunkFrames)
	sent := -1.0 // frames made, on the audio clock; below zero until the first
	for {
		eventloop.Yield()
		select {
		case <-stop:
			return
		case <-t.C:
		}
		p.mu.Lock()
		ctx, node, stats := p.ctx, p.node, p.stats
		p.mu.Unlock()
		if !node.Truthy() || ctx.IsUndefined() || ctx.Get("state").String() != "running" {
			sent = -1
			continue
		}
		now := ctx.Get("currentTime").Float() * float64(p.rate)
		sent = max(sent, now) // behind the clock: what was missed is gone
		port := node.Get("port")
		for sent < now+lead*float64(p.rate) {
			p.fill(l, r)
			for i := range l {
				l[i], r[i] = clip(l[i]), clip(r[i])
			}
			msg := js.Global().Get("Object").New()
			msg.Set("l", float32Array(l, b))
			msg.Set("r", float32Array(r, b))
			port.Call("postMessage", msg, []any{msg.Get("l").Get("buffer"), msg.Get("r").Get("buffer")})
			sent += chunkFrames
			stats.Set("framesSent", stats.Get("framesSent").Float()+chunkFrames)
		}
	}
}

// float32Array is s as a new Float32Array, through b, a byte buffer as long.
func float32Array(s []float32, b []byte) js.Value {
	copy(b, unsafe.Slice((*byte)(unsafe.Pointer(&s[0])), 4*len(s))) //nolint:gosec // float32s as their bytes, for the copy to JS
	a := js.Global().Get("Float32Array").New(len(s))
	js.CopyBytesToJS(js.Global().Get("Uint8Array").New(a.Get("buffer")), b)
	return a
}

// clip holds a sample to the speakers' range: four generators at full level
// on one side sum to four.
func clip(v float32) float32 {
	return max(-1, min(1, v))
}

// Latency is how far ahead of the audio clock the samples are made, which
// is how much newer the rack's newest sample is than the one heard.
func (p *Player) Latency() time.Duration { return time.Duration(lead * float64(time.Second)) }
