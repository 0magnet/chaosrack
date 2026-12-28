package scanimate

import (
	"math"
	"strings"

	"github.com/0magnet/chaosrack/pkg/segfont"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// Artwork is a text as white letters on black, which the Scanimate's artwork was: a
// line for each word up to SectionsMax, so that each can be a section.
type Artwork struct {
	text  string
	frame *videoin.Frame
}

const (
	artworkWide, artworkHigh = 320, 240
	// artworkRoom is the part of the picture that the text fills.
	artworkRoom = 0.92
	// letterStep is from one letter to the next where a letter is 2 wide and 3 high,
	// letterHalf half the width of a stroke, and letterTall how many times as high
	// as that a letter may be to fill the picture.
	letterStep = 3.0
	letterHalf = 0.31
	letterTall = 2.2
	// wordRoom is the part of its share of the height that a line of letters takes.
	wordRoom = 0.78
)

// Frame is text as a picture, the one made last when the text is the same.
func (a *Artwork) Frame(text string) *videoin.Frame {
	if a.frame != nil && text == a.text {
		return a.frame
	}
	seq := uint64(1)
	if a.frame != nil {
		seq = a.frame.Seq + 1
	}
	a.text = text
	a.frame = &videoin.Frame{W: artworkWide, H: artworkHigh, Pix: make([]byte, 4*artworkWide*artworkHigh), Seq: seq}
	for i := 3; i < len(a.frame.Pix); i += 4 {
		a.frame.Pix[i] = 255
	}
	words := strings.Fields(strings.ToUpper(text))
	if len(words) > SectionsMax {
		words = append(words[:SectionsMax-1], strings.Join(words[SectionsMax-1:], " "))
	}
	share := artworkRoom * artworkHigh / float64(max(len(words), 1))
	for i, word := range words {
		letters := []rune(word)
		wide := float64(len(letters)-1)*letterStep + 2 + 2*letterHalf
		sx := min(artworkRoom*artworkWide/wide, share*wordRoom/(3+2*letterHalf))
		sy := min(share*wordRoom/(3+2*letterHalf), sx*letterTall)
		left := (artworkWide - (wide-2*letterHalf)*sx) / 2
		base := artworkHigh*(1-artworkRoom)/2 + share*(float64(i)+0.5) + 1.5*sy
		for k, letter := range letters {
			strokes, known := segfont.Segments(letter)
			if !known {
				strokes, _ = segfont.Segments('?')
			}
			for _, e := range strokes {
				x := left + float64(k)*letterStep*sx
				a.stroke(x+e[0]*sx, base-e[1]*sy, x+e[2]*sx, base-e[3]*sy, letterHalf*math.Sqrt(sx*sy))
			}
		}
	}
	return a.frame
}

// stroke draws a round-ended line of half width half, its edges smooth.
func (a *Artwork) stroke(ax, ay, bx, by, half float64) {
	dx, dy := bx-ax, by-ay
	long := max(dx*dx+dy*dy, 1e-9)
	for y := max(int(min(ay, by)-half-1), 0); y <= min(int(max(ay, by)+half+1), artworkHigh-1); y++ {
		for x := max(int(min(ax, bx)-half-1), 0); x <= min(int(max(ax, bx)+half+1), artworkWide-1); x++ {
			px, py := float64(x)+0.5-ax, float64(y)+0.5-ay
			t := min(max((px*dx+py*dy)/long, 0), 1)
			lit := byte(255 * min(max(half+0.5-math.Hypot(px-t*dx, py-t*dy), 0), 1))
			o := 4 * (y*artworkWide + x)
			if lit > a.frame.Pix[o] {
				a.frame.Pix[o], a.frame.Pix[o+1], a.frame.Pix[o+2] = lit, lit, lit
			}
		}
	}
}
