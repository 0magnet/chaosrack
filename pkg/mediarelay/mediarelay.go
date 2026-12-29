//go:build !js

// Package mediarelay asks another site for a sound or a video that a hand or a list
// named: where it may connect to, what it takes for media, and the words for why it
// does not. chaosrack serve relays with it, and a native rack plays with it.
package mediarelay

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"syscall"
	"time"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
)

// redirectsMost is how many times an address is followed on.
const redirectsMost = 5

var (
	errMachine = errors.New("an address of this machine")
	errRound   = errors.New("too many redirects")
	errAddress = errors.New("not an http address")
)

// DialAllowed refuses to connect to this machine or what is next to it. It
// has the address the name came to, whatever the name was.
func DialAllowed(at netip.AddrPort) error {
	ip := at.Addr().Unmap().WithZone("")
	if ip.IsLoopback() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsMulticast() || ip.Is4() && ip.As4()[0] == 0 {
		return errMachine
	}
	return nil
}

// Client connects only where dialAllowed lets it, which is DialAllowed
// but in a test. A proxy of the environment would be asked in its place.
func Client(dialAllowed func(netip.AddrPort) error) *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		at, err := netip.ParseAddrPort(address)
		if err != nil {
			return errMachine
		}
		return dialAllowed(at)
	}}
	return &http.Client{
		Transport: &http.Transport{
			DialContext:            dialer.DialContext,
			ForceAttemptHTTP2:      true,
			TLSHandshakeTimeout:    10 * time.Second,
			ResponseHeaderTimeout:  15 * time.Second,
			MaxResponseHeaderBytes: 64 << 10,
			MaxIdleConns:           16,
			IdleConnTimeout:        30 * time.Second,
			DisableCompression:     true, // a stretch of a file is one of its bytes as they are
		},
		CheckRedirect: func(next *http.Request, before []*http.Request) error {
			if len(before) > redirectsMost {
				return errRound
			}
			if _, why := mediaaddress.Read(next.URL.String()); !why.None() {
				return errAddress
			}
			next.Header.Del("Referer")
			return nil
		},
	}
}

// types are the media types answered that do not begin with audio/ or video/,
// and what each is answered as. Of the pictures SVG is left out, as it can hold script.
var types = map[string]string{
	"image/avif":                    "image/avif",
	"image/gif":                     "image/gif",
	"image/jpeg":                    "image/jpeg",
	"image/jpg":                     "image/jpeg",
	"image/png":                     "image/png",
	"image/webp":                    "image/webp",
	"application/ogg":               "audio/ogg",
	"application/mp4":               "video/mp4",
	"application/vnd.apple.mpegurl": mediaaddress.TypeHLS,
	"application/x-mpegurl":         mediaaddress.TypeHLS,
	"audio/mpegurl":                 mediaaddress.TypeHLS,
	"audio/x-mpegurl":               mediaaddress.TypeHLS,
	"video/x-mpegurl":               mediaaddress.TypeHLS,
}

// Type is the media type resp is answered as, or why it is not. Only a type
// that says nothing is made up for by the file's ending.
func Type(resp *http.Response) (kind, why string) {
	if e := resp.Header.Get("Content-Encoding"); e != "" && !strings.EqualFold(e, "identity") {
		return "", mediaaddress.RefusalKind
	}
	kind = mediaaddress.TypeOf(resp.Header.Get("Content-Type"))
	if t := types[kind]; t != "" {
		return t, ""
	}
	switch {
	case kind == "audio/x-scpls", kind == "application/pls+xml":
		return "", mediaaddress.RefusalList
	case strings.HasPrefix(kind, "audio/"), strings.HasPrefix(kind, "video/"):
		return kind, ""
	case mediaaddress.PageType(kind):
		return "", mediaaddress.RefusalPage
	case kind == "", kind == "text/plain", strings.HasSuffix(kind, "/octet-stream"):
		at, trouble := mediaaddress.Read(resp.Request.URL.String())
		switch {
		case !trouble.None():
		case at.Listing():
			return "", mediaaddress.RefusalList
		case at.Type() != "":
			return at.Type(), ""
		}
	}
	return "", mediaaddress.RefusalKind
}

// ErrorWord is why there was no answer.
func ErrorWord(err error) string {
	switch {
	case errors.Is(err, errMachine):
		return mediaaddress.RefusalMachine
	case errors.Is(err, errRound):
		return mediaaddress.RefusalRound
	case errors.Is(err, errAddress):
		return mediaaddress.RefusalAddress
	}
	return mediaaddress.RefusalSilent
}
