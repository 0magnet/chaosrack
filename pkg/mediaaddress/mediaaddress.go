// Package mediaaddress reads the address of a sound or a video that a hand gave
// to FIND, and tells one from a name to search for.
package mediaaddress

import (
	"net/netip"
	"net/url"
	"path"
	"strings"

	"github.com/0magnet/chaosrack/pkg/songdeck"
	"github.com/0magnet/chaosrack/pkg/videodeck"
)

// LengthMost is the longest address taken, which FIND's own limit is too.
const LengthMost = 4000

// Recognized reports whether text is meant as an address, a half typed one
// included. Such text is never to be sent to a search.
func Recognized(text string) bool {
	text = strings.ToLower(text)
	if strings.Contains(text, "://") {
		return true
	}
	for _, word := range strings.Fields(text) {
		if wordAddresses(word) {
			return true
		}
	}
	return false
}

// wordAddresses reports whether word, in lower case, is an address or part of one.
func wordAddresses(word string) bool {
	if strings.HasPrefix(word, "www.") || schemeBegun(word) {
		return true
	}
	host, _, slashed := strings.Cut(word, "/")
	if slashed && strings.HasSuffix(host, ":") {
		return true // a scheme short of a slash
	}
	if _, after, ok := strings.Cut(host, "@"); ok {
		host = after
	}
	if ip, err := netip.ParseAddr(strings.Trim(host, "[]")); err == nil && len(host) > 2 {
		return ip.IsValid()
	}
	name, port, _ := strings.Cut(host, ":")
	if strings.HasPrefix(host, "[") || name == "localhost" {
		return true
	}
	ported := port != "" && strings.Trim(port, "0123456789") == ""
	dotted := strings.Contains(strings.Trim(name, "."), ".")
	if slashed || ported {
		return dotted || ported && (slashed || len(port) >= 4)
	}
	// A bare name of three parts is a server's. One of two may be a station's
	// own, as 1.fm is.
	parts := strings.Split(strings.TrimSuffix(name, "."), ".")
	n := len(parts)
	return n >= 3 && max(len(parts[0]), len(parts[n-2])) >= 2 && len(parts[n-1]) >= 2 && strings.Trim(parts[n-1], "abcdefghijklmnopqrstuvwxyz") == "" ||
		n >= 3 && netip4(name)
}

// schemeBegun reports whether text, in lower case, begins as an address does, with
// a slash or a colon too few.
func schemeBegun(text string) bool {
	for _, start := range []string{"/", "http:", "https:", "http/", "https/", "http;", "https;"} {
		if strings.HasPrefix(text, start) {
			return true
		}
	}
	return false
}

// netip4 reports whether name is a number address.
func netip4(name string) bool {
	_, err := netip.ParseAddr(name)
	return err == nil
}

// Address is an address to play.
type Address struct{ at *url.URL }

// Read is the address in text, or what is wrong with it. One with no
// scheme gets the one its host is likely to have.
func Read(text string) (a Address, why Trouble) {
	text = strings.TrimSpace(text)
	lower := strings.ToLower(text)
	switch scheme, _, schemed := strings.Cut(lower, "://"); {
	case len(text) > LengthMost:
		return Address{}, TroubleLong
	case schemed && scheme != "http" && scheme != "https":
		if strings.ContainsAny(scheme, " \t./") {
			return Address{}, TroubleHalf
		}
		return Address{}, TroubleScheme
	case schemed:
	case schemeBegun(lower), strings.ContainsAny(text, " \t"):
		return Address{}, TroubleHalf
	default:
		text = schemeLikely(lower) + "://" + text
	}
	at, err := url.Parse(strings.ReplaceAll(text, " ", "%20"))
	if err != nil || at.Hostname() == "" || strings.HasSuffix(at.Host, ":") {
		return Address{}, TroubleHalf
	}
	if at.User != nil {
		return Address{}, TroubleSecret
	}
	at.Fragment, at.RawFragment = "", ""
	return Address{at}, Trouble{}
}

// schemeLikely is http for a server at home or on a port of its own, as a radio's
// often is, and else https.
func schemeLikely(text string) string {
	host, _, _ := strings.Cut(text, "/")
	name, _, ported := strings.Cut(host, ":")
	if ported || name == "localhost" || netip4(name) {
		return "http"
	}
	return "https"
}

func (a Address) String() string { return a.at.String() }

// Plain reports whether it is an http address, which an https page may not play.
// Its own machine's is let through (w3.org/TR/secure-contexts, 3.1).
func (a Address) Plain() bool {
	if a.at.Scheme != "http" {
		return false
	}
	ip, err := netip.ParseAddr(a.at.Hostname())
	return a.at.Hostname() != "localhost" && (err != nil || !ip.IsLoopback())
}

// ending is that of the file named, in lower case, with its point.
func (a Address) ending() string { return strings.ToLower(path.Ext(a.at.Path)) }

// HLS reports whether it names an HLS playlist.
func (a Address) HLS() bool { return a.ending() == ".m3u8" }

// Listing reports whether it names a playlist that is not HLS, which a browser
// does not play.
func (a Address) Listing() bool { return a.ending() == ".m3u" || a.ending() == ".pls" }

// Type is the media type the ending of the file says, "" for one that says none.
func (a Address) Type() string {
	name := path.Base(a.at.Path)
	switch a.ending() {
	case ".m3u8":
		return TypeHLS
	case ".m4s", ".cmfv", ".cmfa": // the parts of a stream
		return "video/mp4"
	}
	if t := songdeck.Type(name); t != "" {
		return t
	}
	return videodeck.Type(name)
}

// Name is what the displays call it: the file's name, or the host's where that
// names no sound, video or picture.
func (a Address) Name() string {
	if a.Type() != "" || a.Listing() {
		return songdeck.Title(path.Base(a.at.Path))
	}
	return strings.TrimPrefix(a.at.Hostname(), "www.")
}

// sitesOfPages have a page for each sound or video, and its file elsewhere. They
// are named only to say so at once.
var sitesOfPages = []string{"soundcloud.com", "youtube.com", "youtu.be", "spotify.com", "vimeo.com", "bandcamp.com", "mixcloud.com", "twitch.tv", "music.apple.com"}

// Page reports whether it is known to be a web page, and not a sound or a video.
func (a Address) Page() bool {
	if a.ending() == ".html" || a.ending() == ".htm" {
		return true
	}
	host := strings.ToLower(a.at.Hostname())
	for _, site := range sitesOfPages {
		if host == site || strings.HasSuffix(host, "."+site) {
			return a.Type() == ""
		}
	}
	return false
}

// Linkable reports whether text is an address that a link may carry: a whole one,
// with no name or password in it.
func Linkable(text string) bool {
	a, why := Read(text)
	return why.None() && a.String() == text
}
