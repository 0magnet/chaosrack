//go:build !js

// Excluded from the js/wasm test run, which has no UDP sockets. The
// browser side of this transport cannot be tested at all — there is no
// WebTransport in Node — so this is as close as it gets: a real QUIC
// handshake against a real HTTP/3 server, pinning the same generated
// certificate by the same SHA-256 the page is given, and reassembling the
// datagrams with the same code the page runs.
//
// What it does NOT cover is the browser: the WebTransport constructor,
// serverCertificateHashes, and the datagrams.readable reader are all
// implemented by Chrome, and nothing here can exercise them.

package wtaudio

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/quic-go/quic-go/http3"
	"github.com/quic-go/webtransport-go"

	"github.com/0magnet/chaosrack/pkg/audiosrc"
)

func TestServerStreamsToARealQUICClient(t *testing.T) {
	// Take a port from the kernel and hand the socket to the server, so
	// there is no window in which something else could take it.
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("no UDP loopback here: %v", err)
	}
	defer pc.Close() //nolint:errcheck // the server closes it; this is belt and braces

	chunk := samples(2400) // one PulseAudio chunk: 0.1 s at 24 kHz
	// The channel count travels in the CONNECT's query, which is the ONLY
	// place a per-session parameter can travel on this transport — there is no
	// handshake message and the datagrams carry nothing but audio. Captured
	// here so the assertion can be made after the session is up; the read
	// happens on the same goroutine that the receive loop below waits on.
	askedFor := make(chan string, 1)
	srv, err := New(Config{
		Addr:       pc.LocalAddr().String(),
		Path:       "/wt",
		SampleRate: 24000,
		Logf:       t.Logf,
		Capture: func(r *http.Request, write func([]float32) error, say func([]byte)) (Capturing, error) {
			askedFor <- r.URL.Query().Get("ch")
			done := make(chan struct{})
			go func() {
				tick := time.NewTicker(5 * time.Millisecond)
				defer tick.Stop()
				for {
					select {
					case <-done:
						return
					case <-tick.C:
						if err := write(chunk); err != nil {
							return // session gone
						}
					}
				}
			}()
			return Capturing{Stop: func() { close(done) }, Hear: func(b []byte) { say(append([]byte("heard "), b...)) }}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(pc) }() //nolint:errcheck // returns when Close is called below
	defer srv.Close()                 //nolint:errcheck // teardown

	info := srv.Info("127.0.0.1:1")

	// Exactly what serverCertificateHashes does in a browser: trust this
	// one certificate because its fingerprint matches, and nothing else.
	tlsConf := &tls.Config{
		InsecureSkipVerify: true, //nolint:gosec // replaced by the fingerprint check below, which is stricter
		MinVersion:         tls.VersionTLS13,
		NextProtos:         []string{http3.NextProtoH3},
		// VerifyConnection rather than VerifyPeerCertificate because it
		// also runs on a resumed session, which the latter does not —
		// a resumption would otherwise skip the only check there is.
		VerifyConnection: func(state tls.ConnectionState) error {
			if len(state.PeerCertificates) == 0 {
				return errors.New("no certificate presented")
			}
			if sha256.Sum256(state.PeerCertificates[0].Raw) != srv.Cert().SHA256 {
				return errors.New("certificate fingerprint does not match /wt-info")
			}
			return nil
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	tr := &webtransport.Transport{TLSClientConfig: tlsConf}
	defer tr.Close() //nolint:errcheck // teardown
	// ?ch=2 exactly as pkg/audiosrc appends it to the URL /wt-info published.
	rsp, sess, err := tr.Dial(ctx, info.URL+"?ch=2", nil)
	if err != nil {
		t.Fatalf("dialing %s: %v", info.URL, err)
	}
	if rsp.StatusCode != http.StatusOK {
		t.Fatalf("CONNECT answered %d", rsp.StatusCode)
	}
	defer sess.CloseWithError(0, "") //nolint:errcheck // teardown

	// A ServeMux matches on the path alone, so the query survives the routing
	// — but nothing else would say so, and if it did not, a page asking for two
	// channels would get one and the stereo displays would report a mono
	// source against a stereo capture.
	if ch := <-askedFor; ch != "2" {
		t.Errorf("the capture was asked for ch=%q, want \"2\" — the session query did not reach it", ch)
	}

	var r audiosrc.Reassembler
	var got []float32
	for got == nil {
		dg, err := sess.ReceiveDatagram(ctx)
		if err != nil {
			t.Fatalf("receiving a datagram: %v (reassembler dropped %d)", err, r.Dropped)
		}
		if len(dg) > audiosrc.DefaultMaxDatagramSize {
			t.Fatalf("a %d-byte datagram arrived, over the %d assumed", len(dg), audiosrc.DefaultMaxDatagramSize)
		}
		if payload := r.Push(dg); payload != nil {
			got = audiosrc.BytesToFloat32(payload)
		}
	}

	if len(got) != len(chunk) {
		t.Fatalf("received %d samples, want %d", len(got), len(chunk))
	}
	for i := range chunk {
		if math.Float32bits(got[i]) != math.Float32bits(chunk[i]) {
			t.Fatalf("sample %d = %v, want %v", i, got[i], chunk[i])
		}
	}
	t.Logf("one chunk of %d samples arrived over QUIC datagrams; %d incomplete messages dropped", len(got), r.Dropped)

	// And words go both ways beside it.
	if err := sess.SendDatagram([]byte("a word")); err != nil {
		t.Fatal(err)
	}
	for {
		dg, err := sess.ReceiveDatagram(ctx)
		if err != nil {
			t.Fatalf("no answer to a word: %v", err)
		}
		if string(dg) == "heard a word" {
			break
		}
	}
}

// A client that does not know the fingerprint must be refused. This is
// the other half of what the generated certificate means: no CA has
// signed it, so the only thing that makes it acceptable is the hash the
// page was handed.
func TestUnpinnedClientIsRefused(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("no UDP loopback here: %v", err)
	}
	defer pc.Close() //nolint:errcheck // teardown

	srv, err := New(Config{
		Addr: pc.LocalAddr().String(),
		Logf: t.Logf,
		Capture: func(*http.Request, func([]float32) error, func([]byte)) (Capturing, error) {
			return Capturing{Stop: func() {}}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(pc) }() //nolint:errcheck // returns when Close is called below
	defer srv.Close()                 //nolint:errcheck // teardown

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tr := &webtransport.Transport{TLSClientConfig: &tls.Config{
		MinVersion: tls.VersionTLS13,
		NextProtos: []string{http3.NextProtoH3},
	}}
	defer tr.Close() //nolint:errcheck // teardown
	if _, _, err := tr.Dial(ctx, srv.Info("127.0.0.1:1").URL, nil); err == nil {
		t.Error("a client that verified nothing was allowed to connect")
	}
}

// With no capture the listener serves no audio, and the sessions Handle adds
// work on it: a stream opened by the client is the handler's, both ways.
func TestHandleServesSessionsBesideNoAudio(t *testing.T) {
	pc, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("cannot bind UDP here: %v", err)
	}
	srv, err := New(Config{Addr: pc.LocalAddr().String()})
	if err != nil {
		t.Fatal(err)
	}
	srv.Handle("/echo", func(sess *webtransport.Session, _ *http.Request) {
		str, err := sess.AcceptStream(sess.Context())
		if err != nil {
			return
		}
		buf := make([]byte, 5)
		if _, err := str.Read(buf); err == nil {
			_, _ = str.Write(buf) //nolint:errcheck // the test reads it or fails
		}
		<-sess.Context().Done()
	})
	go func() { _ = srv.Serve(pc) }() //nolint:errcheck // returns when Close is called below
	defer srv.Close()                 //nolint:errcheck // teardown

	tr := &webtransport.Transport{TLSClientConfig: &tls.Config{
		InsecureSkipVerify: true, //nolint:gosec // a test against its own server
		NextProtos:         []string{http3.NextProtoH3},
	}}
	defer tr.Close() //nolint:errcheck // teardown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if rsp, _, err := tr.Dial(ctx, srv.URL("127.0.0.1", "/wt"), nil); err == nil && rsp.StatusCode == http.StatusOK {
		t.Error("with no capture, the audio path opened a session")
	}
	_, sess, err := tr.Dial(ctx, srv.URL("127.0.0.1", "/echo"), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer sess.CloseWithError(0, "") //nolint:errcheck // teardown
	str, err := sess.OpenStreamSync(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := str.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	got := make([]byte, 5)
	if _, err := io.ReadFull(str, got); err != nil || string(got) != "hello" {
		t.Fatalf("the handler answered %q, %v", got, err)
	}
}
