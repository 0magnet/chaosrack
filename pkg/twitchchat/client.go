package twitchchat

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"golang.org/x/net/websocket"
)

// URL is Twitch chat's IRC over a WebSocket.
const URL = "wss://irc-ws.chat.twitch.tv:443"

// Reader reads one channel's chat, anonymously, reconnecting when the
// connection drops or Twitch asks it to.
type Reader struct {
	Channel string
	// URL is the server, URL unless set; the tests point it at their own.
	URL string
	// Log says what the connection does, as a line of text.
	Log func(format string, args ...any)
}

// The waits between connections: the first, and the most it doubles to.
const (
	reconnectFirst = time.Second
	reconnectMost  = time.Minute
)

// pingEvery is how often the reader pings Twitch to notice a silent drop.
// Twitch pings about every five minutes itself.
const pingEvery = 2 * time.Minute

// Run reads the channel until ctx ends, handing each chat line to heard.
func (r Reader) Run(ctx context.Context, heard func(Chat)) error {
	if r.Channel == "" {
		return errors.New("twitchchat: no channel")
	}
	wait := reconnectFirst
	for {
		start := time.Now()
		err := r.session(ctx, heard)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if time.Since(start) > reconnectMost {
			wait = reconnectFirst
		}
		r.logf("twitch chat: %v; connecting again in %s", err, wait)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(wait):
		}
		wait = min(2*wait, reconnectMost)
	}
}

func (r Reader) logf(format string, args ...any) {
	if r.Log != nil {
		r.Log(format, args...)
	}
}

// channelName is the channel as IRC names it: lower case, with its #.
func (r Reader) channelName() string {
	return "#" + strings.ToLower(strings.TrimPrefix(r.Channel, "#"))
}

// AnonymousNick is a login Twitch takes with no password and no account.
func AnonymousNick() string { return fmt.Sprintf("justinfan%d", 10000+rand.IntN(89999)) } //nolint:gosec // a name, not a secret

// session is one connection, until it drops.
func (r Reader) session(ctx context.Context, heard func(Chat)) error {
	url := r.URL
	if url == "" {
		url = URL
	}
	cfg, err := websocket.NewConfig(url, "https://chaosrack.magnetosphere.net")
	if err != nil {
		return err
	}
	dctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	ws, err := cfg.DialContext(dctx)
	cancel()
	if err != nil {
		return err
	}
	defer ws.Close()                    //nolint:errcheck // on the way out
	ctx, end := context.WithCancel(ctx) // ends the pings with the session
	defer end()
	stop := context.AfterFunc(ctx, func() { _ = ws.Close() }) //nolint:errcheck // to end the read
	defer stop()

	for _, line := range []string{
		"CAP REQ :twitch.tv/tags twitch.tv/commands",
		"NICK " + AnonymousNick(),
		"JOIN " + r.channelName(),
	} {
		if err := websocket.Message.Send(ws, line+"\r\n"); err != nil {
			return err
		}
	}

	pings := time.NewTicker(pingEvery)
	defer pings.Stop()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-pings.C:
				_ = ws.SetWriteDeadline(time.Now().Add(10 * time.Second)) //nolint:errcheck // the send says
				if websocket.Message.Send(ws, "PING :tmi.twitch.tv\r\n") != nil {
					_ = ws.Close() //nolint:errcheck // to end the read
					return
				}
			}
		}
	}()

	for {
		_ = ws.SetReadDeadline(time.Now().Add(pingEvery + time.Minute)) //nolint:errcheck // the read says
		var frame string
		if err := websocket.Message.Receive(ws, &frame); err != nil {
			return err
		}
		for _, line := range strings.Split(frame, "\n") {
			if line = strings.TrimRight(line, "\r"); line == "" {
				continue
			}
			m, err := Parse(line)
			if err != nil {
				continue
			}
			switch m.Command {
			case "PING":
				if err := websocket.Message.Send(ws, "PONG :"+m.Text()+"\r\n"); err != nil {
					return err
				}
			case "RECONNECT":
				return errors.New("Twitch asked for a reconnect")
			case "JOIN":
				r.logf("twitch chat: reading %s", r.channelName())
			case "NOTICE":
				r.logf("twitch chat: notice: %s", m.Text())
			case "PRIVMSG":
				if c, ok := m.Chat(); ok {
					heard(c)
				}
			}
		}
	}
}
