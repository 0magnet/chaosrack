//go:build js && wasm && !canvasonly

package attractor

import (
	"errors"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/racklink"
)

// What the page offers the latency probe (racklink.PageLatencyProber,
// pkg/rackmcp's latency_probe): for some seconds of frames, each display that
// draws the rack's audio says where the newest pulse of Gen 1 is in what it
// drew (ClickNewest), and the frame says which instant of the audio clock it
// shows (frameAudioAt).
var _ racklink.PageLatencyProber = inPageRack{}

// latencyProbe is a probe running, or the record of the last one.
type latencyProbe struct {
	on      bool
	untilMs float64 // the rAF time the probe ends at
	prevMs  float64 // the rAF time of its last frame
	rec     racklink.LatencyFrames
	cur     *racklink.LatencyFrame
	scratch []float32
}

var latProbe latencyProbe

// latencyProbeSecondsMax bounds a probe: its record is a frame's few
// numbers, sent in one answer.
const latencyProbeSecondsMax = 10

// LatencyStart starts a probe of seconds. Gen 1 must be playing the pulse,
// heard, so its peaks are on the audio clock where its node started.
func (inPageRack) LatencyStart(seconds float64) error {
	if !sharedAudioCtx.Truthy() || !gen.running {
		return errors.New("the generators are not playing: Gen 1 must play the pulse, heard")
	}
	if aud.fg().Wave(0) != audiosrc.WavePulse || gen.kind[0] != audiosrc.WavePulse {
		return errors.New("Gen 1 is not on the pulse")
	}
	seconds = min(max(seconds, 0.5), latencyProbeSecondsMax)
	ctx := sharedAudioCtx
	rate := int(ctx.Get("sampleRate").Float())
	loop := audiosrc.StimLoop(audiosrc.WavePulse, rate)
	peak := 0
	for i, v := range loop {
		if v > loop[peak] {
			peak = i
		}
	}
	out, base := audioLatencies(ctx)
	latProbe = latencyProbe{
		on:      true,
		untilMs: frameNowMs + seconds*1000,
		rec: racklink.LatencyFrames{
			ClickStart:    gen.startedAt[0] + float64(peak)/float64(rate),
			ClickPeriod:   float64(len(loop)) / float64(rate),
			OutputLatency: out, BaseLatency: base,
		},
	}
	return nil
}

// LatencyRead is the probe's record so far, Done once it is over.
func (inPageRack) LatencyRead() (racklink.LatencyFrames, error) {
	r := latProbe.rec
	r.Done = !latProbe.on && len(r.Frames) > 0
	if !latProbe.on && len(r.Frames) == 0 {
		return r, errors.New("no probe has run")
	}
	return r, nil
}

// frameBegin starts a frame of the probe, at rAF time ms.
func (p *latencyProbe) frameBegin(ms float64) {
	if !p.on {
		return
	}
	if ms >= p.untilMs {
		p.on, p.cur = false, nil
		return
	}
	at, now, ok := frameAudioAt(ms)
	if !ok {
		p.cur = nil
		return
	}
	interval := 0.0
	if len(p.rec.Frames) > 0 {
		interval = ms - p.prevMs
	}
	p.prevMs = ms
	p.rec.Frames = append(p.rec.Frames, racklink.LatencyFrame{At: at, Now: now, MS: interval})
	p.cur = &p.rec.Frames[len(p.rec.Frames)-1]
	p.cur.Seen = map[string]racklink.LatencySeen{}
}

// saw notes what a display drew this frame: x, newest last, at rate.
func (p *latencyProbe) saw(name string, x []float32, rate int) {
	if p.cur == nil || rate <= 0 {
		return
	}
	if back := ClickNewest(x); back >= 0 {
		p.cur.Seen[name] = racklink.LatencySeen{Back: back, Rate: rate}
	}
}

// sawRing is saw on the newest n samples of ring, whose newest is at w-1.
func (p *latencyProbe) sawRing(name string, ring []float32, w, n, rate int) {
	if p.cur == nil || len(ring) == 0 {
		return
	}
	n = min(n, len(ring), w)
	if cap(p.scratch) < n {
		p.scratch = make([]float32, n)
	}
	x := p.scratch[:n]
	for i := range n {
		x[i] = ring[(w-n+i)%len(ring)]
	}
	p.saw(name, x, rate)
}

// audioLatencies is ctx's output and base latency in seconds, 0 where the
// browser does not say.
func audioLatencies(ctx js.Value) (out, base float64) {
	if v := ctx.Get("outputLatency"); v.Type() == js.TypeNumber {
		out = v.Float()
	}
	if v := ctx.Get("baseLatency"); v.Type() == js.TypeNumber {
		base = v.Float()
	}
	return out, base
}

// frameAudioAt is the audio clock time of the sound heard as a frame begun
// at rAF time ms shows, a vsync later, and the audio clock now. The
// context's output timestamp says which of its samples the speakers play at
// which performance time; without one, its latencies are taken off the
// clock (Web Audio, AudioContext.getOutputTimestamp and outputLatency).
func frameAudioAt(ms float64) (at, now float64, ok bool) {
	ctx := sharedAudioCtx
	if !ctx.Truthy() || ctx.Get("state").String() != "running" {
		return 0, 0, false
	}
	now = ctx.Get("currentTime").Float()
	shown := ms + tpanel.recent.Vsync()
	if f := ctx.Get("getOutputTimestamp"); f.Type() == js.TypeFunction {
		ts := ctx.Call("getOutputTimestamp")
		ct, pt := ts.Get("contextTime"), ts.Get("performanceTime")
		if ct.Type() == js.TypeNumber && pt.Type() == js.TypeNumber && pt.Float() > 0 {
			return ct.Float() + (shown-pt.Float())/1000, now, true
		}
	}
	out, base := audioLatencies(ctx)
	perfNow := js.Global().Get("performance").Call("now").Float()
	return now - out - base + (shown-perfNow)/1000, now, true
}
