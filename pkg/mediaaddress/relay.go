package mediaaddress

import (
	"net/url"
	"strconv"
	"strings"
)

// Trouble is why an address does not play: Short for a status line of 40
// characters, Detail for its tooltip. The zero one is none.
type Trouble struct{ Short, Detail string }

// None reports whether there is no trouble.
func (t Trouble) None() bool { return t.Short == "" }

// What can be wrong with an address before anything is asked of its server.
var (
	TroubleHalf   = Trouble{"that is not a whole address", "an address begins with http:// or https:// and names a server; nothing was searched for"}
	TroubleScheme = Trouble{"only http and https addresses play", "nothing was searched for"}
	TroubleSecret = Trouble{"no address with a password in it", "a browser plays no address with a user name or a password in it"}
	TroubleLong   = Trouble{"the address is too long", "at most " + strconv.Itoa(LengthMost) + " characters"}
	TroublePage   = Trouble{"a web page and not a sound or a video", "FIND plays the address of a sound, a video or a picture itself. The page of chaosrack serve --page-links on your own machine plays those of SoundCloud, Bandcamp, YouTube and others too"}
	TroubleList   = Trouble{"a playlist: paste an address inside it", "the file at this address lists the addresses of streams, and one of those plays here"}
	TroublePlain  = Trouble{"an https page plays no http address", "try it with https:// in front, or in the page of chaosrack serve on your own machine"}
	TroubleHLS    = Trouble{"this browser plays no HLS streams", "Chromium, Brave, Edge and Safari do"}
	TroubleKind   = Trouble{"this browser does not play its kind", "it is a sound, a video or a picture in a form this browser cannot decode, or it is damaged"}
	TroubleShut   = Trouble{"the site lets no other page read it", "the address may also be wrong, or a web page: a browser does not say which. The page of chaosrack serve on your own machine can play most of these"}
	TroubleSilent = Trouble{"its server does not answer", "it may be down, or the address wrong"}
)

// TypeHLS is an HLS playlist's media type (RFC 8216, 4).
const TypeHLS = "application/vnd.apple.mpegurl"

// RelayPath is where chaosrack serve relays an address that lets no page read it,
// to a page of its own on the same machine.
const RelayPath = "/relay"

// Relayed is where the relay has address.
func Relayed(address string) string { return RelayPath + "?url=" + url.QueryEscape(address) }

// RelayRefusal is the header of an answer of the relay that is no media, which
// says why by one of the words below, or by the status of the address's server.
const RelayRefusal = "X-Chaosrack-Relay-Refusal"

// The words of RelayRefusal.
const (
	RefusalAddress       = "address"        // not one that the relay takes
	RefusalMachine       = "machine"        // of this machine itself
	RefusalSilent        = "silent"         // no answer
	RefusalRound         = "round"          // it sends on and on
	RefusalPage          = "page"           // a web page
	RefusalKind          = "kind"           // neither sound, video nor picture
	RefusalList          = "list"           // a playlist that is not HLS
	RefusalEncrypted     = "encrypted"      // a stream whose parts are
	RefusalPageUnknown   = "page-unknown"   // a page of a site that yt-dlp does not know
	RefusalPageProtected = "page-protected" // copy protected
	RefusalPageLogin     = "page-login"     // for those the site lets in
	RefusalPageEmpty     = "page-empty"     // nothing on it to play
	RefusalPageHLS       = "page-hls"       // nothing but HLS, which the browser does not play
	RefusalPageFailed    = "page-failed"    // yt-dlp could not read it
)

var refusalTroubles = map[string]Trouble{
	RefusalAddress:       TroubleHalf,
	RefusalMachine:       {"it is on this machine and not relayed", "a server on this machine has to let other pages read it (CORS)"},
	RefusalSilent:        TroubleSilent,
	RefusalRound:         {"its server sends on and on", "it was followed five times"},
	RefusalPage:          TroublePage,
	RefusalKind:          {"not a sound, a video or a picture", "its server says that it is something else"},
	RefusalList:          TroubleList,
	RefusalEncrypted:     {"an encrypted stream is not relayed", "the site lets no other page read it, and its parts are encrypted"},
	RefusalPageUnknown:   {"a page of a site that is not known", "yt-dlp, which reads pages for chaosrack serve, does not know this site"},
	RefusalPageProtected: {"copy protected: plays on its site", "a protected sound or video is not played here"},
	RefusalPageLogin:     {"its site wants a login for it", "FIND plays what a site shows to anyone"},
	RefusalPageEmpty:     {"nothing on the page plays here", "it may have a sound for the Radio and no video, or have been taken away"},
	RefusalPageHLS:       TroubleHLS,
	RefusalPageFailed:    {"the page could not be read", "what yt-dlp said of it is in the terminal of chaosrack serve; sites change, and a newer yt-dlp may read it"},
}

// Refused is what word of RelayRefusal means, a server's status being a number.
func Refused(word string) Trouble {
	if t, ok := refusalTroubles[word]; ok {
		return t
	}
	if _, err := strconv.Atoi(word); err == nil {
		return Answered(word)
	}
	return TroubleShut
}

// Answered is a server that does not give the address, by its status.
func Answered(status string) Trouble {
	switch status {
	case "404", "410":
		return Trouble{"nothing is at this address", "its server answered " + status}
	case "401", "403":
		return Trouble{"its server does not give it out", "it answered " + status}
	}
	return Trouble{"its server answered " + status, "it gave nothing to play or show"}
}

// TypeOf is contentType without its parameters, in lower case.
func TypeOf(contentType string) string {
	kind, _, _ := strings.Cut(contentType, ";")
	return strings.ToLower(strings.TrimSpace(kind))
}

// PageType reports whether kind, from TypeOf, is a web page's.
func PageType(kind string) bool { return kind == "text/html" || kind == "application/xhtml+xml" }
