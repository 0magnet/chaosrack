//go:build js && wasm && !canvasonly

package attractor

import (
	"encoding/json"
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/pagelink"
	"github.com/0magnet/chaosrack/pkg/scene"
)

// The page of a track or a video, given to FIND: chaosrack serve --page-links finds
// what is on it. The address kept, shown and linked stays the page's.

// addressFindsPages reports whether this page's server does that.
func addressFindsPages() bool { return js.Global().Get("__crPageLinks").Truthy() }

// addressPaged reports whether address is known to be a page that the server finds
// the sound or the video of.
func addressPaged(address string) bool {
	a, why := mediaaddress.Read(address)
	return why.None() && a.Page() && addressFindsPages()
}

// addressSource is where the kind at address is played from, and whether that is
// this page's server.
func addressSource(address, kind string, playsHLS func() bool) (at string, relayed bool) {
	if !addressPaged(address) {
		return address, false
	}
	return pagelink.Media(address, kind, playsHLS()), true
}

// pageAsk answers the status, the relay's word and the text of url.
var pageAsk = videoJS("url, refusal", `
return fetch(url, {credentials: "omit", referrerPolicy: "no-referrer", cache: "no-store"}).then(function (r) {
  return r.text().then(function (text) { return [r.status, r.headers.get(refusal) || "", text].join("\t"); });
});`)

// pageTracks is what is on the page at address, or why nothing is.
func pageTracks(address string) (p pagelink.Page, why mediaaddress.Trouble) {
	said, err := scene.Await(pageAsk(pagelink.About(address), mediaaddress.RelayRefusal))
	if err != nil {
		return p, mediaaddress.TroubleSilent
	}
	part := strings.SplitN(said.String(), "\t", 3)
	switch {
	case part[1] != "":
		return p, mediaaddress.Refused(part[1])
	case part[0] != "200":
		return p, mediaaddress.Answered(part[0])
	}
	if err := json.Unmarshal([]byte(part[2]), &p); err != nil || len(p.Tracks) == 0 {
		return p, mediaaddress.Refused(mediaaddress.RefusalPageEmpty)
	}
	return p, why
}
