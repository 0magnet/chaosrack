//go:build !js

package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"
)

// stopWait is how long a stopped server gives open requests to finish.
const stopWait = 2 * time.Second

// ServeUntilDone serves h on ln until ctx is done, then shuts the server
// down and returns nil. A websh tab cancels ctx on Ctrl+C, which is how the
// prompt comes back; a terminal's SIGINT still ends the process.
func ServeUntilDone(ctx context.Context, ln net.Listener, h http.Handler) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: time.Minute}
	served := make(chan error, 1)
	go func() { served <- srv.Serve(ln) }()
	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.Background(), stopWait)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		_ = srv.Close() //nolint:errcheck // the requests that outstayed stopWait are cut off, which is the point
	}
	if err := <-served; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// serveStopped undoes what a run of serve set up, so the process it ran in
// goes on without it and can run serve again: the captures, the WebTransport
// socket, and the cleanups a signal would have run.
func serveStopped() {
	audioMu.Lock()
	dropAudioConns()
	audioMu.Unlock()
	if wtSrv != nil {
		_ = wtSrv.Close() //nolint:errcheck // stopping; nothing is left to tell
	}
	if wtConn != nil {
		_ = wtConn.Close() //nolint:errcheck // likewise
	}
	wtSrv, wtConn, wtAudio, wtStarted = nil, nil, false, false
	shutdownHooksRun()
	sigOnce = sync.Once{}
}
