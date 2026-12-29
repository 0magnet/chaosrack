//go:build !js

package stationplay

import (
	"io"
	"strings"
	"unicode/utf8"
)

// titled is a SHOUTcast stream, which has its titles between stretches of every
// bytes of sound: a byte that counts sixteens, and that much of text. Read gives
// the sound alone.
type titled struct {
	from  io.Reader
	every int
	left  int // of the stretch
	told  func(title string)
}

func (t *titled) Read(p []byte) (int, error) {
	if t.left == 0 {
		if err := t.titleRead(); err != nil {
			return 0, err
		}
		t.left = t.every
	}
	n, err := t.from.Read(p[:min(len(p), t.left)])
	t.left -= n
	return n, err
}

func (t *titled) titleRead() error {
	var size [1]byte
	if _, err := io.ReadFull(t.from, size[:]); err != nil {
		return err
	}
	if size[0] == 0 {
		return nil // as it was
	}
	text := make([]byte, 16*int(size[0]))
	if _, err := io.ReadFull(t.from, text); err != nil {
		return err
	}
	if title, ok := icyTitle(text); ok {
		t.told(title)
	}
	return nil
}

// icyTitle is the title in the text of a SHOUTcast stream, which is in UTF-8 or as
// old servers have it in Latin-1.
func icyTitle(text []byte) (string, bool) {
	s := strings.TrimRight(string(text), "\x00")
	if !utf8.ValidString(s) {
		wide := make([]rune, len(s))
		for i := range len(s) {
			wide[i] = rune(s[i])
		}
		s = string(wide)
	}
	_, s, ok := strings.Cut(s, "StreamTitle='")
	if !ok {
		return "", false
	}
	if i := strings.Index(s, "';"); i >= 0 {
		s = s[:i]
	}
	s = strings.Join(strings.Fields(strings.TrimSuffix(s, "'")), " ")
	if strings.Trim(s, " -") == "" {
		s = ""
	}
	return s, true
}
