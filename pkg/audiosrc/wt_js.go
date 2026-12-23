//go:build js && wasm && !canvasonly

package audiosrc

import (
	"encoding/base64"
	"errors"
	"strings"
	"syscall/js"
)

// The browser end of the optional WebTransport audio path (?audio=wt).
//
// Kept as thin as it can be, on purpose: nothing in this file can be unit
// tested — there is no WebTransport in Node, so `make test-wasm` cannot
// reach a line of it. Every decision it makes is therefore made by code
// that CAN be tested natively: SelectTransport in transport.go decides
// whether to fall back and what to say about it, Reassembler in
// datagram.go puts the datagrams back together, and BytesToFloat32 in
// wire.go decodes the samples — the same function the WebSocket path
// uses, because both transports carry identical bytes.
//
// What is left here is plumbing: fetch the certificate hash, open the
// session, pump the datagram reader, and hand the pieces to the code
// above. See datagram.go for why datagrams rather than a stream.

// WTOptions configures a WebTransport audio Source.
type WTOptions struct {
	// InfoURL is where the server publishes the WebTransport endpoint
	// and its certificate fingerprint. Empty means same origin,
	// /wt-info. The fingerprint cannot be compiled in: the certificate
	// is generated per run because the browser API that pins one by hash
	// refuses anything valid for more than 14 days.
	InfoURL string

	// URL and CertHash override what /wt-info reports. Both set means
	// /wt-info is never fetched, which is the only way to reach a server
	// that publishes the pair some other way.
	URL      string
	CertHash string

	// SampleRate is the rate the server records at, agreed out of band
	// exactly as for the WebSocket — the wire format carries no rate.
	// Default 24000.
	SampleRate int

	// RingSize is the number of samples retained. Default DefaultRingSize.
	RingSize int

	// Channels is 1 or 2, and means exactly what WSOptions.Channels means:
	// two asks the server for the source as recorded (?ch=2 on the session
	// URL) and keeps a ring per channel. It is here rather than only there
	// because the two transports carry identical bytes and the page must not
	// lose a channel by preferring one of them — a Stereo Embedding that read
	// "mono" against a stereo capture is what a page silently on a
	// one-channel WebTransport looked like. Default 1.
	Channels int

	// Remote is a paired server on another machine (pkg/pairing). Set, the
	// session is opened to it, signed, with its certificates pinned, and
	// opened again when it fails or drops: there is no WebSocket to fall back
	// to, since the page is https and the server is not (mixed content).
	Remote interface {
		URL(path string) string
		CertHashes() []string
	}

	// WS configures the WebSocket source used when WebTransport cannot
	// be had. The fallback is not optional: Safari has no WebTransport
	// at all, and a corporate network that blocks UDP has no QUIC.
	//
	// Its Channels defaults to this source's, so a caller that asks for two
	// channels gets two on whichever transport it ends up on.
	WS WSOptions
}

// NewWebTransport returns a Source that receives audio over WebTransport
// datagrams, falling back to a WebSocket Source whenever it cannot.
//
// The fallback happens automatically at any of five points — no
// WebTransport in this browser, an origin it is not exposed in, no
// /wt-info from the server, a rejected handshake, or a session that dies
// after working — and the reason is reported through Notice(), which the
// status overlay shows. A silent fallback would be indistinguishable from
// WebTransport working, which is the worst possible outcome for a feature
// whose entire point is what happens on a bad link.
//
// That reporting stopped being a nicety when the page began preferring this
// transport with no query parameter (pkg/server/audiowt.go): a fallback is now
// something that happens to someone who never asked for WebTransport at all,
// and the notice is the only place they can find out which transport they are
// on and why.
func NewWebTransport(opts WTOptions) Source {
	if opts.SampleRate == 0 {
		opts.SampleRate = 24000
	}
	if opts.RingSize == 0 {
		opts.RingSize = DefaultRingSize
	}
	if opts.InfoURL == "" {
		opts.InfoURL = "/wt-info"
	}
	if opts.WS.SampleRate == 0 {
		opts.WS.SampleRate = opts.SampleRate
	}
	if opts.WS.RingSize == 0 {
		opts.WS.RingSize = opts.RingSize
	}
	if opts.WS.Channels == 0 {
		opts.WS.Channels = opts.Channels
	}

	w := &wtSource{opts: opts, rings: newStereoRings(opts.RingSize, opts.Channels)}
	supported := !js.Global().Get("WebTransport").IsUndefined() && !js.Global().Get("WebTransport").IsNull()
	if !supported && !secureContext() {
		// SAY WHICH. WebTransport is only exposed in a secure context, so on a
		// page served over plain http to anything but localhost the constructor
		// is missing for a reason that has nothing to do with the browser —
		// and "not supported by this browser" is then a wrong answer that sends
		// whoever reads it looking at their browser version. This is the
		// ordinary case for a server watched from across the LAN, which is
		// precisely the link the transport exists for.
		w.fallBack("WebTransport needs an https origin (http works only on localhost) — using WebSocket")
		return w
	}
	if kind, reason := SelectTransport("wt", WTProbe{Supported: supported}); kind != TransportWebTransport {
		w.fallBack(reason)
		return w
	}
	if opts.Remote != nil {
		w.dialRemote()
		return w
	}
	if opts.URL != "" && opts.CertHash != "" {
		w.dial(opts.URL, []string{opts.CertHash})
		return w
	}
	w.fetchInfo()
	return w
}

type wtSource struct {
	opts WTOptions
	// The samples, and the fold a single-signal reader gets — the WebSocket
	// source's, because the two transports carry identical bytes and a
	// difference here would be a difference in what the page can draw.
	rings *stereoRings
	ra    Reassembler

	wt     js.Value
	reader js.Value
	queue  *jsQueue  // the datagrams read and not yet taken; see pump
	pcm    []float32 // scratch for one message's samples; the rings copy them

	// fallback is the WebSocket Source that takes over once we give up.
	// Non-nil means every method below delegates and this source is
	// nothing but a wrapper carrying a notice.
	fallback Source
	notice   string

	ready  bool
	closed bool

	// What is said to the server beside the audio (OwnTalker), and how: a
	// JS function that sends text in a datagram.
	sessions int
	told     OwnWord
	say      js.Value

	// A paired server is dialed again rather than fallen back from: redialing
	// is a retry waiting, redialFn the timer's callback, made once.
	redialing bool
	redialFn  js.Value
}

// fetchInfo asks the page's own origin where the WebTransport endpoint is
// and what certificate to trust. A failure here is the ordinary case of
// a server started without -wt, so it falls back quietly rather than
// erroring.
func (w *wtSource) fetchInfo() {
	onErr := js.FuncOf(func(_ js.Value, args []js.Value) any {
		w.fallBackProbe(WTProbe{Supported: true, InfoErr: jsError(args, "cannot reach "+w.opts.InfoURL)})
		return nil
	})
	onJSON := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 {
			w.fallBackProbe(WTProbe{Supported: true, InfoErr: errors.New("empty " + w.opts.InfoURL)})
			return nil
		}
		info := args[0]
		url, hash := info.Get("url"), info.Get("certHash")
		if !url.Truthy() || !hash.Truthy() {
			w.fallBackProbe(WTProbe{Supported: true, InfoErr: errors.New(w.opts.InfoURL + " has no url/certHash")})
			return nil
		}
		w.dial(url.String(), []string{hash.String()})
		return nil
	})
	onResp := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if len(args) == 0 || !args[0].Get("ok").Bool() {
			w.fallBackProbe(WTProbe{Supported: true, InfoErr: errors.New(w.opts.InfoURL + " is not being served")})
			return nil
		}
		args[0].Call("json").Call("then", onJSON).Call("catch", onErr)
		return nil
	})
	js.Global().Call("fetch", w.opts.InfoURL).Call("then", onResp).Call("catch", onErr)
}

// dial opens the session, pinning the certificate by fingerprint.
//
// serverCertificateHashes is what makes a generated certificate usable
// from a browser at all: no CA has signed it, and without this the only
// alternatives are installing it in the machine's trust store or running
// the browser with --ignore-certificate-errors. Its cost is the 14-day
// validity cap, which is why the fingerprint is fetched at runtime rather
// than built in.
//
// The channel count rides on the URL's query, exactly as it does on the
// WebSocket's: the CONNECT that opens the session carries it, and a server that
// does not know the parameter answers in mono, which consume still decodes.
func (w *wtSource) dial(url string, certHashes []string) {
	url = withChannels(url, w.opts.Channels)
	hashes := js.Global().Get("Array").New()
	for _, certHash := range certHashes {
		raw, err := base64.RawStdEncoding.DecodeString(strings.TrimRight(certHash, "="))
		if err != nil {
			w.fallBackProbe(WTProbe{Supported: true, DialErr: errors.New("unreadable certificate hash")})
			return
		}
		hashBytes := js.Global().Get("Uint8Array").New(len(raw))
		js.CopyBytesToJS(hashBytes, raw)
		entry := js.Global().Get("Object").New()
		entry.Set("algorithm", "sha-256")
		entry.Set("value", hashBytes)
		hashes.Call("push", entry)
	}
	init := js.Global().Get("Object").New()
	init.Set("serverCertificateHashes", hashes)

	// The constructor throws synchronously on a malformed URL, which in
	// Go/wasm arrives as a panic rather than an error.
	//
	// The recover below catches that on the standard runtime and does NOTHING
	// on the TinyGo one, where the same panic still ends the program with
	// "unreachable" — so the page shim is what actually makes both builds safe,
	// and the recover is the fallback for a host serving this without it.
	defer func() {
		if r := recover(); r != nil {
			w.fallBackProbe(WTProbe{Supported: true, DialErr: errors.New("cannot open " + url)})
		}
	}()
	wt := openWebTransport(url, init)
	if !wt.Truthy() {
		w.fallBackProbe(WTProbe{Supported: true, DialErr: errors.New("cannot open " + url)})
		return
	}
	w.wt = wt

	// Each session's handlers act for that session only: a paired server is
	// dialed again after a failure, and the old session's promises settling
	// late must not end the new one. They are released when it has ended —
	// closed settles last, after ready — or a page retrying through a long
	// outage would keep every attempt's.
	live := func() bool { return w.wt.Equal(wt) }
	var onDialErr, onReady, onClosed, onClosedErr js.Func
	release := func() {
		onDialErr.Release()
		onReady.Release()
		onClosed.Release()
		onClosedErr.Release()
	}
	onDialErr = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if live() {
			w.fallBackProbe(WTProbe{Supported: true, DialErr: jsError(args, "handshake to "+url+" failed")})
		}
		return nil
	})
	onReady = js.FuncOf(func(js.Value, []js.Value) any {
		if live() {
			w.startReading()
		}
		return nil
	})
	// Both in one then: a catch after it would run once closed had released them.
	wt.Get("ready").Call("then", onReady, onDialErr)
	// A session that dies after working falls back too. Reconnecting the
	// WebTransport instead would mean re-fetching the fingerprint and
	// re-dialing on a link that has just proved unreliable, while the
	// WebSocket source already reconnects itself every 2 s — so the
	// simpler path is also the one that recovers.
	onClosed = js.FuncOf(func(js.Value, []js.Value) any {
		if live() {
			w.fallBackProbe(WTProbe{Supported: true, DialErr: errors.New("session closed")})
		}
		release()
		return nil
	})
	onClosedErr = js.FuncOf(func(_ js.Value, args []js.Value) any {
		if live() {
			w.fallBackProbe(WTProbe{Supported: true, DialErr: jsError(args, "session to "+url+" failed")})
		}
		release()
		return nil
	})
	wt.Get("closed").Call("then", onClosed).Call("catch", onClosedErr)
}

// startReading starts the datagram reader. pump hands each datagram to the
// Reassembler, which returns a complete audio chunk or nothing.
func (w *wtSource) startReading() {
	if w.closed || w.fallback != nil {
		return
	}
	if w.opts.Remote != nil {
		w.notice = "" // on the paired server again
	}
	dgrams := w.wt.Get("datagrams")
	if !dgrams.Truthy() || !dgrams.Get("readable").Truthy() {
		w.fallBackProbe(WTProbe{Supported: true, DialErr: errors.New("session has no datagram support")})
		return
	}
	w.reader = dgrams.Get("readable").Call("getReader")

	// Read in JS and queued there (jsqueue_js.go): a Go handler per datagram
	// was a goroutine per datagram. Only the end of the stream calls into Go.
	onEnd := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if !w.closed && w.fallback == nil {
			w.fallBackProbe(WTProbe{Supported: true, DialErr: jsError(args, "datagram stream ended")})
		}
		return nil
	})
	w.queue = newJSQueue("", 1024)
	pumpStream(w.reader, w.queue, onEnd)
	w.say = datagramSender(dgrams)
	w.sessions++
	w.told = ""
}

// pump takes the datagrams that have arrived. Every reader calls it first.
func (w *wtSource) pump() {
	if !w.closed {
		w.queue.eachBytes(w.consume)
	}
}

// consume feeds one datagram, the queue's bytes, to the reassembler.
func (w *wtSource) consume(b []byte) {
	if len(b) == 0 {
		return
	}
	if t := OwnWordFromServer(b); t != "" {
		w.told = t
		return
	}
	payload := w.ra.Next(b) // the Reassembler's own buffer, decoded below before the next
	if payload == nil {
		return
	}
	// The same rings the WebSocket writes into, so ?ch=2 de-interleaves here
	// exactly as it does there.
	//
	// That the interleaving survives a lossy transport is the reassembler's
	// doing, not luck: a fragment boundary is only aligned to a float32
	// (DatagramPayloadSize rounds to four bytes, not eight), so a message
	// delivered half-complete could well end mid-pair — and every sample after
	// it would have its channels swapped, for the rest of the session. The
	// reassembler never delivers a partial message; it abandons it whole. The
	// cost of a loss is therefore one chunk of audio and never the alignment.
	//
	// Decoded into the same buffer every time: a message arrives every few tens
	// of milliseconds for as long as the page is open, and a slice made for
	// each was most of what the page allocated while audio played.
	w.pcm = BytesToFloat32Into(w.pcm, payload)
	if w.rings.write(w.pcm) {
		w.ready = true
	}
}

// Say implements OwnTalker.
func (w *wtSource) Say(word OwnWord) {
	if t, ok := w.fallback.(OwnTalker); ok {
		t.Say(word)
	} else if !w.closed && w.say.Truthy() {
		w.say.Invoke(word.FromPage())
	}
}

// Told implements OwnTalker.
func (w *wtSource) Told() OwnWord {
	if t, ok := w.fallback.(OwnTalker); ok {
		return t.Told()
	}
	return w.told
}

// Sessions implements OwnTalker. Those of the WebSocket fallen back to follow
// on from this one's.
func (w *wtSource) Sessions() int {
	if t, ok := w.fallback.(OwnTalker); ok {
		return w.sessions + t.Sessions()
	}
	return w.sessions
}

// datagramSenderJS sends text in datagrams, taking a refused one for a lost
// one. The specification makes the writable by a call; browsers have it as an
// attribute (W3C WebTransport, WebTransportDatagramDuplexStream).
const datagramSenderJS = `return function(datagrams) {
	let w;
	try {
		w = (datagrams.createWritable ? datagrams.createWritable() : datagrams.writable).getWriter();
	} catch (e) {
		return () => {};
	}
	const text = new TextEncoder();
	return (s) => { w.write(text.encode(s)).catch(() => {}); };
};`

var datagramSenderNew js.Value

func datagramSender(datagrams js.Value) js.Value {
	if datagramSenderNew.IsUndefined() {
		datagramSenderNew = js.Global().Get("Function").New(datagramSenderJS).Invoke()
	}
	return datagramSenderNew.Invoke(datagrams)
}

// fallBackProbe runs the probe through the same decision function the
// constructor used, so there is exactly one place that decides what a
// failure means and how it is worded.
func (w *wtSource) fallBackProbe(p WTProbe) {
	_, reason := SelectTransport("wt", p)
	if reason == "" {
		// A probe carrying no failure at all; there is nothing to
		// report but we were called, so something went wrong.
		reason = "WebTransport stopped for an unstated reason — using WebSocket"
	}
	w.fallBack(reason)
}

// fallBack hands the job to a WebSocket Source. Idempotent: several of
// the promise handlers above can fire for the same failure (a rejected
// handshake also closes the session), and only the first one counts.
func (w *wtSource) fallBack(reason string) {
	if w.closed || w.fallback != nil {
		return
	}
	if w.opts.Remote != nil {
		w.redial(reason)
		return
	}
	w.notice = reason
	w.ready = false
	w.ra.Reset()
	w.fallback = NewWebSocket(w.opts.WS)
	// The fold goes with it. A page that had set the spectrogram to "left"
	// before the fallback would otherwise silently go back to the mix, which
	// looks like the knob stopped working.
	if s, ok := w.fallback.(interface{ SetMonoMode(MonoMode) }); ok {
		s.SetMonoMode(w.rings.mono)
	}
	if !w.wt.IsUndefined() && w.wt.Truthy() {
		w.wt.Call("close")
		w.wt = js.Undefined()
	}
}

// dialRemote opens the session to the paired server, signed afresh: a
// proof opens one session, once.
func (w *wtSource) dialRemote() {
	w.redialing = false
	w.dial(w.opts.Remote.URL("/wt"), w.opts.Remote.CertHashes())
}

// redial is fallBack for a paired server: say why, and try again shortly.
// Several promise handlers can report the same failure; one retry is made.
func (w *wtSource) redial(reason string) {
	if w.redialing {
		return
	}
	w.redialing = true
	if why, _, ok := strings.Cut(reason, " — "); ok {
		reason = why
	}
	w.notice = "paired server: " + reason + " — trying again"
	w.ready = false
	w.ra.Reset()
	if !w.wt.IsUndefined() && w.wt.Truthy() {
		w.wt.Call("close")
		w.wt = js.Undefined()
	}
	if w.redialFn.IsUndefined() {
		w.redialFn = js.FuncOf(func(js.Value, []js.Value) any {
			if !w.closed {
				w.dialRemote()
			}
			return nil
		}).Value
	}
	js.Global().Call("setTimeout", w.redialFn, 3000)
}

// Notice reports a fallback so the status overlay can say so. Empty while
// WebTransport is doing its job.
func (w *wtSource) Notice() string { return w.notice }

func (w *wtSource) TimeDomain(dst []float32) []float32 {
	if w.fallback != nil {
		return w.fallback.TimeDomain(dst)
	}
	w.pump()
	if !w.ready || len(dst) == 0 {
		for i := range dst {
			dst[i] = 0
		}
		return dst
	}
	w.rings.latest(dst)
	return dst
}

func (w *wtSource) TimeDomainStereo(l, r []float32) {
	if w.fallback != nil {
		w.fallback.TimeDomainStereo(l, r)
		return
	}
	if len(l) != len(r) {
		panic("audiosrc: TimeDomainStereo requires len(l) == len(r)")
	}
	w.pump()
	if !w.ready {
		for i := range l {
			l[i], r[i] = 0, 0
		}
		return
	}
	w.rings.latestStereo(l, r)
}

func (w *wtSource) Drain(dst []float32) int {
	if w.fallback != nil {
		return w.fallback.Drain(dst)
	}
	w.pump()
	if !w.ready {
		return 0
	}
	return w.rings.drain(dst)
}

func (w *wtSource) SampleRate() int {
	if w.fallback != nil {
		return w.fallback.SampleRate()
	}
	return w.opts.SampleRate
}

func (w *wtSource) Channels() int {
	if w.fallback != nil {
		return w.fallback.Channels()
	}
	w.pump()
	if !w.ready {
		return 0
	}
	return w.rings.channels()
}

// SetMonoMode chooses how two channels are folded for the readers that want
// one; see stereoRings.setMono. It is applied to the WebSocket fallback too, so
// the knob keeps working across a fallback that happens mid-session.
func (w *wtSource) SetMonoMode(m MonoMode) {
	w.rings.setMono(m)
	if s, ok := w.fallback.(interface{ SetMonoMode(MonoMode) }); ok {
		s.SetMonoMode(m)
	}
}

// MonoMode reports the current fold.
func (w *wtSource) MonoMode() MonoMode { return w.rings.mono }

func (w *wtSource) Ready() bool {
	if w.fallback != nil {
		return w.fallback.Ready()
	}
	w.pump()
	return w.ready && !w.closed
}

// Err reports only the fallback's errors. Nothing this source can do
// wrong is terminal — every failure of the WebTransport path ends in a
// WebSocket, so the error that matters is always that one's. What went
// wrong with WebTransport is a Notice, not an Err, because the audio is
// still arriving.
func (w *wtSource) Err() error {
	if w.fallback != nil {
		return w.fallback.Err()
	}
	return nil
}

func (w *wtSource) Close() {
	if w.closed {
		return
	}
	w.closed = true
	if w.fallback != nil {
		w.fallback.Close()
		return
	}
	if !w.wt.IsUndefined() && w.wt.Truthy() {
		w.wt.Call("close")
	}
}

// jsError turns a rejected promise's argument into a Go error, falling
// back to a description of what was being attempted. Browsers word these
// rejections differently and some of them carry nothing useful, so the
// caller's own phrasing is what the user usually sees.
func jsError(args []js.Value, fallback string) error {
	if len(args) > 0 && args[0].Truthy() {
		if msg := args[0].Get("message"); msg.Truthy() {
			return errors.New(msg.String())
		}
		if args[0].Type() == js.TypeString {
			return errors.New(args[0].String())
		}
	}
	return errors.New(fallback)
}

// secureContext reports whether the page is one WebTransport is exposed in at
// all: https anywhere, or plain http to localhost / 127.0.0.1, which browsers
// treat as trustworthy. Everything else has no WebTransport constructor for a
// reason that is about the page's origin and not about the browser, and saying
// which is the difference between a fallback that explains itself and one that
// sends the reader to check their browser version.
//
// isSecureContext has been in every browser that has WebTransport for far
// longer than WebTransport has existed, so a missing property means an old
// browser — read as "not secure" only in the sense that it is not the case this
// message is for, and SelectTransport's wording is then the right one.
func secureContext() bool {
	v := js.Global().Get("isSecureContext")
	return v.Truthy()
}

// openWebTransport is the WebTransport half of openWebSocket, for the same
// reason: the constructor throws rather than returning an error, and a throw
// reaching Go is a panic that ends the whole program in wasm.
func openWebTransport(url string, init js.Value) js.Value {
	if sh := js.Global().Get("__crWT"); sh.Truthy() {
		return sh.Call("open", url, init)
	}
	ctor := js.Global().Get("WebTransport")
	if ctor.IsUndefined() {
		return js.Value{}
	}
	return ctor.New(url, init) // the caller's recover() is the guard here
}

// DrainStereo hands over both channels' unread samples; see Source.DrainStereo.
// Routed to the fallback while the WebTransport session is not the live one,
// exactly as Drain is — the two transports carry identical bytes, so which one
// is delivering them is not something a reader should have to know.
func (w *wtSource) DrainStereo(l, r []float32) int {
	if len(l) != len(r) {
		panic("audiosrc: DrainStereo requires len(l) == len(r)")
	}
	if w.fallback != nil {
		return w.fallback.DrainStereo(l, r)
	}
	w.pump()
	if !w.ready {
		return 0
	}
	return w.rings.drainStereo(l, r)
}
