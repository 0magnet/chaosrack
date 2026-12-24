//go:build !js

package audiocap

import (
	"log"
	"net"

	"golang.org/x/net/websocket"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

// Feed is a capture for one listener that may be playing on this machine
// itself: what the machine plays but the listener's own sound, which it has
// already and which would come back to it late.
//
// Which stream is the listener's is found from what it says (Hear), or from
// its process (Options.OwnProcess). While that is not known, everything is
// sent, as Start does.
type Feed struct {
	stop func()
	hear func(audiosrc.OwnWord)
}

// Stop ends the capture.
func (f *Feed) Stop() { f.stop() }

// Hear takes a word of the listener's about its own audio.
func (f *Feed) Hear(w audiosrc.OwnWord) {
	if f.hear != nil {
		f.hear(w)
	}
}

// FeedStart is Start for a listener, which is told by say what it is sent:
// audiosrc.OwnOut, OwnUnclear or OwnIn. say is first called after a word of
// the listener's, so one that says nothing is told nothing. It must not block.
//
// Leaving a stream out is only done where the sound server lets one be
// recorded by itself, PulseAudio and PipeWire. Elsewhere, and for a source
// that is no output's monitor, it is Start.
func (o Options) FeedStart(write func([]float32) error, say func(audiosrc.OwnWord)) (*Feed, error) {
	if say == nil {
		say = func(audiosrc.OwnWord) {}
	}
	return o.withDefaults().feedStart(write, say)
}

// feedOfAll is Start as a Feed, which says that all is in it.
func (o Options) feedOfAll(write func([]float32) error, say func(audiosrc.OwnWord)) (*Feed, error) {
	stop, err := o.start(write)
	if err != nil {
		return nil, err
	}
	return &Feed{stop: stop, hear: func(audiosrc.OwnWord) { say(audiosrc.OwnIn) }}, nil
}

// Elsewhere reports whether a listener at addr is on another machine, whose
// own sound is not in this one's. A page on this machine may come by any of
// its addresses.
func Elsewhere(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	ip := net.ParseIP(host)
	if ip == nil || ip.IsLoopback() {
		return false
	}
	at, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}
	for _, a := range at {
		if n, ok := a.(*net.IPNet); ok && n.IP.Equal(ip) {
			return false
		}
	}
	return true
}

// Serve is the WebSocket handler: it forwards every captured chunk as a binary
// frame for the lifetime of the connection, and hears what the page says of
// its own audio (Feed).
//
// One capture per connection, which is one per browser tab. Errors end this
// connection and are logged, never the whole server, because a page that
// cannot get audio is a page without audio and not a reason to stop serving
// everything else.
func (o Options) Serve(ws *websocket.Conn) {
	defer func() { _ = ws.Close() }() //nolint:errcheck // teardown on the way out; nothing is left to report a failure to

	if r := ws.Request(); r != nil {
		o.Elsewhere, o.Listener = o.Elsewhere || Elsewhere(r.RemoteAddr), r.RemoteAddr
	}
	feed, err := o.FeedStart(func(p []float32) error {
		// A []byte makes this a binary frame; a string would make it a text
		// one. That single type choice is the whole encoding switch.
		return websocket.Message.Send(ws, audiosrc.Float32ToBytes(p))
	}, func(w audiosrc.OwnWord) {
		_ = websocket.Message.Send(ws, w.FromServer()) //nolint:errcheck // a socket that is gone ends the loop below
	})
	if err != nil {
		log.Printf("audiocap: %v", err)
		return
	}
	defer feed.Stop()

	// Until the client goes away: a receive error means the socket closed.
	for {
		var said string
		if err := websocket.Message.Receive(ws, &said); err != nil {
			return
		}
		if w := audiosrc.OwnWordFromPage([]byte(said)); w != "" {
			feed.Hear(w)
		}
	}
}

// SessionStart is FeedStart for a session that carries bytes both ways, as a
// WebTransport one does: say sends the feed's words, and hear takes what the
// page at addr sent.
func (o Options) SessionStart(addr string, write func([]float32) error, say func([]byte)) (stop func(), hear func([]byte), err error) {
	o.Elsewhere, o.Listener = o.Elsewhere || Elsewhere(addr), addr
	feed, err := o.FeedStart(write, func(w audiosrc.OwnWord) { say(w.FromServer()) })
	if err != nil {
		return nil, nil, err
	}
	return feed.Stop, func(b []byte) {
		if w := audiosrc.OwnWordFromPage(b); w != "" {
			feed.Hear(w)
		}
	}, nil
}
