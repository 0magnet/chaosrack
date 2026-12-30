package uitool

import (
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The stills are looked at on a white page, 130 pixels wide, where a black
// square with a thin red line in it is hard to make out. So a still is drawn
// in the whole rainbow, along the axis that shows the figure's structure best,
// and in lines wide enough to be bright at that size. Both are measured.

const (
	// stillPageWidth is how wide the index of the models shows a still.
	stillPageWidth = 130
	// stillHuesLeast is how many of the twelve parts of the color circle a
	// still must show. Two colors blended into each other show five at most.
	stillHuesLeast = 6
	// stillLightLeast is how bright, of 255, the drawn part of a still is to
	// be at the page's size, and stillLitMost how much of the picture wider
	// lines may fill to get there.
	stillLightLeast, stillLitMost = 105, 0.8
	// stillLineMost is the widest line, in pixels of the still.
	stillLineMost = 5
)

// stillColorsOwn are the stills that need not show the rainbow, and why. A
// model's stand for its forms too.
var stillColorsOwn = map[string]string{
	"terminal":               "a terminal in its own colors",
	"termanim":               "a terminal in its own colors",
	"desk":                   "windows in the colors of the programs in them",
	"pong":                   "a game's screen, whose frame is at the ends of every axis",
	"xy":                     "an oscilloscope's beam, which has one color",
	"coupled":                "two runs, each in its own color",
	"mandelbrot":             "the set's outline in one color and the loop in another",
	"shader":                 "the colors its program gives it",
	"recurrence":             "black and white: whether the sound was so before",
	"rta":                    "an analyzer's screen, one color to a trace",
	"xfer":                   "an analyzer's screen, one color to a trace",
	"scanimate":              "its colorizer gives each gray a color",
	"hopalong-density":       "the color is how often a place is visited",
	"symmetricicon-density":  "the color is how often a place is visited",
	"symmetricquilt-density": "the color is how often a place is visited",
	"oscilloscope":           "a tube's beam, which has one color",
	"buddhabrot":             "the color is how often a place is visited",
	"lyapunovmap":            "the color is order or chaos",
	"knobmap":                "the color is what a flow does at a setting",
	"escape":                 "the color is how soon a place escapes",
	"mandelbulb":             "a solid colored by where its paths came nearest",
	"mandelbox":              "a solid colored by where its paths came nearest",
	"quatjulia":              "a solid colored by where its paths came nearest",
	"flame":                  "the color is which of its maps drew a place",
}

// stillLook is what a still looks like at the page's size: how many of the
// twelve parts of the color circle it shows, how evenly and in how clear areas
// it shows them, how bright what is drawn is and how much of it is drawn.
type stillLook struct {
	hues   int
	spread float64
	light  float64
	lit    float64
}

// stillLookOf measures img.
func stillLookOf(img image.Image) stillLook {
	small := stillShrunk(img, stillPageWidth)
	w, h := small.Bounds().Dx(), small.Bounds().Dy()
	const dark = 24 // under it is what JPEG leaves round a line
	angles, chromas := make([]float64, w*h), make([]float64, w*h)
	var parts [12]float64
	var l stillLook
	var lit, all, near, alike float64
	for i := range angles {
		p := small.Pix[4*i:]
		top := max(p[0], p[1], p[2])
		if top <= dark {
			continue
		}
		lit++
		l.light += float64(top)
		turn, chroma := hueOf(p[0], p[1], p[2])
		if chroma <= dark {
			continue
		}
		angles[i], chromas[i] = turn, chroma
		parts[int(turn*12)%12] += chroma
		all += chroma
		for _, j := range []int{i - 1, i - w} {
			if j >= 0 && chromas[j] > 0 && (j != i-1 || i%w > 0) {
				both := min(chroma, chromas[j])
				near += both
				alike += both * math.Max(0, math.Cos(2*math.Pi*(turn-angles[j])))
			}
		}
	}
	for _, part := range parts {
		if part == 0 {
			continue
		}
		share := part / all
		if share > 0.02 {
			l.hues++
		}
		l.spread -= share * math.Log2(share)
	}
	if near > 0 {
		l.spread *= alike / near
	}
	if lit > 0 {
		l.light /= lit
	}
	l.lit = lit / float64(w*h)
	return l
}

// hueOf is a color's place on the color circle, 0 to 1, and how far it is from
// gray, 0 to 255.
func hueOf(r8, g8, b8 uint8) (turn, chroma float64) {
	r, g, b := float64(r8), float64(g8), float64(b8)
	top := max(r, g, b)
	chroma = top - min(r, g, b)
	switch {
	case chroma == 0:
	case top == r:
		turn = math.Mod((g-b)/chroma+6, 6) / 6
	case top == g:
		turn = ((b-r)/chroma + 2) / 6
	default:
		turn = ((r-g)/chroma + 4) / 6
	}
	return turn, chroma
}

// stillShrunk is img w pixels wide, each the average of what it covers, as a
// browser shows it.
func stillShrunk(img image.Image, w int) *image.RGBA {
	b := img.Bounds()
	w = min(w, b.Dx())
	h := max(b.Dy()*w/b.Dx(), 1)
	full := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(full, full.Bounds(), img, b.Min, draw.Src)
	sums, counts := make([][3]uint32, w*h), make([]uint32, w*h)
	for y := range b.Dy() {
		for x := range b.Dx() {
			i := y*h/b.Dy()*w + x*w/b.Dx()
			c := full.Pix[full.PixOffset(x, y):]
			sums[i][0] += uint32(c[0])
			sums[i][1] += uint32(c[1])
			sums[i][2] += uint32(c[2])
			counts[i]++
		}
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	for i, n := range counts {
		for c := range 3 {
			out.Pix[4*i+c] = uint8(sums[i][c] / n) //nolint:gosec // an average of bytes
		}
		out.Pix[4*i+3] = 255
	}
	return out
}

// stillColorFault is what is wrong with the colors of the still name, nil when
// nothing is.
func stillColorFault(name string, img image.Image) error {
	model, _, _ := strings.Cut(name, "-form-")
	if stillColorsOwn[model] != "" {
		return nil
	}
	if l := stillLookOf(img); l.hues < stillHuesLeast {
		return fmt.Errorf("in too few colors: %d of the 12 parts of the color circle, at least %d wanted. "+
			"Give it a gradient source (gs) that runs across the figure, or say in stillColorsOwn why its colors are its own", l.hues, stillHuesLeast)
	}
	return nil
}

// stillBright reports whether a still is bright enough, or as bright as wider
// lines should make it.
func (l stillLook) stillBright() bool { return l.light >= stillLightLeast }

// stillWidened is the still drawn by draw in the thinnest line that is bright
// enough at the page's size, from a line least pixels wide on, and that width.
func stillWidened(least int, draw func(line int) (image.Image, error)) (image.Image, int, error) {
	img, err := draw(least)
	if err != nil {
		return nil, 0, err
	}
	line := least
	for l := stillLookOf(img); !l.stillBright() && line < stillLineMost; line++ {
		wider, err := draw(line + 1)
		if err != nil {
			return nil, 0, err
		}
		if l = stillLookOf(wider); l.lit > stillLitMost {
			break
		}
		img = wider
	}
	return img, line, nil
}

// gradientSources are the axes a rainbow can run along, as render's --walk
// names them, by their number in a link's gs.
var gradientSources = [...]string{"x", "y", "z", "trail"}

// stillRender is the coloring and the line of a still that chaosrack render
// draws with args: the source of the rainbow that shows it best, and the
// thinnest line that is bright enough.
func stillRender(args []string) (coloring colorVariation, line int, err error) {
	self, err := os.Executable()
	if err != nil {
		return coloring, 0, err
	}
	dir, err := os.MkdirTemp("", "still")
	if err != nil {
		return coloring, 0, err
	}
	defer os.RemoveAll(dir) //nolint:errcheck // a temp dir
	file := filepath.Join(dir, "still.jpg")
	draw := func(v colorVariation, line int) (image.Image, error) {
		out, err := exec.Command(self, append(args[:len(args):len(args)], //nolint:gosec // this binary, with arguments built here
			"-o", file, "--walk", v.walkStep(), "--line", strconv.Itoa(line))...).CombinedOutput()
		if err != nil {
			return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
		}
		return pictureRead(file)
	}
	best := -1.0
	for source := range gradientSources {
		v := colorVariation{gc: 4, gs: source}
		img, err := draw(v, 2)
		if err != nil {
			return coloring, 0, err
		}
		if l := stillLookOf(img); l.spread > best {
			best, coloring = l.spread, v
		}
	}
	_, line, err = stillWidened(1, func(line int) (image.Image, error) { return draw(coloring, line) })
	return coloring, line, err
}

// walkStep is v as render's --walk takes it.
func (v colorVariation) walkStep() string {
	return strconv.Itoa(v.gc) + "/" + gradientSources[v.gs]
}

// rackStillColoring is the coloring of a still the rack draws from p.
func rackStillColoring(key string, p rackPortrait) colorVariation {
	v := colorVariation{gc: 4, gs: 2}
	if strings.HasPrefix(p.link, openingLink) {
		if n, err := strconv.Atoi(attractor.ModelOf(key).Opens.Colors.Src); err == nil {
			v.gs = n
		}
	}
	v.gs = int(linkNumber(p.link, "gs", float64(v.gs)))
	if v.gs < 0 || v.gs >= len(gradientSources) {
		v.gs = 2 // a source of the sound's, which a loop without it cannot follow
	}
	return v
}

// linkNumber is link's number at field, or def where it says none.
func linkNumber(link, field string, def float64) float64 {
	for f := range strings.SplitSeq(link, "&") {
		if v, ok := strings.CutPrefix(f, field+"="); ok {
			def, _ = strconv.ParseFloat(v, 64) //nolint:errcheck // the link is this table's
		}
	}
	return def
}
