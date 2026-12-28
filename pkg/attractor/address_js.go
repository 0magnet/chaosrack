//go:build js && wasm && !canvasonly

package attractor

import (
	"strings"
	"syscall/js"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/pagelink"
	"github.com/0magnet/chaosrack/pkg/scene"
)

// An address given to FIND, of the Radio bay or of the Video bay. The browser
// reads it from its own site. One whose site lets no page read it goes through
// this page's server, where that is chaosrack serve on the same machine.

// findName is what the field find searches for: nothing while an address stands
// in it, which is no one's business but its own site's.
func findName(find js.Value) string {
	text := strings.TrimSpace(find.Get("value").String())
	if mediaaddress.Recognized(text) {
		return ""
	}
	return text
}

// addressRead is the address in text, or why nothing need be asked for to know
// that this page does not play it.
func addressRead(text string, playsHLS func() bool) (a mediaaddress.Address, why mediaaddress.Trouble) {
	a, why = mediaaddress.Read(text)
	switch {
	case !why.None():
	case a.Page() && !addressFindsPages():
		return a, mediaaddress.TroublePage
	case a.Listing():
		return a, mediaaddress.TroubleList
	case a.HLS() && !playsHLS():
		return a, mediaaddress.TroubleHLS
	case a.Plain() && !addressRelays() && js.Global().Get("location").Get("protocol").String() == "https:":
		return a, mediaaddress.TroublePlain
	}
	return a, why
}

// addressRelays reports whether this page's server relays addresses to it.
func addressRelays() bool { return js.Global().Get("__crRelay").Truthy() }

// addressHead answers the status of url, its media type and the relay's word on
// it, letting go of the rest.
var addressHead = videoJS("url, refusal", `
var stop = new AbortController(), late = setTimeout(function () { stop.abort(); }, 30000);
return fetch(url, {credentials: "omit", referrerPolicy: "no-referrer", cache: "no-store", signal: stop.signal}).then(function (r) {
  clearTimeout(late);
  var said = [r.status, r.headers.get("Content-Type") || "", r.headers.get(refusal) || ""].join("\t");
  stop.abort();
  return said;
});`)

// addressOtherWay is where to read address, of kind media, from now that the browser could not,
// "" for nowhere, and then why, and the media type its server says. relayed is that
// it was the relay's.
func addressOtherWay(address, media string, playsHLS func() bool, relayed bool) (by, kind string, why mediaaddress.Trouble) {
	switch {
	case !js.Global().Get("navigator").Get("onLine").Bool() && !addressRelays():
		return "", "", mediaaddress.Trouble{Short: "no network"}
	case relayed && !addressPaged(address):
		return "", kind, mediaaddress.TroubleKind
	}
	at, paged := addressSource(address, media, playsHLS)
	if addressRelays() && !paged {
		at = mediaaddress.Relayed(address)
	}
	said, err := scene.Await(addressHead(at, mediaaddress.RelayRefusal))
	if err != nil {
		if addressRelays() {
			return "", kind, mediaaddress.TroubleSilent
		}
		return "", kind, mediaaddress.TroubleShut
	}
	head := strings.SplitN(said.String(), "\t", 3)
	kind = mediaaddress.TypeOf(head[1])
	status, refusal := head[0], head[2]
	switch {
	case refusal == mediaaddress.RefusalPage && addressFindsPages():
		return pagelink.Media(address, media, playsHLS()), kind, why // of a site not known by name
	case addressRelays() && refusal != "":
		return "", kind, mediaaddress.Refused(refusal)
	case !strings.HasPrefix(status, "2"):
		return "", kind, mediaaddress.Answered(status)
	case relayed:
		return "", kind, mediaaddress.TroubleKind
	case addressRelays():
		return at, kind, why
	case mediaaddress.PageType(kind):
		return "", kind, mediaaddress.TroublePage
	}
	return "", kind, mediaaddress.TroubleKind
}
