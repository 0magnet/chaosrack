//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"unsafe"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/keysynth"
)

// The capture, heard. It is drawn and never played, for what comes out of the
// speakers would be captured again, but in two cases where it cannot be.
//
// With ROUT on, everything the machine plays goes to a sink nobody hears, and
// this page's own sound to the speakers: the page plays what it captures, as
// nothing else would. With ?hear=mic in the address the microphone is played
// too, for headphones.
//
// Either goes in beside the speakers' sum (mixOut.replay), where SOURCE on
// "all" takes it and no tap reads it.

const (
	// replayBlock is the most samples queued at once.
	replayBlock = 4096
	// replaySpare is how much is kept queued, in seconds, as the page may be
	// busy that long, and replayMost what is too much.
	replaySpare = 0.15
	replayMost  = 0.35
	// replayTick is how often the feed is asked, in ms.
	replayTick = 20
	// replayFresh is the most samples of what came meanwhile it starts with.
	replayFresh = 512
	// replayAfter is how long after there is something to play it is heard: the
	// server looks for this page's sound once a second to move it off the sink.
	replayAfter = 1.5
)

// replayer is the capture on its way back out.
type replayer struct {
	feed       audiosrc.Replayer // played, or nil
	rate       int
	mic        js.Value // played, or undefined
	level      js.Value // left and right, as the SOUNDS pins are
	ctx        js.Value
	timer      js.Value
	tick       js.Func
	from       audiosrc.Source // what the two above are of
	cursor     int
	held       [2][]float32        // of the feed, not yet played
	at         float64             // how far into held
	next       int                 // the sample of ctx the queue ends at
	spare      float64             // how much is queued, of late
	up         keysynth.LevelGlide // from silence as it starts
	in, out    [2][]float32
	shut       js.Value // closed until replayAfter
	leftRight  [2]js.Value
	pinL, pinR float32
}

var replay = replayer{mic: js.Undefined()}

// on reports whether the capture is being played.
func (r *replayer) on() bool { return r.feed != nil || r.mic.Truthy() }

// update has the capture heard or not as things are now, once a frame.
func (r *replayer) update() {
	if fvf.routed && fvf.here && aud.tuned == "" {
		aud.ensureCapture()
	}
	feed, mic := audiosrc.Replayer(nil), js.Undefined()
	if f, ok := aud.source.(ownFeed); ok && fvf.routed && fvf.here && !aud.micOn {
		feed = f
	} else if replayMic() {
		mic = audiosrc.MicNode(aud.source)
	}
	if (feed != nil) != (r.feed != nil) || mic.Truthy() != r.mic.Truthy() || r.on() && r.from != aud.source {
		r.stop()
		if feed != nil || mic.Truthy() {
			r.start(feed, mic)
		}
	}
	if r.on() {
		r.pinsFollow()
	}
}

// replayMicAsked is whether ?hear=mic is in the address, read once.
var replayMicAsked = struct{ read, on bool }{}

func replayMic() bool {
	if q := &replayMicAsked; !q.read {
		q.read, q.on = true, queryParam("hear") == "mic"
	}
	return replayMicAsked.on
}

func (r *replayer) start(feed audiosrc.Replayer, mic js.Value) {
	ctx := acquireAudioCtx("replay")
	if !ctx.Truthy() {
		return
	}
	mixEnsure(ctx)
	r.feed, r.mic, r.from, r.ctx = feed, mic, aud.source, ctx
	r.shut = ctx.Call("createGain")
	r.shut.Set("channelCount", 2)
	r.shut.Set("channelCountMode", "explicit")
	open := r.shut.Get("gain")
	open.Set("value", 0)
	open.Call("setTargetAtTime", 1, ctx.Get("currentTime").Float()+replayAfter, 0.1)
	split, join := ctx.Call("createChannelSplitter", 2), ctx.Call("createChannelMerger", 2)
	r.shut.Call("connect", split)
	for c := range r.leftRight {
		g := ctx.Call("createGain")
		g.Get("gain").Set("value", 0)
		split.Call("connect", g, c)
		g.Call("connect", join, 0, c)
		r.leftRight[c] = g
	}
	r.level = join
	join.Call("connect", mixOut.replay)
	r.pinL, r.pinR = 0, 0
	if mic.Truthy() {
		mic.Call("connect", r.shut)
		return
	}
	r.rate = max(aud.source.SampleRate(), 1)
	r.cursor, r.at, r.next = -1, 0, 0
	for c := range r.held {
		r.held[c] = r.held[c][:0]
		r.in[c], r.out[c] = make([]float32, replayBlock), make([]float32, replayBlock)
	}
	r.tick = dom.FuncOf(func(js.Value, []js.Value) any { r.play(); return nil })
	r.timer = js.Global().Call("setInterval", r.tick, replayTick)
}

func (r *replayer) stop() {
	if !r.on() {
		return
	}
	if r.mic.Truthy() && r.from == aud.source { // one closed is disconnected whole
		r.mic.Call("disconnect", r.shut)
	}
	if r.timer.Truthy() {
		js.Global().Call("clearInterval", r.timer)
		r.tick.Release()
	}
	r.level.Call("disconnect")
	r.feed, r.mic, r.timer, r.from = nil, js.Undefined(), js.Undefined(), nil
	releaseAudioCtx("replay")
}

// pinsFollow has it as loud on each speaker as SOUNDS is pinned there.
func (r *replayer) pinsFollow() {
	s := mixSrcIndex("fx")
	if l, right := mixer.pin[mixSpkL][s], mixer.pin[mixSpkR][s]; l != r.pinL || right != r.pinR {
		r.pinL, r.pinR = l, right
		gainSet(r.leftRight[0], float64(l))
		gainSet(r.leftRight[1], float64(right))
	}
}

// play queues what the feed has brought since the last time. The feed and the
// speakers have clocks of their own, so it is played up to half a percent
// faster or slower than it came to keep replaySpare queued.
func (r *replayer) play() {
	ctx := r.ctx
	for {
		n := r.feed.Replay(&r.cursor, r.in[0], r.in[1])
		for c := range r.held {
			r.held[c] = append(r.held[c], r.in[c][:n]...)
		}
		if n < len(r.in[0]) {
			break
		}
	}
	if len(r.held[0]) < 2 {
		return
	}
	out, now := ctx.Get("sampleRate").Float(), ctx.Get("currentTime").Float()
	ahead := float64(r.next)/out - now
	switch {
	case ahead > replayMost || ctx.Get("state").String() != "running":
		for c := range r.held {
			r.held[c] = r.held[c][:0]
		}
		r.at = 0
		return
	case ahead < 0.005: // it ran out, or starts: from the newest
		for c := range r.held {
			r.held[c] = r.held[c][max(0, len(r.held[c])-replayFresh):]
		}
		r.at = 0
		r.next = int((now + replaySpare) * out)
		r.spare = replaySpare
		r.up.Rise()
	default: // what has come and is not queued yet counts, and it comes in lumps
		r.spare += 0.02 * (ahead + float64(len(r.held[0]))/float64(r.rate) - r.spare)
	}
	step := float64(r.rate) / out * (1 + min(max((r.spare-replaySpare)/10, -0.005), 0.005))
	share := keysynth.LevelGlideShare(out, keysynth.LevelGlideSeconds)
	for {
		n := 0
		for ; n < replayBlock; n++ {
			j := int(r.at)
			if j+1 >= len(r.held[0]) {
				break
			}
			f, up := float32(r.at-float64(j)), float32(r.up.Next(1, share))
			for c, x := range r.held {
				r.out[c][n] = up * (x[j] + f*(x[j+1]-x[j]))
			}
			r.at += step
		}
		if n == 0 {
			break
		}
		r.queue(ctx, n, out)
	}
	if j := min(int(r.at), len(r.held[0])); j > 0 {
		for c := range r.held {
			r.held[c] = r.held[c][:copy(r.held[c], r.held[c][j:])]
		}
		r.at -= float64(j)
	}
}

// queue has the n samples made played after those before them.
func (r *replayer) queue(ctx js.Value, n int, rate float64) {
	buf := ctx.Call("createBuffer", 2, n, rate)
	for c := range r.out {
		data := buf.Call("getChannelData", c)
		b := unsafe.Slice((*byte)(unsafe.Pointer(&r.out[c][0])), 4*n) //nolint:gosec // the samples' own bytes, as they cross to the page
		js.CopyBytesToJS(js.Global().Get("Uint8Array").New(data.Get("buffer"), data.Get("byteOffset"), 4*n), b)
	}
	src := ctx.Call("createBufferSource")
	src.Set("buffer", buf)
	src.Call("connect", r.shut)
	src.Call("start", float64(r.next)/rate)
	r.next += n
}
