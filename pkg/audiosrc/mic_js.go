//go:build js && wasm && !canvasonly

package audiosrc

import (
	"errors"
	"syscall/js"
)

// MicOptions configures a microphone Source.
type MicOptions struct {
	// Stereo requests a two-channel capture. Falls back to mono if the
	// device or browser only exposes one channel; check Channels() after
	// Ready to know what you actually got.
	Stereo bool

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

	// Way, when set, has what NewStream plays heard, in place of its going
	// straight to the speakers, and answers what is captured of it and how to
	// let go of both.
	Way func(media js.Value) (capture js.Value, leave func())
}

// NewMic requests microphone access via getUserMedia and captures the
// continuous sample stream (nodeReader). Samples flow into per-channel ring
// buffers that serve TimeDomain
// (latest window, e.g. xy scope), Drain (the continuous mono stream the
// overlapping STFT needs) and DrainStereo (the same, both channels).
//
// getUserMedia requires a secure context (https or localhost). On file://
// or plain http:// LAN pages, Err() is set once the browser refuses;
// callers should render a fallback.
func NewMic(opts MicOptions) Source {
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
			"latency":          0, // the least (w3.org/TR/mediacapture-streams/#def-constraint-latency)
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

	stream   js.Value
	audioCtx js.Value
	ownsCtx  bool        // false when opts.Context supplied it — never close then
	src      js.Value    // MediaStreamAudioSourceNode
	unpatch  func()      // lets go of the nodes feeding src, nil when none do
	reader   *nodeReader // of src, once capturing

	// media is the <audio> element NewStream plays, mediaNode what is captured
	// of it when another node is captured with it, and its callbacks, kept
	// for the life of the page as the mic's promise callbacks are.
	media, mediaNode              js.Value
	onMedia, onGesture, onRefused js.Func

	ringL *ring
	ringR *ring // nil when mono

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

// capture reads m.src into the rings. m.src, m.audioCtx and m.channels are
// set.
func (m *micSource) capture() {
	m.channels = min(max(m.channels, 1), 2)
	if m.channels == 2 {
		m.ringR = newRing(m.opts.RingSize)
	}
	m.reader = newNodeReader(m.audioCtx, m.src, m.channels)
	m.ready = true
}

// pump puts what has played since the last call into the rings. Every reader
// of them calls it first.
func (m *micSource) pump() {
	if !m.closed && m.reader != nil {
		m.reader.pump(m.ringL, m.ringR)
	}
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
	if m.reader != nil {
		m.reader.close()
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
// The two rings are written in lockstep by pump, so draining them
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
