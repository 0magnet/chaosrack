//go:build !js

package server

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
)

// The relay of an address given to FIND whose site lets no other page read it. It
// reads what a page of this machine names, so what it reads from, what it sends
// and what it answers are each held to a list.

// relayRedirectsMost is how many times an address is followed on.
const relayRedirectsMost = 5

// relayPlaylistMost is the longest playlist read, and relayPlaylistWait how long
// one may take. What else is relayed has no end.
const (
	relayPlaylistMost = 4 << 20
	relayPlaylistWait = 20 * time.Second
)

var (
	errRelayMachine = errors.New("an address of this machine")
	errRelayRound   = errors.New("too many redirects")
	errRelayAddress = errors.New("not an http address")
)

// relayDialAllowed refuses to connect to this machine or what is next to it. It
// has the address the name came to, whatever the name was.
func relayDialAllowed(at netip.AddrPort) error {
	ip := at.Addr().Unmap().WithZone("")
	if ip.IsLoopback() || ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsMulticast() || ip.Is4() && ip.As4()[0] == 0 {
		return errRelayMachine
	}
	return nil
}

// relayClient connects only where dialAllowed lets it, which is relayDialAllowed
// but in a test. A proxy of the environment would be asked in its place.
func relayClient(dialAllowed func(netip.AddrPort) error) *http.Client {
	dialer := &net.Dialer{Timeout: 10 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		at, err := netip.ParseAddrPort(address)
		if err != nil {
			return errRelayMachine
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
			if len(before) > relayRedirectsMost {
				return errRelayRound
			}
			if _, why := mediaaddress.Read(next.URL.String()); !why.None() {
				return errRelayAddress
			}
			next.Header.Del("Referer")
			return nil
		},
	}
}

// relayAllowed reports whether a request may use the relay: a page of this
// machine's own (ownFolderAllowed) whose browser says that it asks.
func relayAllowed(r *http.Request) bool {
	return ownFolderAllowed(r) && r.Header.Get("Sec-Fetch-Site") == "same-origin"
}

// mountRelay serves the relay at mediaaddress.RelayPath.
func mountRelay(r *gin.Engine, client *http.Client) {
	serve := func(c *gin.Context) {
		if !relayAllowed(c.Request) {
			c.Status(http.StatusForbidden)
			return
		}
		c.Header("Cross-Origin-Resource-Policy", "same-origin")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Cache-Control", "no-store")
		if code, why := relayServe(c, client); why != "" {
			c.Header(mediaaddress.RelayRefusal, why)
			c.Status(code)
		}
	}
	r.GET(mediaaddress.RelayPath, serve)
	r.HEAD(mediaaddress.RelayPath, serve)
}

// relayServe answers c with what is at the address it asks for, or says why it does
// not by a status and a word of mediaaddress.RelayRefusal.
func relayServe(c *gin.Context, client *http.Client) (code int, why string) {
	address, trouble := mediaaddress.Read(c.Query("url"))
	if !trouble.None() {
		return http.StatusBadRequest, mediaaddress.RefusalAddress
	}
	return relayAddressServe(c, client, address, nil)
}

// relayAddressServe is relayServe of address, whose site is told headers too.
func relayAddressServe(c *gin.Context, client *http.Client, address mediaaddress.Address, headers map[string]string) (code int, why string) {
	ctx, stop := context.WithCancel(c.Request.Context()) // the page going away ends it
	defer stop()
	req, err := http.NewRequestWithContext(ctx, c.Request.Method, address.String(), http.NoBody)
	if err != nil {
		return http.StatusBadRequest, mediaaddress.RefusalAddress
	}
	req.Header.Set("User-Agent", "chaosrack")
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	if stretch := c.GetHeader("Range"); stretch != "" && !address.HLS() { // a playlist is read whole
		req.Header.Set("Range", stretch)
	}
	resp, err := client.Do(req) //nolint:gosec // the client connects to no address of this machine, and a page of it asked
	if err != nil {
		return http.StatusBadGateway, relayErrorWord(err)
	}
	defer resp.Body.Close() //nolint:errcheck // a read body's close has nothing to report
	switch resp.StatusCode {
	case http.StatusOK, http.StatusPartialContent:
	case http.StatusRequestedRangeNotSatisfiable:
		relayHeadersPass(c, resp, "Content-Range")
		return http.StatusRequestedRangeNotSatisfiable, strconv.Itoa(resp.StatusCode)
	default:
		return http.StatusBadGateway, strconv.Itoa(resp.StatusCode)
	}
	kind, why := relayType(resp)
	if why != "" {
		return http.StatusUnsupportedMediaType, why
	}
	c.Header("Content-Type", kind)
	if kind == mediaaddress.TypeHLS {
		defer time.AfterFunc(relayPlaylistWait, stop).Stop()
		return relayPlaylistServe(c, resp)
	}
	relayHeadersPass(c, resp, "Content-Length", "Content-Range", "Accept-Ranges")
	c.Status(resp.StatusCode)
	c.Writer.WriteHeaderNow()
	if c.Request.Method != http.MethodHead {
		streamCopy(c.Writer, resp.Body)
	}
	return 0, ""
}

// relayPlaylistServe answers with the HLS playlist of resp, the addresses in it
// going through the relay.
func relayPlaylistServe(c *gin.Context, resp *http.Response) (code int, why string) {
	if c.Request.Method == http.MethodHead {
		c.Status(http.StatusOK)
		return 0, ""
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, relayPlaylistMost+1))
	if err != nil || len(body) > relayPlaylistMost {
		return http.StatusBadGateway, mediaaddress.RefusalSilent
	}
	relayed, err := mediaaddress.PlaylistRelayed(string(body), resp.Request.URL)
	switch {
	case errors.Is(err, mediaaddress.ErrPlaylistEncrypted):
		return http.StatusUnsupportedMediaType, mediaaddress.RefusalEncrypted
	case err != nil:
		return http.StatusUnsupportedMediaType, mediaaddress.RefusalList
	}
	c.Data(http.StatusOK, mediaaddress.TypeHLS, []byte(relayed))
	return 0, ""
}

// relayHeadersPass has the answer to c say what resp says by names.
func relayHeadersPass(c *gin.Context, resp *http.Response, names ...string) {
	for _, name := range names {
		if v := resp.Header.Get(name); v != "" {
			c.Header(name, v)
		}
	}
}

// relayTypes are the media types answered that do not begin with audio/ or video/,
// and what each is answered as. Of the pictures SVG is left out, as it can hold script.
var relayTypes = map[string]string{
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

// relayType is the media type resp is answered as, or why it is not. Only a type
// that says nothing is made up for by the file's ending.
func relayType(resp *http.Response) (kind, why string) {
	if e := resp.Header.Get("Content-Encoding"); e != "" && !strings.EqualFold(e, "identity") {
		return "", mediaaddress.RefusalKind
	}
	kind = mediaaddress.TypeOf(resp.Header.Get("Content-Type"))
	if t := relayTypes[kind]; t != "" {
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

// relayErrorWord is why there was no answer.
func relayErrorWord(err error) string {
	switch {
	case errors.Is(err, errRelayMachine):
		return mediaaddress.RefusalMachine
	case errors.Is(err, errRelayRound):
		return mediaaddress.RefusalRound
	case errors.Is(err, errRelayAddress):
		return mediaaddress.RefusalAddress
	}
	return mediaaddress.RefusalSilent
}
