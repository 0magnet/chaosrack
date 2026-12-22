package rackosc

import (
	"net"
	"testing"
	"time"
)

// A program that asked for the measures and quit is dropped, on an IPv4
// and on a dual stack socket, and the server answers others as before.
// --osc-out's address is kept, with nothing there yet.
func TestAFollowerThatQuitIsDropped(t *testing.T) {
	for _, listen := range []string{"127.0.0.1:0", "[::]:0"} {
		t.Run(listen, func(t *testing.T) {
			s, err := Listen(listen, newTestRack())
			if err != nil {
				t.Skip(err)
			}
			done := make(chan error, 1)
			go func() { done <- s.Serve(t.Context()) }()
			at := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: s.Addr().(*net.UDPAddr).Port}
			quitter, err := net.DialUDP("udp", nil, at)
			if err != nil {
				t.Fatal(err)
			}
			out := quitter.LocalAddr().(*net.UDPAddr).Port // for a port that is free after it
			b, err := Message{Address: "/chaosrack/follow"}.Encode()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := quitter.Write(b); err != nil {
				t.Fatal(err)
			}
			if _, err := quitter.Read(make([]byte, 1024)); err != nil {
				t.Fatalf("the follower was sent nothing: %v", err)
			}
			_ = quitter.Close() //nolint:errcheck // it quits
			count := func() int {
				s.mu.Lock()
				defer s.mu.Unlock()
				return len(s.followers)
			}
			for deadline := time.Now().Add(3 * time.Second); count() > 0 && time.Now().Before(deadline); {
				time.Sleep(20 * time.Millisecond)
			}
			if n := count(); n != 0 {
				t.Errorf("%d followers 3 s after the only one quit", n)
			}
			if err := s.Follow((&net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: out}).String()); err != nil {
				t.Fatal(err)
			}
			time.Sleep(300 * time.Millisecond)
			if count() != 1 {
				t.Error("--osc-out's address was dropped")
			}
			select {
			case err := <-done:
				t.Fatalf("the server ended: %v", err)
			default:
			}
			c, err := net.DialUDP("udp", nil, at)
			if err != nil {
				t.Fatal(err)
			}
			(&oscClient{t: t, conn: c}).send(Message{Address: "/chaosrack/zoom"})
			if m := (&oscClient{t: t, conn: c}).read(); m.Address != "/chaosrack/zoom" {
				t.Errorf("the server answered %v", m)
			}
			_ = c.Close() //nolint:errcheck // done
		})
	}
}
