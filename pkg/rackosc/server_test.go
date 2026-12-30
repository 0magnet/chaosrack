package rackosc

import (
	"context"
	"errors"
	"fmt"
	"net"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// testRack is a rack of three controls: a dial, a switch and the model.
type testRack struct {
	mu   sync.Mutex
	ctls []racktui.Control
}

func newTestRack() *testRack {
	return &testRack{ctls: []racktui.Control{
		{ControlInfo: controlspec.ControlInfo{ID: "zoom", Label: "Zoom", Min: -95, Max: 95, Step: 0.25, Module: "view"}, Value: "0"},
		{ControlInfo: controlspec.ControlInfo{ID: "auto-rotate", Label: "Auto", IsSwitch: true, Module: "view"}, Value: "0"},
		{ControlInfo: controlspec.ControlInfo{ID: "bay-1-sel-all", Label: "Model", IsSelect: true, Module: "models"}, Value: "lorenz", Options: []string{"lorenz", "rossler", "aizawa"}},
	}}
}

func (r *testRack) Controls() ([]racktui.Control, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]racktui.Control(nil), r.ctls...), nil
}

func (r *testRack) Set(id, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for i := range r.ctls {
		if r.ctls[i].ID == id {
			r.ctls[i].Value = value
			return nil
		}
	}
	return errors.New("no control " + id)
}

func (r *testRack) ModelControl() string { return "bay-1-sel-all" }

func (r *testRack) Measures() map[string]float64 {
	return map[string]float64{"sound/level": 0.5, "camera/x": 0.25}
}

func (r *testRack) value(id string) string {
	ctls, _ := r.Controls() //nolint:errcheck // never fails
	for _, c := range ctls {
		if c.ID == id {
			return c.Value
		}
	}
	return ""
}

func TestAnswerMatchesAddresses(t *testing.T) {
	r := newTestRack()
	s := &Server{rack: r, followers: map[string]*net.UDPAddr{}, asked: map[string]bool{}}
	for _, tc := range []struct {
		m       Message
		id, val string
	}{
		{Message{"/chaosrack/zoom", []any{float32(12.5)}}, "zoom", "12.5"},
		{Message{"/chaosrack/zoom/norm", []any{float32(0.5)}}, "zoom", "0"},
		{Message{"/chaosrack/zoom/norm", []any{float32(0.3)}}, "zoom", "-38"},
		{Message{"/chaosrack/zoom/next", nil}, "zoom", "-37.75"},
		{Message{"/chaosrack/zoom/prev", nil}, "zoom", "-38"},
		{Message{"/chaosrack/zoom", []any{"7"}}, "zoom", "7"},
		{Message{"/chaosrack/auto-rotate/toggle", nil}, "auto-rotate", "1"},
		{Message{"/chaosrack/auto-rotate", []any{false}}, "auto-rotate", "0"},
		{Message{"/chaosrack/auto-rotate", []any{float32(1)}}, "auto-rotate", "1"},
		{Message{"/chaosrack/model", []any{"aizawa"}}, "bay-1-sel-all", "aizawa"},
		{Message{"/chaosrack/model", []any{int32(1)}}, "bay-1-sel-all", "rossler"}, // the catalog's order
		{Message{"/chaosrack/model/next", nil}, "bay-1-sel-all", "aizawa"},
		{Message{"/chaosrack/bay-1-sel-all/norm", []any{float32(0)}}, "bay-1-sel-all", "lorenz"},
	} {
		if out := s.Answer(tc.m, nil); len(out) != 0 {
			t.Errorf("%s %v answered %v", tc.m.Address, tc.m.Args, out)
		}
		if got := r.value(tc.id); got != tc.val {
			t.Errorf("%s %v: %s is %q, want %q", tc.m.Address, tc.m.Args, tc.id, got, tc.val)
		}
	}
	if out := s.Answer(Message{Address: "/chaosrack/zoom"}, nil); len(out) != 1 || out[0].Address != "/chaosrack/zoom" || out[0].Args[0] != "7" {
		t.Errorf("a query answered %v", out)
	}
	if out := s.Answer(Message{Address: "/chaosrack/get", Args: []any{"model"}}, nil); len(out) != 1 || out[0].Args[0] != "lorenz" {
		t.Errorf("get model answered %v", out)
	}
	for _, addr := range []string{"/chaosrack/nope", "/other/zoom", "/chaosrack/"} {
		if out := s.Answer(Message{Address: addr, Args: []any{int32(1)}}, nil); len(out) != 1 || out[0].Address != "/chaosrack/error" {
			t.Errorf("%s answered %v, want an error", addr, out)
		}
	}
	if out := s.Answer(Message{Address: "/chaosrack/list"}, nil); len(out) != 4 || out[3].Address != "/chaosrack/list/end" || out[3].Args[0] != int32(3) {
		t.Errorf("list answered %v", out)
	}
	if out := s.Answer(Message{Address: "/chaosrack/list", Args: []any{"zo"}}, nil); len(out) != 2 || out[0].Args[0] != "zoom" || out[0].Args[2] != "dial" {
		t.Errorf("list zo answered %v", out)
	}
	if out := s.Answer(Message{Address: "/chaosrack/models"}, nil); len(out) != 1 || len(out[0].Args) != 3 {
		t.Errorf("models answered %v", out)
	}
	if out := s.Answer(Message{Address: "/chaosrack/measures"}, nil); len(out) != 2 || out[0].Address != "/chaosrack/camera/x" {
		t.Errorf("measures answered %v", out)
	}
}

func TestListenAddrIsLoopbackUnlessNamed(t *testing.T) {
	for in, want := range map[string]string{"9000": "127.0.0.1:9000", ":9000": "127.0.0.1:9000", "0.0.0.0:9000": "0.0.0.0:9000"} {
		if got := ListenAddr(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}

// oscClient is a UDP socket that talks to a server and reads its answers.
type oscClient struct {
	t    *testing.T
	conn *net.UDPConn
}

func dialServer(t *testing.T, s *Server) *oscClient {
	conn, err := net.DialUDP("udp", nil, s.Addr().(*net.UDPAddr))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() }) //nolint:errcheck,gosec // test cleanup
	return &oscClient{t: t, conn: conn}
}

func (c *oscClient) send(m Message) {
	b, err := m.Encode()
	if err != nil {
		c.t.Fatal(err)
	}
	if _, err := c.conn.Write(b); err != nil {
		c.t.Fatal(err)
	}
}

func (c *oscClient) read() Message {
	buf := make([]byte, 65536)
	_ = c.conn.SetReadDeadline(time.Now().Add(3 * time.Second)) //nolint:errcheck // a read without one fails the test anyway
	n, err := c.conn.Read(buf)
	if err != nil {
		c.t.Fatal(err)
	}
	ms, err := Decode(buf[:n])
	if err != nil || len(ms) != 1 {
		c.t.Fatalf("%v %v", ms, err)
	}
	return ms[0]
}

func serve(t *testing.T, r Rack) *Server {
	s, err := Listen("127.0.0.1:0", r)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Serve(ctx) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	return s
}

func TestSetAKnobOverUDP(t *testing.T) {
	r := newTestRack()
	c := dialServer(t, serve(t, r))
	c.send(Message{Address: "/chaosrack/zoom", Args: []any{float32(3.5)}})
	c.send(Message{Address: "/chaosrack/zoom"})
	if m := c.read(); m.Address != "/chaosrack/zoom" || m.Args[0] != "3.5" {
		t.Errorf("the knob reads %v", m)
	}
	c.send(Message{Address: "/chaosrack/follow"})
	if m := c.read(); m.Address != "/chaosrack/camera/x" || m.Args[0] != float32(0.25) {
		t.Errorf("a follower was sent %v", m)
	}
}

// The same over the rack itself: a knob turned by its id, and the model
// chosen by its name.
func TestSetTheRackOverUDP(t *testing.T) {
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	c := dialServer(t, serve(t, r))
	c.send(Message{Address: "/chaosrack/camera-zoom/norm", Args: []any{float32(1)}})
	c.send(Message{Address: "/chaosrack/model", Args: []any{"aizawa"}})
	c.send(Message{Address: "/chaosrack/camera-zoom"})
	if m := c.read(); m.Args[0] != "95" {
		t.Errorf("camera-zoom reads %v", m)
	}
	c.send(Message{Address: "/chaosrack/model"})
	if m := c.read(); m.Args[0] != "aizawa" {
		t.Errorf("the model reads %v", m)
	}
	c.send(Message{Address: "/chaosrack/measures"})
	if m := c.read(); m.Address != "/chaosrack/camera/brightness" {
		t.Errorf("the first measure is %v", m)
	}
}

// Every model of the catalog is listed and chosen, a Sprott system the
// model bay's selector does not hold among them.
func TestEveryModelOverUDP(t *testing.T) {
	r, err := rackhost.New()
	if err != nil {
		t.Fatal(err)
	}
	c := dialServer(t, serve(t, r))
	c.send(Message{Address: "/chaosrack/models"})
	m := c.read()
	var names []string
	for _, a := range m.Args {
		names = append(names, fmt.Sprint(a))
	}
	if want := attractor.CatalogKeys(); !slices.Equal(names, want) {
		t.Fatalf("models lists %d models, want the catalog's %d: %v", len(names), len(want), names)
	}
	for _, model := range []string{"sprottq", "lissajou", "sprotta"} {
		c.send(Message{Address: "/chaosrack/model", Args: []any{model}})
		c.send(Message{Address: "/chaosrack/model"})
		if m := c.read(); m.Args[0] != model {
			t.Errorf("chose %s, and the model reads %v", model, m)
		}
	}
}
