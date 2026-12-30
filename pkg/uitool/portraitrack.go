//go:build !js

package uitool

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/gifenc"
	"github.com/0magnet/chaosrack/pkg/notesched"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/smf"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// rackPortraitFPS is the frames a second of the loops the rack draws.
const rackPortraitFPS = 20

// rackLinkOpen sets o as the page is set when it opens model key's link with
// these fields, and fails on a field the native rack cannot take, so a
// picture and the link on it cannot differ.
func rackLinkOpen(o *rackhost.Offline, key, link string) error {
	if err := o.SelectModel(key); err != nil {
		return err
	}
	rest := []string{key}
	for _, f := range strings.Split(link, "&") {
		k, v, ok := strings.Cut(f, "=")
		if !ok {
			continue
		}
		var err error
		switch {
		case k == "mx":
			err = rackMixerSet(o, v)
		case k == "midi":
			err = rackNotesPlay(o, v)
		default:
			rest = append(rest, f)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
	}
	_, skipped, _, err := o.LinkLoad(strings.Join(rest, "&"), true)
	if err == nil && len(skipped) > 0 {
		err = fmt.Errorf("the rack does not take %s", strings.Join(skipped, ", "))
	}
	return err
}

// rackMixerSet pins the Mixer as a link's mx key does: row.source, with
// :gain when it is not 1.
func rackMixerSet(o *rackhost.Offline, v string) error {
	for _, p := range strings.Split(v, ",") {
		pin, gain, ok := strings.Cut(p, ":")
		if !ok {
			gain = "1"
		}
		row, src, _ := strings.Cut(pin, ".")
		if err := o.Set("mix-"+row+"-"+src, gain); err != nil {
			return err
		}
	}
	return nil
}

// rackNotesPlay plays the MIDI file a link carries from the next frame on,
// as the Player does when Play is pressed.
func rackNotesPlay(o *rackhost.Offline, v string) error {
	b, err := base64.RawURLEncoding.DecodeString(v)
	if err != nil {
		return err
	}
	f, err := smf.Parse(b)
	if err != nil {
		return err
	}
	song := f.Song()
	notes := make([]notesched.Note, 0, len(song.Notes))
	for _, n := range song.Notes {
		notes = append(notes, notesched.Note{Start: n.Start, Dur: n.Dur, Channel: n.Channel, Key: n.Key, Velocity: n.Velocity})
	}
	return o.NotesPlay(notes)
}

// rackFrames draws portrait p of model key, w by h: its warm-up, then n
// frames of its loop, of which each is handed every one.
func rackFrames(key string, p *rackPortrait, w, h, n, line int, each func(i int, img *image.RGBA) (more bool)) error {
	o, err := rackhost.NewOffline(rackPortraitFPS)
	if err != nil {
		return err
	}
	o.SeedSet(1)
	o.SetBackground(color.RGBA{A: 255})
	if err := o.Set("auto-rotate", "0"); err != nil {
		return err
	}
	pose := [3]float64{}
	if strings.HasPrefix(p.link, openingLink) {
		o.OpeningSet()
		pose, _ = attractor.OpeningPose(key, portraitFlat(key, p.link))
	}
	if err := rackLinkOpen(o, key, p.link); err != nil {
		return err
	}
	if p.gpu {
		if err := portraitShader(o); err != nil {
			return err
		}
	}
	if p.back > 0 {
		if err := o.Set("camera-zoom", strconv.FormatFloat(linkNumber(p.link, "z", 0)-p.back, 'f', -1, 64)); err != nil {
			return err
		}
	}
	if line > 0 {
		if err := o.Set("line-width", strconv.Itoa(line)); err != nil {
			return err
		}
	}
	for _, f := range strings.Split(p.link, "&") {
		if v, ok := strings.CutPrefix(f, "rot="); ok {
			for i, s := range strings.SplitN(v, ",", 3) {
				d, err := strconv.ParseFloat(s, 64)
				if err != nil {
					return err
				}
				pose[i] = d * math.Pi / 180
			}
		}
	}
	warm := int(p.warm * rackPortraitFPS)
	at := 0
	typed := p.typed
	began := time.Now()
	var sound func(t float64) (l, r float64)
	if p.sound != nil {
		sound = p.sound()
	}
	for i := -warm; i < n; i++ {
		s := float64(max(i, 0)) / float64(n)
		if p.move != nil {
			for _, kv := range p.move(s) {
				if err := o.Set(kv[0], kv[1]); err != nil {
					return err
				}
			}
		}
		a := pose
		for k := range a {
			a[k] += p.turn[k] * s
			if p.rock {
				a[k] = pose[k] + p.turn[k]*math.Sin(2*math.Pi*s)
			}
		}
		o.SetPose(a)
		for len(typed) > 0 && float64(i)/rackPortraitFPS >= typed[0].at {
			o.KeysType(typed[0].text)
			typed = typed[1:]
		}
		if p.realTime {
			time.Sleep(time.Until(began.Add(time.Duration(i+warm) * time.Second / rackPortraitFPS)))
		}
		m := o.Samples(i + warm)
		var l, r []float32
		if p.sound != nil {
			l, r = make([]float32, m), make([]float32, m)
			for k := range m {
				a, b := sound(float64(at+k)/float64(o.SampleRate()) - p.warm)
				l[k], r[k] = float32(a), float32(b)
			}
		}
		at += m
		fw, fh := w, h
		if i < 0 && p.whole {
			fw, fh = w/8, h/8 // the warm-up of a display is only its sound
		}
		img, _, _, err := o.Frame(fw, fh, l, r)
		if err != nil {
			return err
		}
		if i < 0 {
			continue
		}
		out := image.NewRGBA(image.Rect(0, 0, img.W, img.H))
		for j, k := 0, 0; j+2 < len(img.Px); j, k = j+3, k+4 {
			copy(out.Pix[k:], img.Px[j:j+3])
			out.Pix[k+3] = 255
		}
		if !each(i, out) {
			break
		}
	}
	return nil
}

// renderRackPortrait draws model key's still and loop from its entry of
// rackPortraits. Each is drawn twice: once small, to find what part of the
// picture the figure takes over the whole loop, and once at the size that
// makes that part the picture, so a line is as wide in the file as on the
// page.
func renderRackPortrait(key, suffix string, p *rackPortrait) error {
	if p.realTime {
		if err := portraitHome(); err != nil {
			return err
		}
	}
	n := max(int(p.seconds*rackPortraitFPS), 1)
	aspect := p.aspect
	if aspect == 0 {
		aspect = 1
	}
	const probe = 300
	frame := image.Rectangle{}
	looped := *portWantGi && !p.stillOnly && !p.figureLoop
	stillAt := min(int(p.still*rackPortraitFPS), n-1)
	stillBox := image.Rectangle{}
	pw, ph := probe, probe
	if p.whole {
		pw = int(probe * aspect)
	}
	var err error
	if p.whole {
		frame = image.Rect(0, 0, pw, ph)
	} else {
		err = rackFrames(key, p, pw, ph, n, 0, func(i int, img *image.RGBA) bool {
			b := litBox(img)
			frame = frame.Union(b)
			if i == stillAt {
				stillBox = b
			}
			return looped || i < stillAt // a still alone need not be framed with its loop
		})
	}
	if err != nil {
		return err
	}
	if frame.Empty() {
		return fmt.Errorf("draws nothing")
	}
	// size of the drawing whose part box is out wide.
	fit := func(box image.Rectangle, out int) (w, h int, crop image.Rectangle) {
		ow, oh := out, int(float64(out)/aspect)
		if p.whole {
			return ow, oh, image.Rect(0, 0, ow, oh)
		}
		pad := max(box.Dx(), box.Dy()) / 28
		box = box.Inset(-pad)
		k := min(float64(ow)/float64(box.Dx()), float64(oh)/float64(box.Dy()))
		w, h = int(float64(pw)*k), int(float64(ph)*k)
		cx, cy := int(float64(box.Min.X+box.Max.X)/2*k), int(float64(box.Min.Y+box.Max.Y)/2*k)
		crop = image.Rect(cx-ow/2, cy-oh/2, cx-ow/2+ow, cy-oh/2+oh)
		return w, h, crop
	}
	if !p.whole && (frame.Min.X == 0 || frame.Min.Y == 0 || frame.Max.X == pw || frame.Max.Y == ph) {
		if p.back < backMost {
			further := *p
			further.back += backStep
			return renderRackPortrait(key, suffix, &further)
		}
		return fmt.Errorf("the figure leaves the picture (%v of %dx%d): zoom out in its link", frame, pw, ph)
	}
	px := *portStillP
	if aspect > 1.3 {
		px = px * 5 / 4
	}
	w, h, crop := fit(stillBox, px)
	drawn := func(wide int) (image.Image, error) {
		var pic *image.RGBA
		err := rackFrames(key, p, w, h, n, rackLine(wide, w), func(i int, img *image.RGBA) bool {
			if i == stillAt {
				pic = blackCrop(img, crop)
			}
			return i < stillAt
		})
		return pic, err
	}
	least := pageLine(p.link, crop.Dx())
	var pic image.Image
	if p.whole && fullFrame[key] || p.realTime || p.lineOwn {
		pic, err = drawn(least)
	} else {
		pic, _, err = stillWidened(least, drawn)
	}
	if err != nil {
		return err
	}
	still := filepath.Join(*portDir, key+suffix+".jpg")
	saveJPEG(still, pic, 88)
	if err := pictureFault(pic, fullFrame[key]); err != nil {
		return fmt.Errorf("the still is %w", err)
	}
	if err := stillFileFault(key+suffix, still); err != nil {
		return err
	}
	if !looped {
		return nil
	}
	if err := loopTurnFault(key, p, n); err != nil {
		return err
	}
	gp := *portGifP
	if p.loopPx > 0 {
		gp = p.loopPx
	}
	w, h, crop = fit(frame, gp)
	frames := make([]*image.RGBA, 0, n)
	if err := rackFrames(key, p, w, h, n, rackLine(pageLine(p.link, crop.Dx()), w), func(i int, img *image.RGBA) bool {
		c := blackCrop(img, crop)
		if p.caption != nil {
			c = captioned(c, p.caption(float64(i)/rackPortraitFPS+p.warm))
		}
		frames = append(frames, c)
		return true
	}); err != nil {
		return err
	}
	if err := loopFault(frames, loopLit); err != nil {
		return fmt.Errorf("the loop: %w", err)
	}
	pal := gifenc.AdaptivePalette(frames)
	memo := make(map[uint32]uint8, 4096)
	pf := make([]*image.Paletted, len(frames))
	for i, f := range frames {
		pf[i] = gifenc.Palettize(f, pal, memo)
	}
	writeGif(filepath.Join(*portDir, key+suffix+".gif"), pf)
	return nil
}

// blackCrop is r of img, black where r is outside it.
func blackCrop(img *image.RGBA, r image.Rectangle) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	for i := 3; i < len(out.Pix); i += 4 {
		out.Pix[i] = 255
	}
	in := r.Intersect(img.Bounds())
	for y := in.Min.Y; y < in.Max.Y; y++ {
		copy(out.Pix[out.PixOffset(in.Min.X-r.Min.X, y-r.Min.Y):], img.Pix[img.PixOffset(in.Min.X, y):img.PixOffset(in.Max.X-1, y)+4])
	}
	return out
}

// captionHeight is the strip a loop's caption stands in, under the picture.
const captionHeight = 22

// captioned is img with a line of text under it.
func captioned(img *image.RGBA, text string) *image.RGBA {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	out := blackCrop(img, image.Rect(0, 0, w, h+captionHeight))
	d := font.Drawer{Dst: out, Src: image.NewUniform(color.RGBA{200, 208, 220, 255}), Face: basicfont.Face7x13}
	d.Dot = fixed.P((w-d.MeasureString(text).Ceil())/2, h+captionHeight-8)
	d.DrawString(text)
	return out
}

// loopTurnFault is an error when model key's loop does nothing but turn: it
// draws the start of the loop with the pose held and looks for anything else
// that moves.
func loopTurnFault(key string, p *rackPortrait, n int) error {
	if p.turn == [3]float64{} || turnOnly[key] != "" {
		return nil
	}
	held := *p
	held.turn = [3]float64{}
	n = min(n, 40)
	frames := make([]*image.RGBA, 0, n)
	err := rackFrames(key, &held, 200, 200, n, 0, func(_ int, img *image.RGBA) bool {
		frames = append(frames, img)
		return true
	})
	if err == nil && framesMoving(frames) < 0.002 {
		err = errors.New("the loop only turns the figure: give it a move, or name it in turnOnly")
	}
	return err
}

// portraitFilesFault is what is wrong with key's still and loop as they are
// on disk, least being the least of a frame that is drawn.
func portraitFilesFault(key string, least float64) error {
	img, err := pictureRead(filepath.Join(*portDir, key+".jpg"))
	if err != nil {
		return err
	}
	if err := pictureFault(img, fullFrame[key]); err != nil {
		return fmt.Errorf("the still is %w", err)
	}
	b, err := os.ReadFile(filepath.Join(*portDir, key+".gif")) //nolint:gosec // the picture just written
	if err != nil {
		return err
	}
	g, err := gif.DecodeAll(bytes.NewReader(b))
	if err != nil {
		return err
	}
	screen := image.NewRGBA(image.Rect(0, 0, g.Config.Width, g.Config.Height))
	frames := make([]*image.RGBA, len(g.Image))
	for i, f := range g.Image {
		draw.Draw(screen, f.Bounds(), f, f.Bounds().Min, draw.Over)
		frames[i] = blackCrop(screen, screen.Bounds())
	}
	if err := loopFault(frames, least); err != nil {
		return fmt.Errorf("the loop: %w", err)
	}
	return nil
}

// backStep is one step back of the camera (rackPortrait.back), and backMost the
// furthest it goes.
const backStep, backMost = 20, 60

// pageFigure is about how many pixels a figure takes of a full-screen page,
// and pageFrame how wide a frame rackhost's lineWidth takes the page's for.
const (
	pageFigure = 700
	pageFrame  = 1000
)

// pageLine is how many pixels wide the line of a link's lw is in a picture out
// wide, against the figure as on the page.
func pageLine(link string, out int) int {
	return max(1, int(math.Round(linkNumber(link, "lw", 1)*float64(out)/pageFigure)))
}

// rackLine is the Line setting that draws a line px pixels wide in a drawing w
// wide.
func rackLine(px, w int) int {
	return min(10, int(math.Ceil(float64(px)*pageFrame/float64(w))))
}

// portraitFlat reports whether link shows model key as a drawing on a plane.
func portraitFlat(key, link string) bool {
	return attractor.OpeningFlat(key, func(id string) float64 {
		_, name, _ := strings.Cut(id, "-")
		for f := range strings.SplitSeq(link, "&") {
			if v, ok := strings.CutPrefix(f, "p."+name+"="); ok {
				n, _ := strconv.ParseFloat(v, 64) //nolint:errcheck // rackLinkOpen reports a bad link
				return n
			}
		}
		return attractor.KnobDefault(id)
	})
}
