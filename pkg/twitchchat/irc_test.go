package twitchchat

import (
	"context"
	"net/http/httptest"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/websocket"
)

func TestParseReadsTagsPrefixAndText(t *testing.T) {
	line := `@badge-info=;badges=moderator/1;bits=250;display-name=Some\sOne;mod=1;user-id=1234 :someone!someone@someone.tmi.twitch.tv PRIVMSG #chan :!rho up now`
	m, err := Parse(line)
	if err != nil {
		t.Fatal(err)
	}
	if m.Command != "PRIVMSG" || m.Nick() != "someone" || m.Text() != "!rho up now" {
		t.Fatalf("got %+v", m)
	}
	if m.Params[0] != "#chan" {
		t.Errorf("channel %q", m.Params[0])
	}
	if m.Tags["display-name"] != "Some One" || m.Bits() != 250 || m.Tags["badge-info"] != "" {
		t.Errorf("tags %v", m.Tags)
	}
	c, ok := m.Chat()
	if !ok || c.User != "1234" || c.Name != "Some One" || c.Bits != 250 || !c.Mod {
		t.Errorf("chat %+v", c)
	}
}

func TestParseUnescapesTagValues(t *testing.T) {
	if got := tagUnescape(`a\:b\sc\\d\re\nf\`); got != "a;b c\\d\re\nf" {
		t.Errorf("got %q", got)
	}
}

func TestParseTakesPingAndRefusesNoCommand(t *testing.T) {
	m, err := Parse("PING :tmi.twitch.tv")
	if err != nil || m.Command != "PING" || m.Text() != "tmi.twitch.tv" {
		t.Errorf("got %+v, %v", m, err)
	}
	for _, bad := range []string{"", "@a=b", ":prefix"} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("%q parsed", bad)
		}
	}
	if _, ok := (Message{Command: "NOTICE", Params: []string{"#c", "x"}}).Chat(); ok {
		t.Error("a NOTICE is not chat")
	}
}

func TestBitsIgnoresWhatIsNotACount(t *testing.T) {
	for v, want := range map[string]int{"": 0, "x": 0, "-5": 0, "100": 100} {
		if got := (Message{Tags: map[string]string{"bits": v}}).Bits(); got != want {
			t.Errorf("bits=%q: %d, want %d", v, got, want)
		}
	}
}

// fakeTwitch is a chat server of its own: it records what the reader sends,
// answers JOIN and sends the lines it is given.
type fakeTwitch struct {
	mu   sync.Mutex
	sent []string
}

func (f *fakeTwitch) serve(lines []string, closeAfter bool) websocket.Handler {
	return func(ws *websocket.Conn) {
		for {
			var frame string
			if websocket.Message.Receive(ws, &frame) != nil {
				return
			}
			f.mu.Lock()
			f.sent = append(f.sent, strings.TrimSpace(frame))
			f.mu.Unlock()
			if strings.HasPrefix(frame, "JOIN") {
				break
			}
		}
		// Two lines in one frame, as Twitch sends them.
		_ = websocket.Message.Send(ws, ":justinfan1!justinfan1@justinfan1.tmi.twitch.tv JOIN #chan\r\nPING :tmi.twitch.tv\r\n") //nolint:errcheck // the test reads what arrives
		for _, l := range lines {
			_ = websocket.Message.Send(ws, l+"\r\n") //nolint:errcheck // the test reads what arrives
		}
		if closeAfter {
			return
		}
		var frame string
		for websocket.Message.Receive(ws, &frame) == nil {
			f.mu.Lock()
			f.sent = append(f.sent, strings.TrimSpace(frame))
			f.mu.Unlock()
		}
	}
}

func TestReaderJoinsAnonymouslyAndHearsChat(t *testing.T) {
	f := &fakeTwitch{}
	srv := httptest.NewServer(f.serve([]string{
		`@display-name=Ann;user-id=7 :ann!ann@ann.tmi.twitch.tv PRIVMSG #chan :hello`,
		`@bits=100;display-name=Bob;user-id=8 :bob!bob@bob.tmi.twitch.tv PRIVMSG #chan :cheer100 !rho up`,
	}, false))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	got := make(chan Chat, 4)
	go func() {
		_ = Reader{Channel: "Chan", URL: "ws" + strings.TrimPrefix(srv.URL, "http")}.Run(ctx, func(c Chat) { got <- c }) //nolint:errcheck // ends with ctx
	}()
	var heard []Chat
	for len(heard) < 2 {
		select {
		case c := <-got:
			heard = append(heard, c)
		case <-ctx.Done():
			t.Fatalf("heard %v", heard)
		}
	}
	if heard[0].Name != "Ann" || heard[1].Bits != 100 || heard[1].Text != "cheer100 !rho up" {
		t.Errorf("heard %+v", heard)
	}
	time.Sleep(100 * time.Millisecond)
	f.mu.Lock()
	defer f.mu.Unlock()
	all := strings.Join(f.sent, "\n")
	for _, want := range []string{"CAP REQ :twitch.tv/tags twitch.tv/commands", "NICK justinfan", "JOIN #chan", "PONG :tmi.twitch.tv"} {
		if !strings.Contains(all, want) {
			t.Errorf("the reader never sent %q; sent:\n%s", want, all)
		}
	}
	if strings.Contains(all, "PRIVMSG") || strings.Contains(all, "PASS oauth") {
		t.Errorf("an anonymous reader sent a message or a login:\n%s", all)
	}
}

func TestReaderConnectsAgainAfterADrop(t *testing.T) {
	f := &fakeTwitch{}
	srv := httptest.NewServer(f.serve([]string{`@user-id=9 :c!c@c PRIVMSG #chan :hi`}, true))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	got := make(chan Chat, 8)
	go func() {
		_ = Reader{Channel: "chan", URL: "ws" + strings.TrimPrefix(srv.URL, "http")}.Run(ctx, func(c Chat) { got <- c }) //nolint:errcheck // ends with ctx
	}()
	for n := range 2 {
		select {
		case <-got:
		case <-ctx.Done():
			t.Fatalf("heard %d sessions, want 2", n)
		}
	}
}

// Each dropped connection takes its pings with it, so a reader that has
// connected again all day holds one goroutine for them and not hundreds.
func TestADroppedSessionLeavesNoGoroutine(t *testing.T) {
	f := &fakeTwitch{}
	srv := httptest.NewServer(f.serve(nil, true))
	defer srv.Close()
	r := Reader{Channel: "chan", URL: "ws" + strings.TrimPrefix(srv.URL, "http")}
	before := runtime.NumGoroutine()
	for range 10 {
		if err := r.session(t.Context(), func(Chat) {}); err == nil {
			t.Fatal("a session the server closed ended with no error")
		}
	}
	left := 0
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if left = runtime.NumGoroutine() - before; left < 5 {
			return
		}
	}
	t.Errorf("%d goroutines more after 10 dropped sessions", left)
}
