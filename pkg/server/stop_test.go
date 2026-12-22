//go:build !js

package server

import (
	"context"
	"net"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/assets/gowasm"
	"github.com/0magnet/chaosrack/assets/metersworker"
	"github.com/0magnet/chaosrack/assets/tinywasm"
)

// wasmStandIns gives the three wasm packages stand-ins for the test, so
// wasmfetch.Ensure has nothing to fetch.
func wasmStandIns(t *testing.T) {
	t.Helper()
	gw, ge, tw, te, mw := gowasm.Wasm, gowasm.WasmExec, tinywasm.Wasm, tinywasm.WasmExec, metersworker.Wasm
	t.Cleanup(func() {
		gowasm.Wasm, gowasm.WasmExec, tinywasm.Wasm, tinywasm.WasmExec, metersworker.Wasm = gw, ge, tw, te, mw
	})
	gowasm.Wasm, gowasm.WasmExec = []byte("\x00asm"), []byte("//")
	tinywasm.Wasm, tinywasm.WasmExec = []byte("\x00asm"), []byte("//")
	metersworker.Wasm = []byte("\x00asm")
}

// serve stops when its context ends, as a websh tab's Ctrl+C ends it, and
// gives back its TCP and UDP ports, so the same process can serve again.
func TestServeStopsWhenItsContextEnds(t *testing.T) {
	wasmStandIns(t)
	wasBind, wasPort := bindAddr, webPort
	t.Cleanup(func() {
		bindAddr, webPort = wasBind, wasPort
	})

	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	webPort = l.Addr().(*net.TCPAddr).Port //nolint:forcetypeassert // a tcp listener's
	bindAddr = "127.0.0.1"
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}

	for run := 1; run <= 2; run++ {
		ctx, cancel := context.WithCancel(context.Background())
		cmd := Serve()
		cmd.SetContext(ctx)
		done := make(chan error, 1)
		go func() { done <- cmd.RunE(cmd, nil) }()

		up := false
		for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			resp, err := http.Get("http://" + addr + "/wasm_exec.js") //nolint:noctx // a test's loopback probe
			if err == nil {
				_ = resp.Body.Close() //nolint:errcheck // read nothing
				up = resp.StatusCode == http.StatusOK
				break
			}
		}
		if !up {
			cancel()
			t.Fatalf("run %d: serve did not answer on %s", run, addr)
		}

		start := time.Now()
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("run %d: serve returned %v", run, err)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("run %d: serve still running 5 s after its context ended", run)
		}
		t.Logf("run %d: stopped in %v", run, time.Since(start))

		tl, err := net.Listen("tcp", addr)
		if err != nil {
			t.Fatalf("run %d: the TCP port is still held: %v", run, err)
		}
		_ = tl.Close() //nolint:errcheck // only a probe
		ul, err := net.ListenPacket("udp", net.JoinHostPort("127.0.0.1", strconv.Itoa(webPort)))
		if err != nil {
			t.Fatalf("run %d: the WebTransport UDP port is still held: %v", run, err)
		}
		_ = ul.Close() //nolint:errcheck // only a probe
	}
}
