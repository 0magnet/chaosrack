// Package pagelink is what chaosrack serve --page-links and its page say to each
// other about a web page that has a sound or a video on it.
package pagelink

import "net/url"

// AboutPath answers what is on a page, as a Page. MediaPath is the sound or the
// video itself.
const (
	AboutPath = "/pagelink"
	MediaPath = "/pagelink/media"
)

// What of a page is asked for.
const (
	KindSound = "sound"
	KindVideo = "video"
)

// Page is what is on a page: one track, or those of an album or a list in its order.
type Page struct {
	Title  string  `json:"title"`
	Tracks []Track `json:"tracks"`
}

// Track is one of them, by the address of its own page.
type Track struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

// About is where to ask what is on the page at address.
func About(address string) string { return AboutPath + "?url=" + url.QueryEscape(address) }

// Media is where the kind of the page at address is, for a browser that plays HLS
// or not.
func Media(address, kind string, hls bool) string {
	at := MediaPath + "?kind=" + kind + "&url=" + url.QueryEscape(address)
	if hls {
		at += "&hls=1"
	}
	return at
}
