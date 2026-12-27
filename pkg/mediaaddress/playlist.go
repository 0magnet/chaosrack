//go:build !js

package mediaaddress

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
)

// What keeps a playlist from being relayed.
var (
	ErrPlaylistNotHLS    = errors.New("not an HLS playlist")
	ErrPlaylistEncrypted = errors.New("an encrypted stream")
)

// playlistURI is the address in a tag (RFC 8216, 4.2).
var playlistURI = regexp.MustCompile(`([:,]\s*URI=")([^"]*)"`)

// PlaylistRelayed is the HLS playlist read at from with every address in it going
// through the relay.
func PlaylistRelayed(playlist string, from *url.URL) (string, error) {
	playlist = strings.TrimPrefix(playlist, "\ufeff")
	if !strings.HasPrefix(playlist, "#EXTM3U") || !strings.Contains(playlist, "#EXT-X-") {
		return "", ErrPlaylistNotHLS
	}
	lines := strings.Split(playlist, "\n")
	for i, line := range lines {
		line = strings.TrimSuffix(line, "\r")
		switch {
		case strings.TrimSpace(line) == "":
		case !strings.HasPrefix(line, "#"):
			line = relayedFrom(strings.TrimSpace(line), from)
		case strings.HasPrefix(line, "#EXT-X-KEY:"), strings.HasPrefix(line, "#EXT-X-SESSION-KEY:"):
			if !strings.Contains(line, "METHOD=NONE") {
				return "", ErrPlaylistEncrypted
			}
		case strings.HasPrefix(line, "#EXT-X-"):
			line = playlistURI.ReplaceAllStringFunc(line, func(found string) string {
				part := playlistURI.FindStringSubmatch(found)
				return part[1] + relayedFrom(part[2], from) + `"`
			})
		}
		lines[i] = line
	}
	return strings.Join(lines, "\n"), nil
}

// relayedFrom is the relay's address for ref, as the playlist at from means it.
// One that is no http address is one the relay refuses.
func relayedFrom(ref string, from *url.URL) string {
	at, err := from.Parse(ref)
	if err != nil {
		return Relayed("")
	}
	return Relayed(at.String())
}
