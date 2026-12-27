package attractor

import "strings"

// ReceiverNameChars and ReceiverStatusChars are how long the lines under the
// receiver's monitor are: each half has two for a name and two for how it does.
const (
	ReceiverNameChars   = 18
	ReceiverStatusChars = 36
)

// DisplayLines is s on two lines of a character display, chars long each: broken
// at a space where there is one, the rest cut off.
func DisplayLines(s string, chars int) (first, second string) {
	r := []rune(displayText(s))
	if len(r) <= chars {
		return string(r), ""
	}
	at := chars
	for i := chars; i > 0; i-- {
		if r[i] == ' ' {
			at = i
			break
		}
	}
	rest := []rune(strings.TrimSpace(string(r[at:])))
	return string(r[:at]), strings.TrimSpace(string(rest[:min(len(rest), chars)]))
}
