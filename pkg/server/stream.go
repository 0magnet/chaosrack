//go:build !js

package server

import (
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// streamSource is --stream: an audio stream the page plays and draws, relayed
// at /stream for a stream that does not let other sites read it (CORS).
var streamSource string

// streamURL is the page that plays --stream.
const streamURL = "/?audio=/stream&models=audio"

// streamClient waits for a stream's headers but not for its end, which a live
// stream never reaches.
var streamClient = &http.Client{Transport: &http.Transport{
	Proxy:                 http.ProxyFromEnvironment,
	ResponseHeaderTimeout: 15 * time.Second,
}}

// mountStream relays --stream at /stream, one upstream request for each
// listener, ended when the listener goes.
func mountStream(r *gin.Engine) {
	if streamSource == "" {
		return
	}
	r.GET("/stream", func(c *gin.Context) {
		req, err := http.NewRequestWithContext(c.Request.Context(), http.MethodGet, streamSource, http.NoBody)
		if err != nil {
			c.String(http.StatusBadGateway, err.Error())
			return
		}
		resp, err := streamClient.Do(req) //nolint:gosec // the stream the operator named with --stream
		if err != nil {
			c.String(http.StatusBadGateway, err.Error())
			return
		}
		defer resp.Body.Close() //nolint:errcheck // a read body's close has nothing to report
		if resp.StatusCode != http.StatusOK {
			c.String(http.StatusBadGateway, "stream: "+resp.Status)
			return
		}
		c.Header("Content-Type", resp.Header.Get("Content-Type"))
		c.Header("Cache-Control", "no-store")
		c.Status(http.StatusOK)
		streamCopy(c.Writer, resp.Body)
	})
}

// streamCopy writes src to w as it arrives, flushing each read so the
// listener is not held behind a buffer.
func streamCopy(w gin.ResponseWriter, src io.Reader) {
	buf := make([]byte, 16<<10)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return
			}
			w.Flush()
		}
		if err != nil {
			return
		}
	}
}
