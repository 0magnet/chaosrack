//go:build js && wasm && !canvasonly

package attractor

import (
	"strconv"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/dom"
	"github.com/0magnet/chaosrack/pkg/glctx"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
	"github.com/0magnet/chaosrack/pkg/pairing"
)

// Shared plumbing for audio-driven modes (spectrogram, xy scope, and
// eventually audio-modulated attractors). The audiosrc.Source is created
// lazily on first entry into any audio mode and kept alive across mode
// switches so the mic permission prompt only appears once. It's also
// safe to have live when the user is in an attractor mode — no cost, no
// CPU work, just an idle AudioContext.

// audioModes is the plumbing the audio-driven modes share: the source, the
// overlay, and the function generator standing in for one.
type audioModes struct {
	source      audiosrc.Source
	sourceTried bool
	// tuned is the stream the Radio module put on in place of the capture,
	// "" when it has none.
	tuned string
	// video is that it is the sound of what the Video bay has on (videoplayer_js.go).
	video bool
	// micOn is the Mixer's MIC switch: the capture is the microphone
	// (mic_js.go). Off, it is the server's feed or the page's own speakers.
	micOn      bool
	modeActive bool // last frame we rendered an audio mode
	overlay    js.Value
	msgLast    string  // last status text shown (so we don't re-show every frame)
	hideFn     js.Func // cached auto-hide callback (never re-created)

	// The generators, and the bus that patches them, the capture and the model
	// to the rack's four channels (bus_js.go): the bus is the source every
	// analysis reads, its pair of channels the rack's signal.
	funcGen *audiosrc.FuncGen
	bus     *audiosrc.Bus
}

var aud audioModes

// ensureAudioSource returns the shared audio source, creating it on first
// call. Safe to call every frame — the second and subsequent calls just
// return the cached value. Returns nil only if the source can't be
// constructed at all (unlikely; a failed source still returns non-nil
// with Ready()==false and Err()!=nil).
//
// The backend is chosen from the ?audio= query param:
//   - audio=ws (or websocket): stream from a WebSocket server (the
//     audioprism-go-style /ws feed served by chaosrack audiows). An optional
//     ?wsurl= overrides the endpoint; default is same-origin /ws.
//   - audio=wt (or webtransport): the same audio over WebTransport
//     datagrams, which pays off on a remote or lossy link because a lost
//     packet costs one chunk instead of stalling the feed (see the
//     framing in audioprism-go's wsaudio). It falls back to the WebSocket
//     by itself when the browser has no WebTransport, the origin is not a
//     secure context, or the handshake fails.
//   - an http(s) URL or a path on this site: that stream, played and drawn
//     (audiosrc.NewStream; serve --stream relays one at /stream);
//   - anything else / absent: the browser microphone via getUserMedia.
//
// This is a query parameter and, since the root server grew a WebTransport
// listener, no longer the way anyone gets there: a capturing server writes
// __crAudio="wt" into the page and the WebTransport source is what a plain
// visit uses, falling back on its own. The parameter is what remains for
// forcing one transport or the other while debugging a fallback — "?audio=ws"
// pins the WebSocket, "?audio=wt" asks for WebTransport against a server whose
// page did not offer it.
func (au *audioModes) ensureAudioSource() audiosrc.Source {
	b := au.rackBus()
	if mixCarriesCapture() {
		au.ensureCapture()
	}
	return b
}

// ensureCapture makes the capture on first call: the microphone while the
// Mixer's MIC is on, else the feed the server offers, or with none the
// page's own speakers, as a monitor of them.
func (au *audioModes) ensureCapture() {
	if au.source != nil || !rackPowered() {
		return
	}
	if au.sourceTried {
		return
	}
	au.sourceTried = true
	if au.micOn {
		au.source = micNew()
		micWatch(au.source)
		return
	}
	if u := audioStreamURL(); u != "" {
		// A stream plays through the shared context for the session, as the
		// mic's capture does.
		ctx := acquireAudioCtx("stream")
		mixEnsure(ctx)
		au.source = audiosrc.NewStream(u, audiosrc.MicOptions{Context: ctx, Way: effects.stationJoin})
		return
	}
	switch feed := feedNew(); {
	case feed != nil:
		au.source = audiosrc.NewDirect(feed, pageTap)
	case audioBackendKind() == "mic":
		// Asked for by name (?audio=mic), as MIC asks.
		au.source = micNew()
	default:
		// No feed: what the page plays, tapped off its speakers. The
		// Mixer's lease on the context is held for the session, as the
		// mic's is.
		ctx := mixAcquire()
		if !ctx.Truthy() {
			au.source = &audiosrc.Silence{}
			return
		}
		au.source = audiosrc.NewTap(ctx, mixOut.spk)
	}
}

// feedNew is a connection to the server's sound, or nil where it offers none.
func feedNew() audiosrc.Source {
	ws := audiosrc.WSOptions{
		URL:        queryParam("wsurl"),
		SampleRate: wsSampleRate(),
		// Two channels, because the Stereo Embedding has nothing to show
		// without them and will not invent them. The server must understand
		// the request: mono would be split into left and right all the same.
		Channels: 2,
	}
	switch audioBackendKind() {
	case "ws", "websocket":
		return audiosrc.NewWebSocket(ws)
	case "wt", "webtransport":
		// The same WSOptions go along as the fallback, so ?wsurl= and
		// ?wsrate= keep working when WebTransport is declined.
		opts := audiosrc.WTOptions{
			URL:        queryParam("wturl"),
			CertHash:   queryParam("wthash"),
			SampleRate: wsSampleRate(),
			// Two channels here as well as on the fallback. Asking on only one
			// of them would make the Stereo Embedding work or not depending on
			// which transport the page happened to land on, which is
			// indistinguishable from the mode being broken.
			Channels: 2,
			WS:       ws,
		}
		// A paired server on another machine (pkg/pairing) is dialed by its key,
		// and again when it drops, never fallen back from.
		if t := pairing.Current(); t != nil {
			opts.Remote = t
		}
		return audiosrc.NewWebTransport(opts)
	}
	return nil
}

// micNew is the microphone, through getUserMedia. The capture graph rides
// the shared context, and the mic lease is held for the session: the source
// is kept alive across mode switches, so suspending its context out from
// under it would stall the rings.
func micNew() audiosrc.Source {
	return audiosrc.NewMic(audiosrc.MicOptions{
		Stereo:  true,
		Context: acquireAudioCtx("mic"),
	})
}

// micSet is the Mixer's MIC switched: the capture opens again on the
// microphone or off it.
func (au *audioModes) micSet(on bool) {
	if on == au.micOn {
		return
	}
	au.micOn = on
	au.captureAgain()
}

// captureAgain closes the capture and opens the one there is to open now. A
// station the Radio module tuned stays on.
func (au *audioModes) captureAgain() {
	if au.tuned != "" {
		return
	}
	if au.source != nil {
		au.source.Close()
		au.source = nil
	}
	au.sourceTried = false
	if mixCarriesCapture() {
		au.ensureCapture()
	}
}

// fg returns the function generator, creating it on first use.
func (au *audioModes) fg() *audiosrc.FuncGen {
	if au.funcGen == nil {
		au.funcGen = audiosrc.NewFuncGen()
	}
	return au.funcGen
}

// rackBus is the bus, made on first use with the Mixer's pins as they are.
// Its capture is only ever one already made: reading the bus does not make
// one, so the render loop is never what pops a microphone prompt
// (ensureAudioSource is what does).
func (au *audioModes) rackBus() *audiosrc.Bus {
	if au.bus == nil {
		au.bus = audiosrc.NewBus(au.fg())
		mixToBus(au.bus)
		au.bus.Capture = func() audiosrc.Source { return au.source }
		au.bus.Model = busModel
	}
	return au.bus
}

// activeAudioSource is the source actually feeding the analysis paths: the
// bus, whose pair is the rack's signal.
//
// It exists because code that read aud.source directly — the capture — saw
// nothing when the generators were the signal: the xy scope drew a Lissajous
// while the spectrogram and the FVF display next to it stayed black. Unlike
// ensureAudioSource this creates nothing: the render loop must not be what
// pops a microphone prompt.
func (au *audioModes) activeAudioSource() audiosrc.Source { return au.rackBus() }

// audioBackendKind reads the ?audio= query param (empty when absent).
// audioBackendKind picks where audio comes from: the WebSocket feed, the
// WebTransport one, or this machine's microphone.
//
// THE SERVER ANSWERS THIS unless the URL overrules it. A server started with
// --audio (and chaosrack audiows, which is nothing but that) writes window.__crAudio
// into the page it serves, so a page that HAS a feed uses it without being
// asked to. ?audio= is still honored first, because an explicit request is a
// request — including "?audio=mic" to refuse a feed that is on offer.
//
// It used to read the query alone, which meant the one arrangement that cannot
// fail — a server capturing audio, serving the page, on the same port — still
// showed silence until you knew to add ?audio=ws. And the reverse mistake was
// worse: ?audio=ws against a server without --audio is a socket that cannot
// connect and an error overlay, which is the app reporting a fault when nothing
// is faulty. Neither case can arise now: the page asks for a feed exactly when
// one exists.
//
// __crAudio is now "wt" whenever the server has a WebTransport listener up
// beside /ws, which is the default. That is a PREFERENCE, not a promise: the
// WebTransport source declines to the WebSocket by itself and says so. The
// server answers "ws" when it has no listener, so the one case where the
// fallback would be certain does not cost a /wt-info round trip to discover.
func audioBackendKind() string {
	if q := queryParam("audio"); q != "" {
		return q
	}
	// A paired server answers it as the serving one would: its feed, if it
	// captures.
	if t := pairing.Current(); t != nil && t.Audio() != "" {
		return t.Audio()
	}
	if a := js.Global().Get("__crAudio"); a.Truthy() {
		return a.String()
	}
	return "" // no feed offered: the microphone, as before
}

// audioStreamURL is the stream ?audio= names, an http(s) URL or a path on
// this site such as serve --stream's /stream, or "" for a feed or the mic.
func audioStreamURL() string {
	q := queryParam("audio")
	if strings.HasPrefix(q, "http://") || strings.HasPrefix(q, "https://") || strings.HasPrefix(q, "/") {
		return q
	}
	return ""
}

// wsSampleRate is the rate the WS server records at. The wire format carries
// no rate, so the consumer must be told; chaosrack audiows defaults to 24000 — the
// same rate audioprism-go records at (pulse.RecordSampleRate(24000)) and the
// rate its spectrogram package (sg.SampleRate) is designed around, so the
// scroll speed and frequency bins match the reference exactly. An optional
// ?wsrate= overrides it. This rate drives the scroll pacing and the FVF
// pitch/AudioContext, so a mismatch shifts pitch (and scroll speed) by the ratio.
func wsSampleRate() int {
	if v := queryParam("wsrate"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	if t := pairing.Current(); t != nil && t.Rate() > 0 {
		return t.Rate() // the paired server's, from its hello
	}
	return 24000
}

// queryParam returns the named URL query parameter from window.location,
// or "" if not present.
func queryParam(name string) string {
	search := js.Global().Get("location").Get("search")
	params := js.Global().Get("URLSearchParams").New(search)
	if v := params.Call("get", name); v.Truthy() {
		return v.String()
	}
	return ""
}

// isAudioMode reports whether the mode bypasses the 3D pipeline and draws
// on its own 2D program. Only the two scopes do now — the spectrogram is a
// textured plane model that goes through the normal 3D render path (so it
// rotates/zooms like other models); it's handled in generateForMode.
func isAudioMode(mode string) bool {
	return OnTube(mode)
}

// renderAudioFrame dispatches to a bypass audio mode's renderer (xy).
// Called from renderLoop when isAudioMode(selectedMode) is true.
func renderAudioFrame(mode string) {
	switch mode {
	case OscilloscopeModel:
		oscilloscopes.draw()
		if !modelListens(mode) {
			return
		}
	case "xy":
		renderXYFrame()
	case "rta":
		generateRTA()
	case "xfer":
		generateTransfer()
	}
	aud.maybeShowAudioStatus()
}

// activateAudioMode runs once when the mode dispatch transitions from an
// attractor mode into an audio mode. It kicks off the audio source (mic
// permission prompt, or WebSocket connect) but otherwise does nothing
// heavy — the individual renderers do their own lazy shader/texture setup.
func (au *audioModes) activateAudioMode() {
	au.modeActive = true
	if modelListens(run.selectedMode) {
		au.ensureAudioSource()
	}
}

// deactivateAudioMode runs once when we transition back out of an audio
// mode. Restores the attractor pipeline: rebinds the attractor shader
// program and marks static geometry dirty so the next indexed upload
// re-sets attribute pointers (audio modes leave their own attribute
// pointers active on aPos).
func (au *audioModes) deactivateAudioMode() {
	au.modeActive = false
	if !gpu.program.IsUndefined() {
		glctx.GL.Call("useProgram", gpu.program)
	}
	gpu.staticDirty = true
	if au.overlay.Truthy() {
		au.overlay.Get("style").Set("display", "none")
	}
}

// maybeShowAudioStatus creates a small overlay message when the mic
// isn't Ready yet (permission still pending, or denied). The overlay
// lives at the top-center of the canvas. Hidden once the source starts
// producing samples, or when we leave audio mode.
func (au *audioModes) maybeShowAudioStatus() {
	src := au.activeAudioSource()
	if src.Ready() && src.Err() == nil {
		// A working source may still have something to say. The
		// WebTransport source falls back to a WebSocket by itself when
		// WebTransport is unavailable, and that fallback is Ready with
		// no Err — so without this it would be reported by nothing at
		// all, and a page silently on the wrong transport looks exactly
		// like a page on the right one.
		if n, ok := au.source.(audiosrc.Notifier); ok { // the capture's, which the bus carries
			if notice := n.Notice(); notice != "" {
				au.showAudioStatus(notice)
				return
			}
		}
		if au.overlay.Truthy() {
			au.overlay.Get("style").Set("display", "none")
		}
		au.msgLast = "" // source recovered; a future error will re-show
		return
	}
	msg := "Starting the capture…"
	if au.micOn {
		msg = "Requesting microphone access…"
	}
	if err := src.Err(); err != nil {
		msg = "Audio unavailable: " + err.Error()
	}
	au.showAudioStatus(msg)
}

// showAudioStatus puts one line in the overlay, creating it on first use.
func (au *audioModes) showAudioStatus(msg string) {
	// Only (re)show when the status text CHANGES — otherwise a persistent error
	// (mic denied, ws down) would re-appear every frame and could never be
	// dismissed. Once shown it auto-hides after a few seconds and can be tapped
	// away; a genuinely new status shows again.
	if msg == au.msgLast {
		return
	}
	au.msgLast = msg
	if !au.overlay.Truthy() {
		au.overlay = dom.Doc.Call("createElement", "div")
		au.overlay.Set("id", "audio-status-overlay")
		style := au.overlay.Get("style")
		style.Set("position", "fixed")
		style.Set("top", "20px")
		style.Set("left", "50%")
		style.Set("transform", "translateX(-50%)")
		style.Set("padding", "8px 14px")
		style.Set("background", "rgba(0,0,0,0.7)")
		style.Set("color", "#fff")
		style.Set("font-family", "monospace")
		style.Set("font-size", "13px")
		style.Set("border", "1px solid #555")
		style.Set("border-radius", "4px")
		style.Set("z-index", "var(--z-status)")
		style.Set("cursor", "pointer") // tap to dismiss
		style.Set("pointer-events", "auto")
		dom.On(au.overlay, "click", func(this js.Value, a []js.Value) any {
			au.overlay.Get("style").Set("display", "none")
			return nil
		})
		dom.Body.Call("appendChild", au.overlay)
	}
	au.overlay.Set("textContent", msg+"   ✕")
	au.overlay.Get("style").Set("display", "block")
	// Auto-hide after 5s so it never sticks; the source keeps trying
	// regardless. One cached js.Func — a fresh FuncOf per status change never
	// got released, which leaked a closure every message on a flaky source.
	if au.hideFn.IsUndefined() {
		au.hideFn = dom.FuncOf(func(this js.Value, a []js.Value) any {
			if au.overlay.Truthy() {
				au.overlay.Get("style").Set("display", "none")
			}
			return nil
		})
	}
	js.Global().Call("setTimeout", au.hideFn, 5000)
}

// tune puts the stream at u on in place of the capture, closing whatever was
// there. What the rack plays is captured with it, so the models still draw
// the instruments. "" puts the capture back as it was.
func (au *audioModes) tune(u string) {
	if au.video && u != "" {
		video.soundTaken()
	}
	au.video = false
	if au.source != nil {
		au.source.Close()
	}
	au.source, au.sourceTried, au.tuned = nil, u != "", u
	if u == "" {
		if mixCarriesCapture() {
			au.ensureCapture()
		}
		mixOutSync()
		return
	}
	ctx := acquireAudioCtx("stream")
	mixEnsure(ctx)
	au.source = audiosrc.NewStream(u, audiosrc.MicOptions{Context: ctx, Also: mixOut.spk, Way: effects.stationJoin})
	mixOutSync()
}

// pageTap is what the page plays, read off the Mixer's speakers, or nil
// until something has played: the context starts with the first sound.
func pageTap() audiosrc.Source {
	if !mixOut.ctx.Truthy() {
		return nil
	}
	return audiosrc.NewTap(mixOut.ctx, mixOut.spk)
}
