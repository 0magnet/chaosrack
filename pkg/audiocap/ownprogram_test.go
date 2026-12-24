//go:build linux && !js

package audiocap

import (
	"net"
	"os"
	"strconv"
	"testing"
)

func TestTheProgramOfAConnection(t *testing.T) {
	want := programOf(strconv.Itoa(os.Getpid()))
	if want == "" {
		t.Skip("no /proc here")
	}
	udp, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close() //nolint:errcheck // a test's
	tcp, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcp.Close() //nolint:errcheck // a test's
	for _, addr := range []string{udp.LocalAddr().String(), tcp.Addr().String()} {
		if got := programAt(addr); got != want {
			t.Errorf("the program at %s is %q, want this test, %q", addr, got, want)
		}
	}
	for _, addr := range []string{"", "nothing", "127.0.0.1:0"} {
		if got := programAt(addr); got != "" {
			t.Errorf("the program at %q is %q, want none", addr, got)
		}
	}
}

func TestAnotherProgramsStreamIsNotTheListeners(t *testing.T) {
	me := strconv.Itoa(os.Getpid())
	if programOf(me) == "" {
		t.Skip("no /proc here")
	}
	for _, tt := range []struct {
		listener, process string
		want              bool
	}{
		{programOf(me), me, true},
		{"/usr/bin/another", me, false},
		{"", me, true},                 // the listener's program is not known
		{"/usr/bin/another", "", true}, // nor the stream's
	} {
		f := feedPulse{program: tt.listener}
		if got := f.mayBeOwn(tt.process); got != tt.want {
			t.Errorf("listener %q, stream of process %q: %v, want %v", tt.listener, tt.process, got, tt.want)
		}
	}
}
