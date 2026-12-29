//go:build !js

package server

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
	"github.com/0magnet/chaosrack/pkg/mediarelay"
)

// The relay of an address given to FIND whose site lets no other page read it. It
// reads what a page of this machine names, so what it reads from, what it sends
// and what it answers are each held to a list.

// relayPlaylistMost is the longest playlist read, and relayPlaylistWait how long
// one may take. What else is relayed has no end.
const (
	relayPlaylistMost = 4 << 20
	relayPlaylistWait = 20 * time.Second
)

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
		return http.StatusBadGateway, mediarelay.ErrorWord(err)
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
	kind, why := mediarelay.Type(resp)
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
