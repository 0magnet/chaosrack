// Package songdeck is the Radio's FILE band apart from what plays it: which
// files are songs, the order they stand in on the dial, which one comes after
// another, and the knob that seeks in the one playing.
package songdeck

import (
	"cmp"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// SongsMost is the most songs the band holds.
const SongsMost = 10000

// songTypes are the files taken for songs, by their endings, and the types they
// are served as.
var songTypes = map[string]string{
	".aac":  "audio/aac",
	".aif":  "audio/aiff",
	".aiff": "audio/aiff",
	".flac": "audio/flac",
	".m4a":  "audio/mp4",
	".m4b":  "audio/mp4",
	".mka":  "audio/x-matroska",
	".mp3":  "audio/mpeg",
	".oga":  "audio/ogg",
	".ogg":  "audio/ogg",
	".opus": "audio/ogg",
	".wav":  "audio/wav",
	".weba": "audio/webm",
	".wma":  "audio/x-ms-wma",
}

// Type is the media type the song name is served as, "" for a file that is not
// a song.
func Type(name string) string { return songTypes[strings.ToLower(path.Ext(name))] }

// Song reports whether a file is a song: by its name, or by the type a browser
// gives it, where the name says nothing. MIDI files are the Player's.
func Song(name, mediaType string) bool {
	if Type(name) != "" {
		return true
	}
	return strings.HasPrefix(mediaType, "audio/") && !strings.Contains(mediaType, "mid")
}

// Title is a song's name on the dial: its file's, without the folders and the
// ending.
func Title(name string) string {
	base := path.Base(name)
	if t := strings.TrimSuffix(base, path.Ext(base)); t != "" {
		return t
	}
	return base
}

// Sort puts songs in the order of the dial, by nameOf's paths: folder by folder
// and by name, with a number in one read as a number.
func Sort[S any](songs []S, nameOf func(S) string) {
	slices.SortStableFunc(songs, func(a, b S) int { return nameCompare(nameOf(a), nameOf(b)) })
}

// nameCompare orders two paths, with 2 before 10 and no regard to case. A
// folder's end sorts before any letter, so its songs stay together.
func nameCompare(a, b string) int {
	fold := func(s string) []rune { return []rune(strings.ReplaceAll(strings.ToLower(s), "/", "\x00")) }
	x, y := fold(a), fold(b)
	for len(x) > 0 && len(y) > 0 {
		if unicode.IsDigit(x[0]) && unicode.IsDigit(y[0]) {
			var m, n []rune
			m, x = numberCut(x)
			n, y = numberCut(y)
			if c := cmp.Or(cmp.Compare(len(m), len(n)), slices.Compare(m, n)); c != 0 {
				return c
			}
			continue
		}
		if x[0] != y[0] {
			return cmp.Compare(x[0], y[0])
		}
		x, y = x[1:], y[1:]
	}
	return cmp.Compare(len(x), len(y))
}

// numberCut is the number r starts with, without its leading zeros, and the rest.
func numberCut(r []rune) (number, rest []rune) {
	n := 0
	for n < len(r) && unicode.IsDigit(r[n]) {
		n++
	}
	number, rest = r[:n], r[n:]
	for len(number) > 1 && number[0] == '0' {
		number = number[1:]
	}
	return number, rest
}

// After is the song by along from song at of count, and not ok past either end.
func After(at, count, by int) (next int, ok bool) {
	next = at + by
	return next, next >= 0 && next < count
}

// Clock is a time in a song as the displays write it, minutes and seconds.
func Clock(seconds float64) string {
	if !(seconds > 0) || seconds > 360000 { // a stream's length is infinite, an unread one's not a number
		return "0:00"
	}
	s := int(seconds)
	return strconv.Itoa(s/60) + ":" + strconv.Itoa(s%60/10) + strconv.Itoa(s%10)
}

// Share is how far at is through a song length seconds long, in percent.
func Share(at, length float64) float64 {
	if !(length > 0) || !(at > 0) {
		return 0
	}
	return min(100*at/length, 100)
}

// How long the position knob rests before the song goes there, and how long it
// is left alone after that, in milliseconds.
const (
	SeekRest  = 150
	SeekQuiet = 400
)

// SeekHand is the hand on the position knob. The song moves only once the knob
// rests, and the knob follows the song only while no hand is on it.
type SeekHand struct {
	share   float64
	turned  float64
	waiting bool
	touched bool
}

// Turn is the knob turned to share percent at now, in milliseconds.
func (h *SeekHand) Turn(share, now float64) {
	h.share, h.turned, h.waiting, h.touched = share, now, true, true
}

// Rested is where the song is to go, once, when the knob has rested by now.
func (h *SeekHand) Rested(now float64) (share float64, ok bool) {
	if !h.waiting || now-h.turned < SeekRest {
		return 0, false
	}
	h.waiting = false
	return h.share, true
}

// On reports whether the hand is on the knob at now.
func (h *SeekHand) On(now float64) bool {
	return h.waiting || h.touched && now-h.turned < SeekQuiet
}
