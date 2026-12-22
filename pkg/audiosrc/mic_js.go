//go:build js && wasm && !canvasonly

package audiosrc

import (
	"errors"
	"syscall/js"
	"unsafe"
)

// MicOptions configures a microphone Source.
type MicOptions struct {
	// Stereo requests a two-channel capture. Falls back to mono if the
	// device or browser only exposes one channel; check Channels() after
	// Ready to know what you actually got.
	Stereo bool

	// BufferSize is the ScriptProcessorNode buffer size in sample frames
	// (a power of two, 256..16384). Default DefaultMicBufferSize.
	BufferSize int

	// RingSize is the number of samples retained per channel. Must exceed
	// the largest snapshot window and per-frame drain backlog. Default
	// DefaultRingSize.
	RingSize int

	// Context is an existing AudioContext to build the capture graph on.
	// When set, the mic shares it (and Close leaves it open — the caller
	// owns it); when undefined, the mic creates and owns a private one.
	Context js.Value

	// Also is a node of Context that NewStream captures with the stream.
	Also js.Value
}

// DefaultMicBufferSize is the ScriptProcessorNode buffer, in sample frames.
//
// It is THE display latency of every live-audio mode ON THE FALLBACK PATH
// ONLY. The capture now prefers an AudioWorklet (worklet_js.go), which runs
// on the audio thread at 5.3 ms and cannot be starved by rendering; this is
// what a browser that refuses one gets. The node cannot call
// back until it has collected a whole buffer, so the rings it feeds are
// refreshed once per buffer and hold still in between.
//
// It was 4096, which is 85 ms at 48 kHz, and measured against a real page: new
// audio arrived at 12.3 Hz while the renderer ran at 60, so 70% of rendered
// frames drew exactly what the frame before them drew. That is what "the scope
// lags the sound" is — not a delay line somewhere, a display refreshed twelve
// times a second. The samples are current when they arrive; the wait is for
// them to arrive at all, which makes the visible lag anything from nothing to
// a full buffer, averaging half of it.
//
// 1024 is 21 ms, measured at 41.7 Hz with NO stale frames at all against the
// same page. Below that the numbers stop improving in the way they should: at
// 512 the callbacks arrive in bursts a tenth of a millisecond apart, which is
// the node dumping a queue because the main thread — where onaudioprocess runs,
// alongside the WebGL render loop — did not get back in time. Buffers dropped
// that way are gaps in the ring, and a gap is worse than a frame of staleness.
// So this is the smallest size that still keeps ahead of the renderer, not the
// smallest size the node will take.
//
// The real fix is an AudioWorklet, which runs on the audio thread and cannot
// be starved by rendering at all. That is now the default path — the module
// is a dozen lines built as a Blob so nothing has to be deployed beside the
// wasm — and this size is what remains for browsers that will not take it.
const DefaultMicBufferSize = 1024

// NewMic requests microphone access via getUserMedia and captures the
// continuous sample stream with a ScriptProcessorNode whose onaudioprocess
// callback runs in Go (no separate JS worklet module — keeps everything in
// wasm). Samples flow into per-channel ring buffers that serve TimeDomain
// (latest window, e.g. xy scope), Drain (the continuous mono stream the
// overlapping STFT needs) and DrainStereo (the same, both channels).
//
// getUserMedia requires a secure context (https or localhost). On file://
// or plain http:// LAN pages, Err() is set once the browser refuses;
// callers should render a fallback.
func NewMic(opts MicOptions) Source {
	if opts.BufferSize == 0 {
		opts.BufferSize = DefaultMicBufferSize
	}
	if opts.RingSize == 0 {
		opts.RingSize = DefaultRingSize
	}
	m := &micSource{opts: opts, ringL: newRing(opts.RingSize)}
	nav := js.Global().Get("navigator")
	if nav.IsUndefined() || nav.Get("mediaDevices").IsUndefined() {
		m.err = errors.New("navigator.mediaDevices unavailable (need https or localhost)")
		return m
	}
	constraints := map[string]any{
		"audio": map[string]any{
			"channelCount":     boolTernary(opts.Stereo, 2, 1),
			"echoCancellation": false,
			"noiseSuppression": false,
			"autoGainControl":  false,
		},
		"video": false,
	}
	// These two are NOT released, and that is the careful choice rather than an
	// oversight. Exactly one of them ever fires, so neither can free itself the
	// way a one-shot normally does; and freeing them in Close would be worse,
	// because the permission prompt can sit open for as long as the person
	// takes to answer it. A callback released while its promise is still
	// pending is called after release when the answer arrives, and calling a
	// released js.Func panics — which in wasm is a blank page rather than a
	// missing microphone.
	//
	// The cost is two callbacks per mic activation, which is bounded by how
	// many times somebody toggles the switch. onStream already refuses to do
	// anything if the source was closed while the prompt was up, and stops the
	// tracks it was handed, so a late grant leaves nothing running.
	promise := nav.Get("mediaDevices").Call("getUserMedia", constraints)
	promise.Call("then", js.FuncOf(m.onStream)).Call("catch", js.FuncOf(m.onError))
	return m
}

func boolTernary(b bool, t, f int) int {
	if b {
		return t
	}
	return f
}

type micSource struct {
	opts MicOptions
	err  error

	stream    js.Value
	audioCtx  js.Value
	ownsCtx   bool     // false when opts.Context supplied it — never close then
	src       js.Value // MediaStreamAudioSourceNode
	unpatch   func()   // lets go of the nodes feeding src, nil when none do
	processor js.Value // ScriptProcessorNode
	onProcess js.Func
	worklet   js.Value // AudioWorkletNode, when the browser took one
	batches   *jsQueue // its port's batches, until a reader takes them (jsqueue_js.go)

	// media is the <audio> element NewStream plays, and its callbacks, kept
	// for the life of the page as the mic's promise callbacks are.
	media                         js.Value
	onMedia, onGesture, onRefused js.Func

	ringL *ring
	ringR *ring // nil when mono

	// Scratch reused every callback to move a channel's Float32Array into
	// Go without per-sample JS round-trips.
	byteScratch []byte

	sampleRate int
	channels   int
	ready      bool
	closed     bool
}

func (m *micSource) onStream(_ js.Value, args []js.Value) any {
	if m.closed {
		if len(args) > 0 {
			stopTracks(args[0])
		}
		return nil
	}
	m.stream = args[0]

	if m.opts.Context.Truthy() {
		m.audioCtx = m.opts.Context
		m.ownsCtx = false
	} else {
		ac := js.Global().Get("AudioContext")
		if ac.IsUndefined() {
			ac = js.Global().Get("webkitAudioContext")
		}
		if ac.IsUndefined() {
			m.err = errors.New("AudioContext unavailable")
			stopTracks(m.stream)
			return nil
		}
		m.audioCtx = ac.New()
		m.ownsCtx = true
	}
	m.sampleRate = m.audioCtx.Get("sampleRate").Int()
	m.src = m.audioCtx.Call("createMediaStreamSource", m.stream)

	// Detect the real channel count from the track.
	tracks := m.stream.Call("getAudioTracks")
	if tracks.Length() > 0 {
		if v := tracks.Index(0).Call("getSettings").Get("channelCount"); !v.IsUndefined() {
			m.channels = v.Int()
		}
	}
	m.capture()
	return nil
}

// capture reads m.src into the rings, through a worklet if the browser takes
// one. m.src, m.audioCtx and m.channels are set.
func (m *micSource) capture() {
	if m.channels == 0 {
		m.channels = 1
	}
	if m.channels >= 2 {
		m.ringR = newRing(m.opts.RingSize)
	}

	m.byteScratch = make([]byte, m.opts.BufferSize*4)

	// An AudioWorklet first: it runs on the audio thread, so its latency is
	// a batching choice rather than a floor, and a late render frame cannot
	// make it drop audio. It is asynchronous — the module has to compile
	// before the node exists — so the ScriptProcessor goes up only if it
	// fails. See worklet_js.go.
	m.startWorklet(func(ok bool) {
		if m.closed {
			return
		}
		if !ok {
			m.startScriptProcessor()
		}
		m.ready = true
	})
}

// handleProcess pulls one buffer of input samples per channel into the
// rings. Runs on the JS main thread, serialized with the render loop.
func (m *micSource) handleProcess(_ js.Value, args []js.Value) any {
	if m.closed || len(args) == 0 {
		return nil
	}
	inBuf := args[0].Get("inputBuffer")
	m.pullChannel(inBuf, 0, m.ringL)
	if m.ringR != nil {
		m.pullChannel(inBuf, 1, m.ringR)
	}
	return nil
}

func (m *micSource) pullChannel(inBuf js.Value, ch int, r *ring) {
	data := inBuf.Call("getChannelData", ch) // Float32Array
	n := data.Get("length").Int()
	byteLen := n * 4
	if byteLen > len(m.byteScratch) {
		byteLen = len(m.byteScratch)
		n = byteLen / 4
	}
	u8 := js.Global().Get("Uint8Array").New(data.Get("buffer"))
	js.CopyBytesToGo(m.byteScratch[:byteLen], u8)
	// Reinterpret the little-endian bytes as float32 (host-native order on
	// wasm is little-endian, matching Float32Array's layout).
	samples := unsafe.Slice((*float32)(unsafe.Pointer(&m.byteScratch[0])), n) //nolint:gosec // reinterpreting a typed slice as its backing bytes to cross into JS without a second copy
	r.write(samples)
}

func (m *micSource) onError(_ js.Value, args []js.Value) any {
	msg := "mic permission denied"
	if len(args) > 0 {
		if name := args[0].Get("name"); !name.IsUndefined() {
			msg = name.String() + ": " + args[0].Get("message").String()
		}
	}
	m.err = errors.New(msg)
	return nil
}

func (m *micSource) TimeDomain(dst []float32) []float32 {
	m.pump()
	if !m.ready || len(dst) == 0 {
		for i := range dst {
			dst[i] = 0
		}
		return dst
	}
	m.ringL.latest(dst)
	return dst
}

func (m *micSource) TimeDomainStereo(l, r []float32) {
	if len(l) != len(r) {
		panic("audiosrc: TimeDomainStereo requires len(l) == len(r)")
	}
	m.pump()
	if !m.ready {
		for i := range l {
			l[i] = 0
			r[i] = 0
		}
		return
	}
	m.ringL.latest(l)
	if m.ringR != nil {
		m.ringR.latest(r)
	} else {
		copy(r, l)
	}
}

func (m *micSource) Drain(dst []float32) int {
	m.pump()
	if !m.ready {
		return 0
	}
	return m.ringL.drain(dst)
}

func (m *micSource) SampleRate() int { return m.sampleRate }
func (m *micSource) Channels() int   { return m.channels }
func (m *micSource) Ready() bool     { return m.ready && !m.closed }
func (m *micSource) Err() error      { return m.err }

func (m *micSource) Close() {
	if m.closed {
		return
	}
	m.closed = true
	if !m.processor.IsUndefined() {
		m.processor.Call("disconnect")
		m.processor.Set("onaudioprocess", js.Null())
	}
	if !m.worklet.IsUndefined() && m.worklet.Truthy() {
		m.worklet.Get("port").Set("onmessage", js.Null())
		m.worklet.Call("disconnect")
	}
	if !m.src.IsUndefined() {
		m.src.Call("disconnect")
	}
	if m.unpatch != nil {
		m.unpatch()
	}
	m.closeMedia()
	if !m.stream.IsUndefined() {
		stopTracks(m.stream)
	}
	if m.ownsCtx && !m.audioCtx.IsUndefined() {
		m.audioCtx.Call("close")
	}
	if m.onProcess.Truthy() {
		m.onProcess.Release()
	}
}

// stopTracks stops every audio track on a MediaStream so the browser mic
// indicator turns off promptly.
func stopTracks(stream js.Value) {
	if stream.IsUndefined() || stream.IsNull() {
		return
	}
	tracks := stream.Call("getTracks")
	n := tracks.Length()
	for i := range n {
		tracks.Index(i).Call("stop")
	}
}

// DrainStereo hands over both channels' unread samples. A mono capture copies
// the one it has into both, as TimeDomainStereo does.
//
// The two rings are written in lockstep by handleProcess, so draining them
// independently returns the same count from each — but the smaller of the two
// is what gets reported rather than the left's, because a source that has just
// gone from one channel to two has a right ring with nothing in it yet, and a
// caller must never be handed a right-channel sample that was not written.
func (m *micSource) DrainStereo(l, r []float32) int {
	if len(l) != len(r) {
		panic("audiosrc: DrainStereo requires len(l) == len(r)")
	}
	m.pump()
	if !m.ready {
		return 0
	}
	n := m.ringL.drain(l)
	if m.ringR == nil {
		copy(r[:n], l[:n])
		return n
	}
	if got := m.ringR.drain(r); got < n {
		n = got
	}
	return n
}

// startScriptProcessor is the original capture graph, kept for any browser
// that will not take a worklet.
//
// Deprecated but universally supported, and — the reason it was the only
// path — its callback runs here in Go without a JS module.
func (m *micSource) startScriptProcessor() {
	m.processor = m.audioCtx.Call("createScriptProcessor", m.opts.BufferSize, m.channels, 1)
	m.onProcess = js.FuncOf(m.handleProcess)
	m.processor.Set("onaudioprocess", m.onProcess)
	m.src.Call("connect", m.processor)
	// Must reach the destination for onaudioprocess to fire. We never write
	// the output buffer, so it stays silent (no mic→speaker echo).
	m.processor.Call("connect", m.audioCtx.Get("destination"))
}
