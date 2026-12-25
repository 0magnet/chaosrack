package rackosc

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/controlspec"
	"github.com/0magnet/chaosrack/pkg/rackmodel"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// Rack is the rack as OSC reaches it.
type Rack interface {
	// Controls is every control with its value now.
	Controls() ([]racktui.Control, error)
	// Set moves one control, as a hand would.
	Set(id, value string) error
	// ModelControl is the id of the control that chooses the model.
	ModelControl() string
	// Measures is what the rack hears and sees now, by name.
	Measures() map[string]float64
}

// Prefix starts every address the server answers and sends.
const Prefix = "/chaosrack"

// MeasuresEvery is how often a follower is sent the measures.
const MeasuresEvery = time.Second / 30

// Server is the rack's OSC server, on one UDP socket.
type Server struct {
	conn *net.UDPConn
	rack Rack
	mu   sync.Mutex
	// followers are sent the measures each MeasuresEvery, by address.
	followers map[string]*net.UDPAddr
	// asked are the followers that asked with /follow, dropped once nothing
	// listens there. --osc-out's stays, for a program not started yet.
	asked map[string]bool
}

// ListenAddr is where --osc listens: a bare port or :port on loopback, so
// the LAN is reached only when it is named (0.0.0.0:9000).
func ListenAddr(addr string) string {
	if _, err := strconv.Atoi(addr); err == nil {
		return "127.0.0.1:" + addr
	}
	if strings.HasPrefix(addr, ":") {
		return "127.0.0.1" + addr
	}
	return addr
}

// Listen opens the server's socket at addr (ListenAddr).
func Listen(addr string, rack Rack) (*Server, error) {
	ua, err := net.ResolveUDPAddr("udp", ListenAddr(addr))
	if err != nil {
		return nil, err
	}
	conn, err := net.ListenUDP("udp", ua)
	if err != nil {
		return nil, err
	}
	unreachableAsk(conn)
	return &Server{conn: conn, rack: rack, followers: map[string]*net.UDPAddr{}, asked: map[string]bool{}}, nil
}

// Addr is where the server listens.
func (s *Server) Addr() net.Addr { return s.conn.LocalAddr() }

// Follow sends the measures to addr, host:port, from now on.
func (s *Server) Follow(addr string) error {
	ua, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.followers[ua.String()] = ua
	delete(s.asked, ua.String())
	s.mu.Unlock()
	return nil
}

// Serve answers messages and sends the followers the measures until ctx
// ends, then closes the socket.
func (s *Server) Serve(ctx context.Context) error {
	go func() {
		<-ctx.Done()
		s.conn.Close() //nolint:errcheck,gosec // ends the read below
	}()
	go s.sendMeasures(ctx)
	buf := make([]byte, 65536)
	for {
		n, from, err := s.conn.ReadFromUDP(buf)
		if unreachableError(err) {
			continue // about something sent, not this socket
		}
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				return nil
			}
			return err
		}
		ms, err := Decode(buf[:n])
		if err != nil {
			s.send(from, Message{Address: Prefix + "/error", Args: []any{"", err.Error()}})
			continue
		}
		for _, m := range ms {
			for _, reply := range s.Answer(m, from) {
				s.send(from, reply)
			}
		}
	}
}

func (s *Server) send(to *net.UDPAddr, m Message) {
	b, err := m.Encode()
	if err != nil || to == nil {
		return
	}
	// An error an earlier message met is told here, in place of sending this one.
	if _, err := s.conn.WriteToUDP(b, to); unreachableError(err) {
		_, _ = s.conn.WriteToUDP(b, to) //nolint:errcheck // UDP: a reader that went away is not an error here
	}
}

func (s *Server) sendMeasures(ctx context.Context) {
	t := time.NewTicker(MeasuresEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		gone := unreachable(s.conn)
		s.mu.Lock()
		for _, a := range gone {
			if s.asked[a.String()] {
				delete(s.followers, a.String())
				delete(s.asked, a.String())
			}
		}
		to := make([]*net.UDPAddr, 0, len(s.followers))
		for _, a := range s.followers {
			to = append(to, a)
		}
		s.mu.Unlock()
		if len(to) == 0 {
			continue
		}
		ms := MeasureMessages(s.rack.Measures())
		for _, a := range to {
			for _, m := range ms {
				s.send(a, m)
			}
		}
	}
}

// MeasureMessages are the measures as messages, one each, by name in order:
// /chaosrack/sound/level 0.21, /chaosrack/camera/motion 0.
func MeasureMessages(measures map[string]float64) []Message {
	names := make([]string, 0, len(measures))
	for n := range measures {
		names = append(names, n)
	}
	sort.Strings(names)
	out := make([]Message, len(names))
	for i, n := range names {
		out[i] = Message{Address: Prefix + "/" + n, Args: []any{float32(measures[n])}}
	}
	return out
}

// The ops an address may end in after a control's id.
const (
	opNorm   = "norm"
	opToggle = "toggle"
	opNext   = "next"
	opPrev   = "prev"
)

// Answer carries out message m from from and is what goes back to it
// (docs/osc.md has the addresses).
func (s *Server) Answer(m Message, from *net.UDPAddr) []Message {
	out, err := s.answer(m, from)
	if err != nil {
		return []Message{{Address: Prefix + "/error", Args: []any{m.Address, err.Error()}}}
	}
	return out
}

func (s *Server) answer(m Message, from *net.UDPAddr) ([]Message, error) {
	path, ok := strings.CutPrefix(m.Address, Prefix+"/")
	if !ok || path == "" {
		return nil, fmt.Errorf("addresses start with %s/", Prefix)
	}
	switch path {
	case "list":
		return s.list(m.Args)
	case "models":
		ctls, err := s.rack.Controls()
		if err != nil {
			return nil, err
		}
		var args []any
		for _, md := range rackmodel.List(ctls, s.rack.ModelControl()) {
			args = append(args, md.Key)
		}
		return []Message{{Address: Prefix + "/models", Args: args}}, nil
	case "get":
		if len(m.Args) != 1 {
			return nil, errors.New("get takes a control's id")
		}
		id, _ := m.Args[0].(string)
		return s.answer(Message{Address: Prefix + "/" + id}, from)
	case "measures":
		return MeasureMessages(s.rack.Measures()), nil
	case "follow", "unfollow":
		if from == nil {
			return nil, nil
		}
		s.mu.Lock()
		if path == "follow" {
			s.followers[from.String()] = from
			s.asked[from.String()] = true
		} else {
			delete(s.followers, from.String())
			delete(s.asked, from.String())
		}
		s.mu.Unlock()
		return nil, nil
	}
	if out, ok, err := s.music(path, m.Args); ok {
		return out, err
	}
	id, op := path, ""
	if i := strings.LastIndexByte(path, '/'); i > 0 {
		switch path[i+1:] {
		case opNorm, opToggle, opNext, opPrev:
			id, op = path[:i], path[i+1:]
		}
	}
	address := Prefix + "/" + id
	if id == "model" {
		return s.model(address, op, m.Args)
	}
	c, err := s.control(id)
	if err != nil {
		return nil, err
	}
	if op == "" && len(m.Args) == 0 {
		return []Message{{Address: address, Args: []any{c.Value}}}, nil
	}
	v, err := settingOf(c, op, m.Args)
	if err != nil {
		return nil, err
	}
	return nil, s.rack.Set(id, v)
}

// model is /chaosrack/model, the selector of every model in the catalog,
// whichever of the rack's selectors holds it (rackmodel): its value, or a
// setting of it as any select's.
func (s *Server) model(address, op string, args []any) ([]Message, error) {
	ctls, err := s.rack.Controls()
	if err != nil {
		return nil, err
	}
	sel := s.rack.ModelControl()
	c := racktui.Control{ControlInfo: controlspec.ControlInfo{ID: "model", IsSelect: true}, Value: rackmodel.Chosen(ctls, sel)}
	for _, m := range rackmodel.List(ctls, sel) {
		c.Options = append(c.Options, m.Key)
	}
	if op == "" && len(args) == 0 {
		return []Message{{Address: address, Args: []any{c.Value}}}, nil
	}
	if len(args) == 1 && op == "" {
		if name, ok := args[0].(string); ok {
			if _, on := attractor.ModelNow(name); on != "" {
				c.Options = append(c.Options, name) // a name a model had once
			}
		}
	}
	v, err := settingOf(c, op, args)
	if err != nil {
		return nil, err
	}
	sets, err := rackmodel.Choice(ctls, sel, v)
	if err != nil {
		return nil, err
	}
	for _, st := range sets {
		if err := s.rack.Set(st.ID, st.Value); err != nil {
			return nil, err
		}
	}
	return nil, nil
}

// list is every control, or those whose id or module holds the first
// argument, as /chaosrack/control id label kind min max value, then
// /chaosrack/list/end and how many there were.
func (s *Server) list(args []any) ([]Message, error) {
	ctls, err := s.rack.Controls()
	if err != nil {
		return nil, err
	}
	filter := ""
	if len(args) > 0 {
		filter, _ = args[0].(string)
	}
	var out []Message
	for _, c := range ctls {
		if filter != "" && !strings.Contains(c.ID, filter) && !strings.Contains(c.Module, filter) {
			continue
		}
		out = append(out, Message{Address: Prefix + "/control", Args: []any{
			c.ID, c.Label, ControlKind(c), float32(c.Min), float32(c.Max), c.Value,
		}})
	}
	return append(out, Message{Address: Prefix + "/list/end", Args: []any{int32(len(out))}}), nil //nolint:gosec // a rack has a few thousand controls
}

func (s *Server) control(id string) (racktui.Control, error) {
	ctls, err := s.rack.Controls()
	if err != nil {
		return racktui.Control{}, err
	}
	for _, c := range ctls {
		if c.ID == id {
			return c, nil
		}
	}
	return racktui.Control{}, fmt.Errorf("the rack has no control %q", id)
}

// ControlKind is what a control is: select, switch, text or dial.
func ControlKind(c racktui.Control) string {
	switch {
	case c.IsSelect:
		return "select"
	case c.IsSwitch:
		return "switch"
	case c.IsText:
		return "text"
	}
	return "dial"
}

// settingOf is the value control c is to be set to by op and args.
func settingOf(c racktui.Control, op string, args []any) (string, error) {
	switch op {
	case opToggle:
		if c.Value == "0" || c.Value == "" {
			return "1", nil
		}
		return "0", nil
	case opNext, opPrev:
		step := 1
		if op == opPrev {
			step = -1
		}
		if c.IsSelect {
			if len(c.Options) == 0 {
				return "", fmt.Errorf("%s has no options", c.ID)
			}
			i := slices.Index(c.Options, c.Value)
			return c.Options[min(max(i+step, 0), len(c.Options)-1)], nil
		}
		v, err := strconv.ParseFloat(c.Value, 64)
		if err != nil {
			return "", fmt.Errorf("%s is not a number to step", c.ID)
		}
		d := c.Step
		if d == 0 {
			d = (c.Max - c.Min) / 100
		}
		return snap(c, v+float64(step)*d), nil
	}
	if len(args) == 0 {
		return "", errors.New("a value is wanted")
	}
	if op == opNorm {
		f, ok := argNumber(args[0])
		if !ok || math.IsNaN(f) {
			return "", errors.New("norm takes a number from 0 to 1")
		}
		f = min(max(f, 0), 1)
		if c.IsSelect {
			if len(c.Options) == 0 {
				return "", fmt.Errorf("%s has no options", c.ID)
			}
			return c.Options[int(math.Round(f*float64(len(c.Options)-1)))], nil
		}
		return snap(c, c.Min+f*(c.Max-c.Min)), nil
	}
	a := args[0]
	if c.IsSwitch {
		if f, ok := argNumber(a); ok {
			if f >= 0.5 {
				return "1", nil
			}
			return "0", nil
		}
	}
	if c.IsSelect {
		if text, ok := argText(a); ok && slices.Contains(c.Options, text) {
			return text, nil
		}
		// A number that is no option's text is an option's place.
		if f, ok := argNumber(a); ok && f == math.Trunc(f) && f >= 0 && int(f) < len(c.Options) {
			return c.Options[int(f)], nil
		}
	}
	text, ok := argText(a)
	if !ok {
		return "", fmt.Errorf("an argument of type %T", a)
	}
	return text, nil
}

func argNumber(a any) (float64, bool) {
	switch v := a.(type) {
	case float32:
		return float64(v), true
	case float64:
		return v, true
	case int32:
		return float64(v), true
	case int64:
		return float64(v), true
	case bool:
		if v {
			return 1, true
		}
		return 0, true
	case string:
		f, err := strconv.ParseFloat(v, 64)
		return f, err == nil
	}
	return 0, false
}

func argText(a any) (string, bool) {
	switch v := a.(type) {
	case string:
		return v, true
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32), true
	case float64:
		return number(v), true
	case int32:
		return strconv.Itoa(int(v)), true
	case int64:
		return strconv.FormatInt(v, 10), true
	case bool:
		if v {
			return "1", true
		}
		return "0", true
	}
	return "", false
}

func number(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// snap is v within c's range, on its step, written to the step's decimals so
// that a sum of steps does not come out as 0.30000000000000004.
func snap(c racktui.Control, v float64) string {
	if c.Max > c.Min {
		v = min(max(v, c.Min), c.Max)
	}
	if c.Step <= 0 {
		return number(v)
	}
	v = c.Min + math.Round((v-c.Min)/c.Step)*c.Step
	decimals := 0
	if s := number(c.Step); strings.Contains(s, ".") {
		decimals = len(s) - strings.IndexByte(s, '.') - 1
	}
	return number(math.Round(v*math.Pow10(decimals)) / math.Pow10(decimals))
}
