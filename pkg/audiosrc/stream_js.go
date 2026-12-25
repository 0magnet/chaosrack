//go:build js && wasm && !canvasonly

package audiosrc

import (
	"errors"
	"syscall/js"
)

// NewStream plays the audio at url, a file or a live stream such as a radio
// station's, through the speakers and captures it as NewMic captures the
// microphone. opts.Stereo is ignored: a stream is read as two channels, and a
// mono one arrives in both.
//
// The browser hands the capture silence for audio from another site that does
// not allow it (CORS), so the element asks for it with CORS, and such a stream
// fails to load and says so in Err instead. chaosrack serve --stream relays one
// from the page's own site.
//
// Browsers start sound only after a click or key on the page, so a stream
// refused that way starts on the first one.
func NewStream(url string, opts MicOptions) Source {
	if opts.RingSize == 0 {
		opts.RingSize = DefaultRingSize
	}
	m := &micSource{opts: opts, ringL: newRing(opts.RingSize)}
	if opts.Context.Truthy() {
		m.audioCtx = opts.Context
	} else {
		ac := js.Global().Get("AudioContext")
		if !ac.Truthy() {
			m.err = errors.New("AudioContext unavailable")
			return m
		}
		m.audioCtx, m.ownsCtx = ac.New(), true
	}
	m.sampleRate = m.audioCtx.Get("sampleRate").Int()
	m.media = js.Global().Get("document").Call("createElement", "audio")
	m.media.Set("crossOrigin", "anonymous")
	m.media.Set("preload", "auto")
	m.onMedia = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		if !m.closed {
			m.err = errors.New("the stream " + url + " did not load: it may not exist, or not allow other sites to read it (CORS), which chaosrack serve --stream gets around")
		}
		return nil
	})
	m.media.Call("addEventListener", "error", m.onMedia)
	m.media.Set("src", url)
	m.src = m.audioCtx.Call("createMediaElementSource", m.media)
	// The element's own output goes into the graph and nowhere else, so it is
	// heard only through this.
	leave := func() {}
	if opts.Way != nil {
		m.src, leave = opts.Way(m.src)
		m.unpatch = leave
	} else {
		m.src.Call("connect", m.audioCtx.Get("destination"))
	}
	if opts.Also.Truthy() {
		captured := m.src
		m.mediaNode = captured
		m.src = m.audioCtx.Call("createGain")
		captured.Call("connect", m.src)
		opts.Also.Call("connect", m.src)
		m.unpatch = func() {
			captured.Call("disconnect")
			opts.Also.Call("disconnect", m.src)
			leave()
		}
	}
	m.channels = 2
	m.capture()
	m.play()
	return m
}

// StreamNode is what is captured of the stream s captures along with another node
// (MicOptions.Also), or undefined.
func StreamNode(s Source) js.Value {
	if m, ok := s.(*micSource); ok && !m.closed {
		return m.mediaNode
	}
	return js.Undefined()
}

// play starts the stream, or, refused without a click, on the first one.
func (m *micSource) play() {
	m.onGesture = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		if m.closed {
			return nil
		}
		m.audioCtx.Call("resume")
		m.media.Call("play").Call("catch", m.onRefused)
		return nil
	})
	m.onRefused = js.FuncOf(func(_ js.Value, _ []js.Value) any {
		opts := js.Global().Get("Object").New()
		opts.Set("once", true)
		opts.Set("capture", true)
		doc := js.Global().Get("document")
		doc.Call("addEventListener", "pointerdown", m.onGesture, opts)
		doc.Call("addEventListener", "keydown", m.onGesture, opts)
		return nil
	})
	m.media.Call("play").Call("catch", m.onRefused)
}

// closeMedia stops the stream and its download.
func (m *micSource) closeMedia() {
	if !m.media.Truthy() {
		return
	}
	m.media.Call("pause")
	m.media.Call("removeAttribute", "src")
	m.media.Call("load")
	doc := js.Global().Get("document")
	if m.onGesture.Truthy() {
		doc.Call("removeEventListener", "pointerdown", m.onGesture, true)
		doc.Call("removeEventListener", "keydown", m.onGesture, true)
	}
}
