//go:build !js

package stationplay

import (
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

// errProtected is a stream whose parts only its site's own player can read.
var errProtected = errors.New("a protected stream")

// variantHigh is the tallest picture taken of a stream that has several: what the
// rack shows is no larger. variantSound is the most bits a second for a sound alone.
const (
	variantHigh  = 480
	variantSound = 400_000
)

// playlistAttribute is one of a tag's attributes (RFC 8216, 4.2).
var playlistAttribute = regexp.MustCompile(`([A-Z0-9-]+)=("[^"]*"|[^,]*)`)

func attributesOf(line string) map[string]string {
	_, list, _ := strings.Cut(line, ":")
	out := map[string]string{}
	for _, m := range playlistAttribute.FindAllStringSubmatch(list, -1) {
		out[m[1]] = strings.Trim(m[2], `"`)
	}
	return out
}

// hlsPlaylist reports whether text is an HLS playlist, and not another m3u.
func hlsPlaylist(text string) bool {
	return strings.HasPrefix(text, "#EXTM3U") && strings.Contains(text, "#EXT-X-")
}

// listFirst is the first address in an m3u or a pls list read at from, or "".
func listFirst(text string, from *url.URL) string {
	pls := strings.HasPrefix(strings.ToLower(strings.TrimSpace(text)), "[playlist]")
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		if pls {
			key, value, ok := strings.Cut(line, "=")
			if !ok || !strings.HasPrefix(strings.ToLower(key), "file") {
				continue
			}
			line = strings.TrimSpace(value)
		}
		if line == "" || !pls && strings.HasPrefix(line, "#") {
			continue
		}
		if at, err := from.Parse(line); err == nil && (at.Scheme == "http" || at.Scheme == "https") {
			return at.String()
		}
	}
	return ""
}

// variant is one of the streams a master playlist has.
type variant struct {
	address     string
	bits, high  int
	soundsGroup string // the group its sound is in
}

// better reports whether v is to be taken rather than old.
func (v variant) better(old variant, picture bool) bool {
	fits := func(x variant) bool {
		if picture {
			return x.high <= variantHigh
		}
		return x.high == 0 && x.bits <= variantSound
	}
	if fits(v) != fits(old) {
		return fits(v)
	}
	if !fits(v) { // the least of what is too much
		return v.high < old.high || v.high == old.high && v.bits < old.bits
	}
	if picture && (v.high == 0) != (old.high == 0) {
		return v.high > 0 // else it may be a sound alone
	}
	return v.high > old.high || v.high == old.high && v.bits > old.bits
}

// masterTrimmed is the master playlist text read at from with one stream left in it
// and its sound: ffmpeg reads something of each stream there is. relayed makes the
// address of a playlist one that ffmpeg reads.
func masterTrimmed(text string, from *url.URL, picture bool, relayed func(string) string) string {
	var chosen *variant
	media := []string{}
	lines := strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")
	for i, line := range lines {
		switch {
		case strings.HasPrefix(line, "#EXT-X-MEDIA:"):
			media = append(media, line)
		case strings.HasPrefix(line, "#EXT-X-STREAM-INF:"):
			a := attributesOf(line)
			v := variant{soundsGroup: a["AUDIO"]}
			v.bits, _ = strconv.Atoi(a["BANDWIDTH"]) //nolint:errcheck // 0 is one that does not say
			if _, high, ok := strings.Cut(a["RESOLUTION"], "x"); ok {
				v.high, _ = strconv.Atoi(high) //nolint:errcheck // likewise
			}
			for _, next := range lines[i+1:] {
				if next = strings.TrimSpace(next); next != "" && !strings.HasPrefix(next, "#") {
					v.address = next
					break
				}
			}
			if v.address != "" && (chosen == nil || v.better(*chosen, picture)) {
				chosen = &v
			}
		}
	}
	if chosen == nil {
		return ""
	}
	out := []string{"#EXTM3U"}
	stream := "#EXT-X-STREAM-INF:BANDWIDTH=" + strconv.Itoa(max(chosen.bits, 1))
	if a := soundOf(media, chosen.soundsGroup); a != nil {
		out = append(out, `#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID="a",NAME="a",DEFAULT=YES,AUTOSELECT=YES,URI="`+relayed(addressFrom(a["URI"], from))+`"`)
		stream += `,AUDIO="a"`
	}
	return strings.Join(append(out, stream, relayed(addressFrom(chosen.address, from)), ""), "\n")
}

// soundOf is the sound of group among media that has an address of its own, the one
// meant to be heard first, or nil.
func soundOf(media []string, group string) map[string]string {
	var first map[string]string
	for _, line := range media {
		a := attributesOf(line)
		if a["TYPE"] != "AUDIO" || a["GROUP-ID"] != group || group == "" || a["URI"] == "" {
			continue
		}
		if a["DEFAULT"] == "YES" {
			return a
		}
		if first == nil {
			first = a
		}
	}
	return first
}

// playlistURI is the address in a tag.
var playlistURI = regexp.MustCompile(`URI="([^"]*)"`)

// mediaRelayed is the media playlist text read at from with the addresses of its
// parts made by part, and those of its keys by key.
func mediaRelayed(text string, from *url.URL, part, key func(string) string) (string, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r", ""), "\n")
	for i, line := range lines {
		relayed := part
		switch {
		case strings.TrimSpace(line) == "":
			continue
		case !strings.HasPrefix(line, "#"):
			lines[i] = part(addressFrom(strings.TrimSpace(line), from))
			continue
		case strings.HasPrefix(line, "#EXT-X-KEY:"), strings.HasPrefix(line, "#EXT-X-SESSION-KEY:"):
			a := attributesOf(line)
			if a["METHOD"] != "NONE" && (a["METHOD"] != "AES-128" || a["KEYFORMAT"] != "" && a["KEYFORMAT"] != "identity") {
				return "", errProtected
			}
			relayed = key
		case !strings.HasPrefix(line, "#EXT-X-MAP:"):
			if strings.Contains(line, "URI=") {
				lines[i] = "" // of no use to ffmpeg, and it would name another site
			}
			continue
		}
		lines[i] = playlistURI.ReplaceAllStringFunc(line, func(found string) string {
			return `URI="` + relayed(addressFrom(playlistURI.FindStringSubmatch(found)[1], from)) + `"`
		})
	}
	return strings.Join(lines, "\n"), nil
}

// addressFrom is ref as the playlist at from means it, "" for one that is no address.
func addressFrom(ref string, from *url.URL) string {
	at, err := from.Parse(ref)
	if err != nil {
		return ""
	}
	return at.String()
}
