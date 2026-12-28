//go:build !js

package pagelink

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/0magnet/chaosrack/pkg/mediaaddress"
)

// TracksMost is how many tracks of a list are taken.
const TracksMost = 100

// heightMost is the tallest picture chosen: a model has no more lines to show.
const heightMost = 720

// ErrNothing is a page with nothing that a browser plays.
var ErrNothing = errors.New("nothing on it that a browser plays")

// ErrOnlyHLS is a page whose only streams are HLS, for a browser that plays none.
var ErrOnlyHLS = errors.New("only HLS streams")

// Extract is what yt-dlp --dump-single-json says of a page.
type Extract struct {
	Kind    string   `json:"_type"`
	Title   string   `json:"title"`
	Page    string   `json:"webpage_url"`
	Entries []Track  `json:"entries"`
	Formats []Format `json:"formats"`
}

// Format is one form that yt-dlp found a sound or a video in.
type Format struct {
	URL       string            `json:"url"`
	Protocol  string            `json:"protocol"`
	Ext       string            `json:"ext"`
	Video     *string           `json:"vcodec"` // "none" for none, nil for unknown
	Audio     *string           `json:"acodec"`
	Height    float64           `json:"height"`
	AudioRate float64           `json:"abr"`
	Rate      float64           `json:"tbr"`
	Language  float64           `json:"language_preference"` // of several, the original has the most
	Encrypted json.RawMessage   `json:"has_drm"`
	Headers   map[string]string `json:"http_headers"`
}

// ExtractRead reads what yt-dlp printed.
func ExtractRead(printed []byte) (Extract, error) {
	var x Extract
	if err := json.Unmarshal(printed, &x); err != nil {
		return Extract{}, fmt.Errorf("what yt-dlp printed: %w", err)
	}
	return x, nil
}

// About is x as a page is told of it, address being the page's own.
func (x *Extract) About(address string) Page {
	if x.Kind != "playlist" {
		return Page{Title: x.Title, Tracks: []Track{{Title: x.Title, URL: address}}}
	}
	p := Page{Title: x.Title}
	for _, t := range x.Entries {
		if a, why := mediaaddress.Read(t.URL); why.None() && len(p.Tracks) < TracksMost {
			p.Tracks = append(p.Tracks, Track{Title: cmp.Or(t.Title, trackName(a.String()), a.Name()), URL: a.String()})
		}
	}
	return p
}

// Choice is the stream to play. Sound is the address of a second, HLS as At is, for
// a picture whose sound is apart.
type Choice struct {
	At, Sound Format
}

func codecNone(c *string) bool { return c != nil && *c == "none" }

func (f *Format) hls() bool    { return strings.HasPrefix(f.Protocol, "m3u8") }
func (f *Format) seen() bool   { return !codecNone(f.Video) }
func (f *Format) heard() bool  { return !codecNone(f.Audio) }
func (f *Format) direct() bool { return f.Protocol == "https" || f.Protocol == "http" }

// pictureKnown reports whether browsers play the picture of f: any of a file, which
// is WebM or MP4, and of HLS H.264 alone, which all that play HLS do.
func (f *Format) pictureKnown() bool {
	return f.direct() || f.Video == nil || strings.HasPrefix(*f.Video, "avc")
}

// soundKinds are the endings of files that browsers play.
var soundKinds = []string{"mp3", "m4a", "mp4", "webm", "ogg", "opus", "oga", "aac", "flac", "wav"}

func (f *Format) playable() bool {
	if _, err := url.Parse(f.URL); err != nil || f.URL == "" || string(f.Encrypted) == "true" {
		return false
	}
	return f.hls() || f.direct() && slices.Contains(soundKinds, f.Ext)
}

// Choose is the stream of kind to play in a browser that plays HLS or not.
func (x *Extract) Choose(kind string, hls bool) (Choice, error) {
	var able []Format
	skipped := false
	for i := range x.Formats {
		f := &x.Formats[i]
		switch {
		case !f.playable() || !f.seen() && !f.heard():
		case f.hls() && !hls:
			skipped = true
		default:
			able = append(able, *f)
		}
	}
	c, ok := chooseVideo(able)
	if kind == KindSound {
		c.At, ok = chooseSound(able)
		c.Sound = Format{}
	}
	switch {
	case ok:
		return c, nil
	case skipped:
		return Choice{}, ErrOnlyHLS
	}
	return Choice{}, ErrNothing
}

// better orders by reports in turn, the later of equals winning, as yt-dlp puts
// the better one last.
func better(by ...int) int { return cmp.Or(cmp.Or(by...), 1) }

func flag(on bool) int {
	if on {
		return 1
	}
	return 0
}

// chooseSound is the best sound of able: with no picture to fetch in vain, in the
// original language, a file before a stream, and then the finest.
func chooseSound(able []Format) (Format, bool) {
	var best *Format
	for i := range able {
		f := &able[i]
		if !f.heard() {
			continue
		}
		if best == nil || better(
			flag(!f.seen())-flag(!best.seen()),
			cmp.Compare(f.Language, best.Language),
			flag(f.direct())-flag(best.direct()),
			cmp.Compare(-f.pictureCost(), -best.pictureCost()),
			cmp.Compare(max(f.AudioRate, f.Rate), max(best.AudioRate, best.Rate))) > 0 {
			best = f
		}
	}
	if best == nil {
		return Format{}, false
	}
	return *best, true
}

// pictureCost is the height of a picture that would come with a sound.
func (f *Format) pictureCost() float64 {
	if !f.seen() {
		return 0
	}
	return f.Height
}

// chooseVideo is the best picture of able: with its sound if there is one, no taller
// than heightMost if it can be, and of those the tallest.
func chooseVideo(able []Format) (Choice, bool) {
	sound, apart := chooseSound(slices.DeleteFunc(slices.Clone(able), func(f Format) bool { return !f.hls() || f.seen() }))
	var best *Format
	sounds := func(f *Format) bool { return f.heard() || apart && f.hls() }
	for i := range able {
		f := &able[i]
		if !f.seen() || !f.pictureKnown() {
			continue
		}
		if best == nil || better(
			flag(sounds(f))-flag(sounds(best)),
			cmp.Compare(-max(f.Height, heightMost), -max(best.Height, heightMost)),
			cmp.Compare(f.Height, best.Height),
			flag(f.heard())-flag(best.heard()),
			flag(f.direct())-flag(best.direct())) > 0 {
			best = f
		}
	}
	if best == nil {
		return Choice{}, false
	}
	c := Choice{At: *best}
	if !best.heard() && best.hls() && apart {
		c.Sound = sound
	}
	return c, true
}

// Playlist is the HLS playlist of c's picture and its sound, going through the
// relay (RFC 8216, 4.3.4). The site's own has every form there is, which Chromium
// gives up on.
func (c *Choice) Playlist() string {
	codecs := ""
	if c.At.Video != nil {
		codecs = `,CODECS="` + strings.NewReplacer(`"`, "", "\n", "").Replace(*c.At.Video) + `,mp4a.40.2"`
	}
	return "#EXTM3U\n#EXT-X-VERSION:6\n#EXT-X-INDEPENDENT-SEGMENTS\n" +
		`#EXT-X-MEDIA:TYPE=AUDIO,GROUP-ID="sound",NAME="sound",DEFAULT=YES,AUTOSELECT=YES,URI="` + mediaaddress.Relayed(c.Sound.URL) + "\"\n" +
		fmt.Sprintf("#EXT-X-STREAM-INF:BANDWIDTH=%d%s,AUDIO=\"sound\"\n", max(int(1000*c.At.Rate), 1), codecs) +
		mediaaddress.Relayed(c.At.URL) + "\n"
}

// trackName is what the end of a track's address calls it, for a list that names
// none: SoundCloud's have but-first-this for one.
func trackName(address string) string {
	at, err := url.Parse(address)
	if err != nil || at.RawQuery != "" {
		return ""
	}
	return strings.TrimSpace(strings.NewReplacer("-", " ", "_", " ").Replace(strings.Trim(path.Base(at.Path), "/.")))
}
