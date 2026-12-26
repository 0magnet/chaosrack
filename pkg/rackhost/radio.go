package rackhost

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/radiobrowser"
)

// The Radio's dial and readouts, filled from the directory the page asks
// (pkg/attractor radio_js.go lookup): the stations of the country and area
// shown, the count on the dial, the frequency the TUNE knob is on, and the
// dial printed with a tick for each station.

// radioCountryCode and radioPage are what the page asks by default: the
// country its selector starts on, and what an https page can play.
const radioCountryCode = "US"

var radioPage = radiobrowser.Page{Secure: true, HLS: true}

// radioRetries are the waits between rounds of the mirrors, as the page's.
var radioRetries = []time.Duration{2 * time.Second, 3 * time.Second, 5 * time.Second, 8 * time.Second, 12 * time.Second}

// radioBands are the bands, as BAND has them.
var radioBands = []radiobrowser.Band{radiobrowser.BandFM, radiobrowser.BandAM, radiobrowser.BandNet, radiobrowser.BandFile}

// radioShown is what the Radio shows, and the overlay items of its dial.
type radioShown struct {
	band     radiobrowser.Band
	stations []radiobrowser.Station
	dial     []*rackpic.Item
	sig      string
	// filing is whether the dial has songs (songs.go), and showing whether the
	// rack is turning the Radio's own controls to where the song is.
	filing, showing bool
	// told is what the status line says until toldUntil (radioTell).
	told      string
	toldUntil time.Time
	// shown and needle are what the readouts and the dial were last drawn from.
	shown, needle string
}

// RadioLookup asks the directory for the stations the page would show and
// puts them on the Radio's dial and readouts, as the page does once it has
// loaded. The front ends call it; New does not, so a rack can run offline.
func (r *Rack) RadioLookup(ctx context.Context) error {
	q := radiobrowser.Query{CountryCode: radioCountryCode, Limit: 200}
	b, err := radioFetch(ctx, radiobrowser.SearchPath(q))
	if err != nil {
		return err
	}
	ss, err := radiobrowser.Stations(b)
	if err != nil {
		return err
	}
	found := radiobrowser.DialOrder(radiobrowser.Playable(ss, radioPage))
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.radio.filing {
		r.radioShow(found)
	}
	return nil
}

// radioFetch asks the mirrors for path in turn, round after round while
// they are busy, as the page does.
func radioFetch(ctx context.Context, path string) ([]byte, error) {
	err := fmt.Errorf("no server")
	for round := 0; round <= len(radioRetries); round++ {
		if round > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(radioRetries[round-1]):
			}
		}
		for _, s := range radiobrowser.Servers {
			var b []byte
			if b, err = radioGet(ctx, s+path); err == nil {
				return b, nil
			}
		}
	}
	return nil, err
}

// radioGet is the body at url.
func radioGet(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, err
	}
	if runtime.GOOS != "js" { // a browser sends its own
		req.Header.Set("User-Agent", "chaosrack")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close() //nolint:errcheck // read only
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s answered %d", url, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// radioShow puts the first band of found that has stations on the dial, as
// the page does with no station on air. Called with r.mu held.
func (r *Rack) radioShow(found []radiobrowser.Station) {
	rs := &r.radio
	rs.band = radiobrowser.BandFM
	for _, b := range []radiobrowser.Band{radiobrowser.BandFM, radiobrowser.BandAM, radiobrowser.BandNet} {
		if len(radiobrowser.DialBand(found, b)) > 0 {
			rs.band = b
			break
		}
	}
	rs.stations = radiobrowser.DialBand(found, rs.band)
	r.radioText("4.1.1 · Radio / band / reset", rs.band.String())
	r.radioBandKeys()
	r.radioCount(len(rs.stations))
	tune := ""
	if len(rs.stations) > 0 {
		s := rs.stations[0]
		if b, f := radiobrowser.Frequency(s.Name); b != radiobrowser.BandNet {
			tune = strconv.FormatFloat(f, 'f', -1, 64)
		} else {
			tune = radiobrowser.DialName(s.Name)
		}
	}
	r.radioText("4.11.2 · Radio / tune / reset", tune)
	r.radioDial(radiobrowser.DialLayout(rs.stations, radiobrowser.DialLabelGap), -1, false)
}

// radioDial prints dial d, its needle on mark at, lit while that is on air, or
// parked with at -1. Called with r.mu held.
func (r *Rack) radioDial(d radiobrowser.Dial, at int, lit bool) {
	rs := &r.radio
	rs.dial, rs.sig = nil, ""
	if i := r.itemTitled("4.2.1 · The dial"); i >= 0 {
		box := r.pic.Items[i]
		rs.dial = radioDialItems(box.X, box.Y, box.W, box.H, d)
		needle := rs.dial[len(rs.dial)-1]
		if at >= 0 && at < len(d.At) {
			needle.X += d.At[at] * box.W
		}
		if lit {
			needle.Fill = radioMix(0xff3b30, 1, radioGround)
		}
		rs.sig = fmt.Sprintf("radio%d%s %d%t", len(d.At), rs.band, at, lit)
	}
	r.placeSweptMarks()
}

// radioCount shows how many stations or songs are on the dial.
func (r *Rack) radioCount(n int) {
	if i := r.itemTitled("4.2.1 · Radio / LED readout / How many"); i >= 0 {
		it := *r.pic.Items[i]
		it.Text = fmt.Sprintf("%3d", min(n, 999))
		r.setItemAlways(i, &it)
	}
}

// radioLamp lights TUNED, or puts it out.
func (r *Rack) radioLamp(on bool) { r.lampLight(r.itemTitled("4.2.1 · Tuned"), on) }

// lampLight lights the lamp that is item i, or puts it out.
func (r *Rack) lampLight(i int, on bool) {
	if i < 0 {
		return
	}
	it := *r.pic.Items[i]
	it.Fill = radioMix(0x06140a, 1, radioGround)
	if on {
		it.Fill = radioMix(0x4fe07a, 1, radioGround)
	}
	r.setItemAlways(i, &it)
}

// radioBandKeys lights the key of the band shown, and puts the others out. A
// key's letters are the item after it.
func (r *Rack) radioBandKeys() {
	letters := map[radiobrowser.Band]int{}
	for _, b := range radioBands {
		if i := r.itemTitled("4.1.1 · " + b.String() + " — "); i >= 0 && r.pic.Items[i+1] != nil {
			letters[b] = i + 1
		}
	}
	for b, i := range letters {
		it := *r.pic.Items[i]
		it.Ink, it.TextGlow = radioMix(0x8d959c, 1, radioGround), nil
		if b == r.radio.band {
			it.Ink, it.TextGlow = radioMix(0xff3b30, 1, radioGround), radioMix(0xff2a20, 1, radioGround)
		}
		r.setItemAlways(i, &it)
	}
}

// The Radio's two dot displays, by how many characters they hold
// (panelhtml_js.go data-chars): the station's name, and how it is doing.
const (
	radioNameChars   = 26
	radioStatusChars = 40
)

// radioSay writes on the Radio's status line.
func (r *Rack) radioSay(said string) { r.radioDots(radioStatusChars, said) }

// radioDots writes text on the dot display of the dial that holds chars.
func (r *Rack) radioDots(chars int, text string) {
	for i, it := range r.pic.Items[:r.outside] {
		if it != nil && it.DotChars == chars && strings.HasPrefix(it.Title, "4.2.1 · ") {
			shown := *it
			shown.Text = attractor.DisplayText(text)
			r.setItemAlways(i, &shown)
			return
		}
	}
}

// radioText sets the setting display of the knob whose reset is titled
// reset: the dot-matrix display just left of the reset, on its line.
func (r *Rack) radioText(reset, text string) {
	ri := r.itemTitled(reset)
	if ri < 0 {
		return
	}
	at := r.pic.Items[ri]
	best := -1
	for i, it := range r.pic.Items[:r.outside] {
		if it == nil || it.FontFace != "dmd" || it.X+it.W > at.X || at.X-(it.X+it.W) > 10 || it.Y-at.Y > 6 || at.Y-it.Y > 6 {
			continue
		}
		best = i
	}
	if best < 0 {
		return
	}
	it := *r.pic.Items[best]
	it.Text = text
	r.setItemAlways(best, &it)
}

// itemTitled is the first item outside the bank whose title starts with
// prefix, or -1.
func (r *Rack) itemTitled(prefix string) int {
	for i, it := range r.pic.Items[:r.outside] {
		if it != nil && strings.HasPrefix(it.Title, prefix) {
			return i
		}
	}
	return -1
}

// The dial's printing, in the picture's pixels: panel.css .radio-span,
// .radio-band, .radio-tick, .radio-mark and .radio-needle at the catalog's
// scale, with a millimeter of 4 CSS pixels (--mm). Their opacities are mixed
// into their colors over the dial's ground.
const radioScale = 0.976

var (
	radioGround     = [3]float64{15, 18, 20}
	radioSpanGround = [3]float64{22, 26, 28}
)

// radioMix is c at opacity op over ground, as a picture color.
func radioMix(c int, op float64, ground [3]float64) *int {
	ch := [3]float64{float64(c >> 16 & 0xff), float64(c >> 8 & 0xff), float64(c & 0xff)}
	v := 0
	for k := range ch {
		v = v<<8 | int(ch[k]*op+ground[k]*(1-op)+0.5)
	}
	return &v
}

// radioDialItems prints dial d on the dial box x, y, w, h: each band's span
// and name, a tick for every station, a longer one under every figure, the
// figures, and the needle parked unlit at the left end.
func radioDialItems(x, y, w, h float64, d radiobrowser.Dial) []*rackpic.Item {
	const mm = 4 * radioScale
	px := radioScale
	top, bottom := y+px, y+h-px
	var out []*rackpic.Item
	for _, sp := range d.Spans {
		left := x + sp.From*w
		out = append(out, &rackpic.Item{X: left, Y: bottom - 11*mm, W: (sp.To - sp.From) * w, H: 11 * mm,
			Fill: radioMix(0xcfc8b6, 0.045, radioGround)})
		out = append(out, &rackpic.Item{X: left, Y: bottom - 11*mm, W: (sp.To - sp.From) * w, H: px,
			Fill: radioMix(0xcfc8b6, 0.4, radioGround)})
		unit := map[radiobrowser.Band]string{radiobrowser.BandFM: " MHz", radiobrowser.BandAM: " kHz"}[sp.Band]
		out = append(out, &rackpic.Item{X: left, Y: top + 3*mm, W: 120 * px, H: 12 * px, Text: sp.Band.String() + unit,
			Ink: radioMix(0xd9a441, 0.9, radioGround), FontFace: "chakra", FontSize: 9 * px, FontBold: 1, LetterSpacing: px})
	}
	for _, at := range d.Ticks {
		out = append(out, &rackpic.Item{X: x + at*w - px/2, Y: bottom - 5*mm, W: px, H: 5 * mm,
			Fill: radioMix(0xcfc8b6, 0.45, radioSpanGround)})
	}
	for _, f := range d.Figures {
		out = append(out, &rackpic.Item{X: x + f.At*w - px/2, Y: bottom - 10*mm, W: px, H: 10 * mm,
			Fill: radioMix(0xcfc8b6, 0.85, radioSpanGround)})
		out = append(out, &rackpic.Item{X: x + f.At*w - 30*px, Y: bottom - 12*mm - 13*px, W: 60 * px, H: 13 * px, Text: f.Text,
			Ink: radioMix(0xcfc8b6, 0.85, radioGround), FontFace: "chakra", FontSize: 10 * px, FontBold: 1, Align: "c"})
	}
	out = append(out, &rackpic.Item{X: x - px, Y: top - 2*px, W: 2 * px, H: bottom - top + 4*px,
		Fill: radioMix(0xff3b30, 0.25, radioGround)})
	return out
}
