// Package twitchchat reads a Twitch channel's chat anonymously, over Twitch's
// IRC on a WebSocket, with no account: the nick justinfan followed by digits
// is Twitch's anonymous login. It parses IRCv3 message tags, which carry the
// sender's display name, badges and any Bits cheered.
//
// It only reads. Sending, and anything that needs a login such as
// channel-point redemptions (EventSub), is left to a later package.
//
// https://dev.twitch.tv/docs/chat/irc/
package twitchchat

import (
	"errors"
	"strconv"
	"strings"
)

// Message is one IRC message.
type Message struct {
	Tags    map[string]string
	Prefix  string
	Command string
	Params  []string
}

// Parse reads one IRC line, without its CRLF. The tags are as RFC 1459 with
// IRCv3's message-tags: https://ircv3.net/specs/extensions/message-tags.
func Parse(line string) (Message, error) {
	var m Message
	line = strings.TrimRight(line, "\r\n")
	if strings.HasPrefix(line, "@") {
		tags, rest, ok := strings.Cut(line[1:], " ")
		if !ok {
			return m, errors.New("twitchchat: tags with no command")
		}
		m.Tags = tagsParse(tags)
		line = strings.TrimLeft(rest, " ")
	}
	if strings.HasPrefix(line, ":") {
		prefix, rest, ok := strings.Cut(line[1:], " ")
		if !ok {
			return m, errors.New("twitchchat: prefix with no command")
		}
		m.Prefix = prefix
		line = strings.TrimLeft(rest, " ")
	}
	for line != "" {
		if strings.HasPrefix(line, ":") {
			m.Params = append(m.Params, line[1:])
			break
		}
		word, rest, _ := strings.Cut(line, " ")
		if m.Command == "" {
			m.Command = strings.ToUpper(word)
		} else {
			m.Params = append(m.Params, word)
		}
		line = strings.TrimLeft(rest, " ")
	}
	if m.Command == "" {
		return m, errors.New("twitchchat: no command")
	}
	return m, nil
}

func tagsParse(s string) map[string]string {
	tags := map[string]string{}
	for _, kv := range strings.Split(s, ";") {
		k, v, _ := strings.Cut(kv, "=")
		if k != "" {
			tags[k] = tagUnescape(v)
		}
	}
	return tags
}

// tagUnescape undoes the escapes of a tag's value (message-tags, "Escaping
// values").
func tagUnescape(v string) string {
	if !strings.Contains(v, `\`) {
		return v
	}
	var b strings.Builder
	for i := 0; i < len(v); i++ {
		if v[i] != '\\' {
			b.WriteByte(v[i])
			continue
		}
		i++
		if i == len(v) {
			break
		}
		switch v[i] {
		case ':':
			b.WriteByte(';')
		case 's':
			b.WriteByte(' ')
		case 'r':
			b.WriteByte('\r')
		case 'n':
			b.WriteByte('\n')
		default:
			b.WriteByte(v[i])
		}
	}
	return b.String()
}

// Nick is the sender's login, from the prefix nick!user@host.
func (m Message) Nick() string {
	nick, _, _ := strings.Cut(m.Prefix, "!")
	return nick
}

// Text is the last parameter, a PRIVMSG's text.
func (m Message) Text() string {
	if len(m.Params) == 0 {
		return ""
	}
	return m.Params[len(m.Params)-1]
}

// Bits is how many Bits the message cheered, from its bits tag.
func (m Message) Bits() int {
	n, err := strconv.Atoi(m.Tags["bits"])
	if err != nil || n < 0 {
		return 0
	}
	return n
}

// Chat is one chat line as the rest of chaosrack sees it.
type Chat struct {
	User string `json:"user"`
	Name string `json:"name,omitempty"`
	Text string `json:"text"`
	Bits int    `json:"bits,omitempty"`
	Mod  bool   `json:"mod,omitempty"`
}

// Chat is m as a chat line, or false when m is not one.
func (m Message) Chat() (Chat, bool) {
	if m.Command != "PRIVMSG" || len(m.Params) < 2 {
		return Chat{}, false
	}
	c := Chat{User: m.Nick(), Text: m.Text(), Bits: m.Bits()}
	if id := m.Tags["user-id"]; id != "" {
		c.User = id
	}
	if c.User == "" {
		return Chat{}, false
	}
	c.Name = m.Tags["display-name"]
	if c.Name == "" {
		c.Name = m.Nick()
	}
	badges := m.Tags["badges"]
	c.Mod = m.Tags["mod"] == "1" || strings.Contains(badges, "broadcaster/")
	return c, true
}
