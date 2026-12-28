package lookdeck

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"strconv"
	"strings"

	"image/draw"

	"github.com/0magnet/chaosrack/pkg/preset"
)

// StillWide and StillHigh are the size of a pad's still, in pixels.
const (
	StillWide = 108
	StillHigh = 96
)

// Look is what a pad holds: its name, the rack's state as a link has it, without the
// mark before it, and a small picture of it. A pad without a State is empty.
type Look struct {
	Name, State string
	Still       *image.RGBA
}

// Filled reports whether there is a look.
func (l Look) Filled() bool { return l.State != "" }

// Store is where the pads' own looks are kept from one visit to the next: a browser's
// storage, or a rack's file.
type Store interface {
	Load(key string) (string, bool)
	Save(key, value string)
}

// storeKey is where pad's look is kept, each under a key of its own.
func storeKey(pad int) string { return "chaosrack-look-" + PadName(pad) }

// PadName is what a pad is called: its bank's letter, and its number from 1.
func PadName(pad int) string {
	return "ABCDEFGH"[pad/BankPads:pad/BankPads+1] + strconv.Itoa(1+pad%BankPads)
}

// storeSep is between a look's name, its state and its still, none of which has one.
const storeSep = "\x1f"

// Book is every pad: the looks the rack came with, and over them those a hand stored.
type Book struct {
	Factory []Look
	kept    [Pads]Look
}

// Load reads the pads that were stored.
func (b *Book) Load(from Store) {
	if from == nil {
		return
	}
	for pad := range b.kept {
		if text, ok := from.Load(storeKey(pad)); ok {
			b.kept[pad] = lookDecode(text)
		}
	}
}

// Pad is what pad holds.
func (b *Book) Pad(pad int) Look {
	switch {
	case pad < 0 || pad >= Pads:
		return Look{}
	case b.kept[pad].Filled():
		return b.kept[pad]
	case pad < len(b.Factory):
		return b.Factory[pad]
	}
	return Look{}
}

// Kept reports whether pad holds a look that was stored on it.
func (b *Book) Kept(pad int) bool { return pad >= 0 && pad < Pads && b.kept[pad].Filled() }

// Keep stores l on pad, under a name that no other pad of its bank has.
func (b *Book) Keep(pad int, l Look, to Store) {
	if pad < 0 || pad >= Pads || !l.Filled() {
		return
	}
	l.Name = b.nameFree(pad, preset.CleanName(l.Name))
	b.kept[pad] = l
	if to != nil {
		to.Save(storeKey(pad), l.encode())
	}
}

// Clear has pad hold what the rack came with again, or nothing.
func (b *Book) Clear(pad int, from Store) {
	if !b.Kept(pad) {
		return
	}
	b.kept[pad] = Look{}
	if from != nil {
		from.Save(storeKey(pad), "")
	}
}

// NameMost is how many characters of a name a pad's display has.
const NameMost = 10

// nameFree is name cut to a pad's display, with a number at its end if another pad of
// the bank has that name.
func (b *Book) nameFree(pad int, name string) string {
	taken := func(name string) bool {
		first := pad / BankPads * BankPads
		for i := first; i < first+BankPads; i++ {
			if l := b.Pad(i); i != pad && l.Filled() && l.Name == name {
				return true
			}
		}
		return false
	}
	cut := func(most int) string {
		if rs := []rune(name); len(rs) > most {
			return strings.TrimSpace(string(rs[:most]))
		}
		return name
	}
	out := cut(NameMost)
	for n := 2; taken(out); n++ {
		number := " " + strconv.Itoa(n)
		out = cut(NameMost-len(number)) + number
	}
	return out
}

func (l Look) encode() string {
	still := ""
	if l.Still != nil {
		var buf bytes.Buffer
		if jpeg.Encode(&buf, l.Still, &jpeg.Options{Quality: 72}) == nil {
			still = base64.StdEncoding.EncodeToString(buf.Bytes())
		}
	}
	return l.Name + storeSep + l.State + storeSep + still
}

// lookDecode is a look as it was kept. One whose picture cannot be read has none.
func lookDecode(text string) Look {
	parts := strings.Split(text, storeSep)
	if len(parts) != 3 {
		return Look{}
	}
	l := Look{Name: preset.CleanName(parts[0]), State: parts[1]}
	if b, err := base64.StdEncoding.DecodeString(parts[2]); err == nil {
		if m, err := jpeg.Decode(bytes.NewReader(b)); err == nil {
			l.Still = stillOf(m)
		}
	}
	return l
}

// Still is a pad's picture of m: its middle, as much of it as has the pad's shape.
func Still(m image.Image) *image.RGBA { return stillOf(m) }

func stillOf(m image.Image) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, StillWide, StillHigh))
	b := m.Bounds()
	if b.Empty() {
		return out
	}
	w, h := b.Dx(), b.Dy()
	if w*StillHigh > h*StillWide {
		w = h * StillWide / StillHigh
	} else {
		h = w * StillHigh / StillWide
	}
	from := image.Rect(0, 0, max(w, 1), max(h, 1)).Add(image.Pt(b.Min.X+(b.Dx()-w)/2, b.Min.Y+(b.Dy()-h)/2))
	plain, ok := m.(*image.RGBA)
	if !ok {
		plain = image.NewRGBA(b)
		draw.Draw(plain, b, m, b.Min, draw.Src)
	}
	Scale(out, out.Rect, plain, from)
	return out
}

// Sheet is n looks' stills from one picture, side by side from the left, PadColumns to a
// row.
func Sheet(encoded []byte, n int) []*image.RGBA {
	out := make([]*image.RGBA, n)
	m, err := jpeg.Decode(bytes.NewReader(encoded))
	if err != nil {
		return out
	}
	for i := range out {
		at := image.Pt(i%PadColumns*StillWide, i/PadColumns*StillHigh)
		still := image.NewRGBA(image.Rect(0, 0, StillWide, StillHigh))
		draw.Draw(still, still.Rect, m, m.Bounds().Min.Add(at), draw.Src)
		out[i] = still
	}
	return out
}
