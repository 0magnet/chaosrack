package audiosrc

import "strings"

// What a page and the server that sends it the machine's sound say to each
// other beside the samples, so that the server can leave the page's own sound
// out: a program's streams all look alike to the sound server, but only the
// page's stops and starts when the page's audio does.
//
// A page says its words as text (wordPage), over the WebSocket or in a
// datagram. The server's come as bytes among the audio, marked so that a page
// or a server from before them takes them for nothing.

// OwnWord is one of them.
type OwnWord string

// The page's words: what its audio is doing. A print of it (OwnPrint) is one
// too.
const (
	// OwnIdle is said first by a page that is not playing, and OwnPlaying by
	// one that is, which says it again now and then.
	OwnIdle    OwnWord = "idle"
	OwnPlaying OwnWord = "playing"
	// OwnStarting and OwnStarted are said as its audio is asked to run and as
	// it does, OwnStopping and OwnStopped the same of its end.
	OwnStarting OwnWord = "starting"
	OwnStarted  OwnWord = "started"
	OwnStopping OwnWord = "stopping"
	OwnStopped  OwnWord = "stopped"
	// OwnSounding is said as a sound follows a long silence, in which a
	// browser stops the stream by itself.
	OwnSounding OwnWord = "sounding"
	// OwnKeep asks for the page's own sound with the rest, as it always was,
	// and OwnLeave for the rest alone.
	OwnKeep  OwnWord = "keep"
	OwnLeave OwnWord = "leave"
)

// The server's words: what is in the samples it sends.
const (
	// OwnOut is everything but the page's own sound.
	OwnOut OwnWord = "out"
	// OwnUnclear is everything, because which stream is the page's is not
	// known yet.
	OwnUnclear OwnWord = "unclear"
	// OwnIn is everything, because it was asked for, or because this server
	// cannot leave a stream out.
	OwnIn OwnWord = "in"
)

const (
	ownPage   = "own "
	ownServer = "\xff\xff\x00\x00own "
)

// FromPage is w as the page sends it.
func (w OwnWord) FromPage() string { return ownPage + string(w) }

// FromServer is w as the server sends it. As a datagram it is a fragment of
// none, which a reader of audio passes over.
func (w OwnWord) FromServer() []byte { return []byte(ownServer + string(w)) }

// OwnWordFromPage is the word in what a page sent, or "".
func OwnWordFromPage(b []byte) OwnWord {
	if w, ok := strings.CutPrefix(string(b), ownPage); ok {
		return OwnWord(w)
	}
	return ""
}

// OwnWordFromServer is the word in what the server sent, or "" for audio.
func OwnWordFromServer(b []byte) OwnWord {
	if len(b) < len(ownServer) || b[0] != ownServer[0] || string(b[:len(ownServer)]) != ownServer {
		return ""
	}
	return OwnWord(b[len(ownServer):])
}

// OwnTalker is a feed whose server can be told of the page's own audio.
type OwnTalker interface {
	// Say sends the server a word, if it is connected.
	Say(w OwnWord)
	// Told is the server's last word on this connection, "" before one.
	Told() OwnWord
	// Sessions counts the connections made, so that a new one can be told
	// everything again.
	Sessions() int
}
