//go:build !js

package uitool

// Subcommand turns: the page and the Gio window on the same settings, and the
// picture each makes of them.
//
//	chaosrack uitool turns --serve ./chaosrack-gio --turns-file turns.tsv --turns-out DIR
//
// A line of the file is a name and the settings of one picture, id=value, with
// tabs between; @id shows the panel around that control too. What a line does
// not name goes back to what the rack opened with. DIR gets a picture a line,
// the page over the window, and turns.tsv with how far apart they are.

import (
	"bufio"
	"cmp"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

var (
	turnsFile = fs.String("turns-file", "", "turns: the settings to compare, a line a picture")
	turnsOut  = fs.String("turns-out", "turns", "turns: the folder the pictures and turns.tsv go to")
	turnsWait = fs.Duration("turns-wait", 1200*time.Millisecond, "turns: how long both have for a line's settings")
)

// turnsSceneRows are the rows of the window over the panel, which show the model.
const turnsSceneRows = 490

// turnsNote is how far the note reaches, from the top left, in which the window says it has
// no sound server.
var turnsNote = image.Pt(432, 48)

// turnsLook is a picture as turns compares it: means over small tiles, so that
// a line a pixel off is no difference.
type turnsLook struct {
	tiles []float64 // red, green and blue of each
	lit   float64   // the share of pixels that are not dark
}

func turnsLookOf(img *image.RGBA) (l turnsLook) {
	const tile = 24
	b := img.Bounds()
	lit := 0
	for y := b.Min.Y; y+tile <= b.Max.Y; y += tile {
		for x := b.Min.X; x+tile <= b.Max.X; x += tile {
			if x < turnsNote.X && y < turnsNote.Y {
				continue
			}
			var sum [3]int
			for j := range tile {
				p := img.Pix[img.PixOffset(x, y+j):]
				for i := range tile {
					r, g, u := int(p[4*i]), int(p[4*i+1]), int(p[4*i+2])
					sum[0], sum[1], sum[2] = sum[0]+r, sum[1]+g, sum[2]+u
					if r+g+u > 90 {
						lit++
					}
				}
			}
			for _, s := range sum {
				l.tiles = append(l.tiles, float64(s)/(tile*tile))
			}
		}
	}
	l.lit = float64(lit) / float64(b.Dx()*b.Dy())
	return l
}

// apart is the mean difference of the tiles that are lit in either, 0 to 255.
func (l turnsLook) apart(o turnsLook) float64 {
	sum, n := 0.0, 0
	for i := 0; i+2 < len(l.tiles) && i+2 < len(o.tiles); i += 3 {
		a, b := l.tiles[i:i+3], o.tiles[i:i+3]
		if a[0]+a[1]+a[2]+b[0]+b[1]+b[2] < 6 {
			continue
		}
		n++
		sum += (math.Abs(a[0]-b[0]) + math.Abs(a[1]-b[1]) + math.Abs(a[2]-b[2])) / 3
	}
	return sum / float64(max(n, 1))
}

func turnsShot(g handRig, r image.Rectangle) (*image.RGBA, error) {
	img, err := g.screen()
	if err != nil {
		return nil, err
	}
	out := image.NewRGBA(image.Rect(0, 0, r.Dx(), r.Dy()))
	draw.Draw(out, out.Rect, img, r.Min, draw.Src)
	return out, nil
}

// halved is img at half its size, each pixel the mean of four.
func halved(img *image.RGBA) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, img.Rect.Dx()/2, img.Rect.Dy()/2))
	for y := range out.Rect.Dy() {
		for x := range out.Rect.Dx() {
			a, b, o := img.PixOffset(2*x, 2*y), img.PixOffset(2*x, 2*y+1), out.PixOffset(x, y)
			for c := range 4 {
				out.Pix[o+c] = uint8((int(img.Pix[a+c]) + int(img.Pix[a+4+c]) + int(img.Pix[b+c]) + int(img.Pix[b+4+c])) / 4) //nolint:gosec // a mean of bytes
			}
		}
	}
	return out
}

func runTurns() {
	text, err := os.ReadFile(*turnsFile)
	if err != nil {
		fail("turns: %v", err)
	}
	if err := os.MkdirAll(*turnsOut, 0o750); err != nil {
		fail("turns: %v", err)
	}
	page, err := handPageOpen()
	if err != nil {
		fail("turns: the page: %v", err)
	}
	window, err := handNativeOpen(cmp.Or(*parityNative, *serveBin))
	if err != nil {
		fail("turns: the window: %v", err)
	}
	rigs := []handRig{page, window}
	for _, g := range rigs {
		g.set("sect-sw", "0") // hands has it on
	}
	time.Sleep(2 * time.Second)
	opened := make([]map[string]string, len(rigs))
	for i, g := range rigs {
		if opened[i], err = g.values(); err != nil {
			fail("turns: %v", err)
		}
	}
	report, err := os.Create(filepath.Join(*turnsOut, "turns.tsv")) //nolint:gosec // the folder the caller names
	if err != nil {
		fail("turns: %v", err)
	}
	unsafe := regexp.MustCompile(`[^A-Za-z0-9=._-]+`)
	var turned []string
	lines := bufio.NewScanner(strings.NewReader(string(text)))
	for lines.Scan() {
		parts := strings.Split(lines.Text(), "\t")
		if parts[0] == "" {
			continue
		}
		at := ""
		named := map[string]bool{}
		var sets []string
		for _, s := range parts[1:] {
			if id, ok := strings.CutPrefix(s, "@"); ok {
				at = id
				continue
			}
			id, _, _ := strings.Cut(s, "=")
			named[id] = true
			sets = append(sets, s)
		}
		var wg sync.WaitGroup
		shots, laters := make([]*image.RGBA, len(rigs)), make([]*image.RGBA, len(rigs))
		stands, faults := make([]string, len(rigs)), make([]error, len(rigs))
		for i, g := range rigs {
			wg.Go(func() {
				for _, id := range turned {
					if v, ok := opened[i][id]; ok && !named[id] {
						g.set(id, v)
					}
				}
				for _, s := range sets {
					if s == "wait" { // for both to have drawn, and framed, what is set so far
						time.Sleep(*turnsWait)
						continue
					}
					id, v, _ := strings.Cut(s, "=")
					g.set(id, v)
				}
				time.Sleep(*turnsWait)
				r := image.Rect(0, 0, handW, turnsSceneRows)
				if at != "" {
					if spot := (&handSpot{watch: []string{at}, box: page.pic.Ctls[at]}); spot.box[2] > 0 {
						_, faults[i] = g.place(spot)
						time.Sleep(300 * time.Millisecond)
					}
					r.Max.Y = handH
				}
				var err error
				if shots[i], err = turnsShot(g, r); err != nil {
					faults[i] = err
					return
				}
				time.Sleep(300 * time.Millisecond)
				if laters[i], err = turnsShot(g, r); err != nil {
					faults[i] = err
					return
				}
				values, err := g.values()
				faults[i] = cmp.Or(faults[i], err)
				for _, s := range sets {
					id, _, _ := strings.Cut(s, "=")
					v := values[id]
					if v == "-0" {
						v = "0"
					}
					stands[i] += id + "=" + v + " "
				}
			})
		}
		wg.Wait()
		if err := cmp.Or(faults...); err != nil {
			fmt.Fprintf(report, "%s\tfailed: %v\n", parts[0], err) //nolint:errcheck // a report
			fmt.Println(parts[0], err)
			if shots[0] == nil || shots[1] == nil {
				continue
			}
		}
		turned = turned[:0]
		for id := range named {
			turned = append(turned, id)
		}
		p, w := turnsLookOf(shots[0]), turnsLookOf(shots[1])
		same := ""
		if stands[0] != stands[1] {
			same = "page " + stands[0] + "window " + stands[1]
		}
		// Apart, how much each moves by itself, and how much of each is lit.
		row := fmt.Sprintf("%s\t%.2f\t%.2f\t%.2f\t%.4f\t%.4f\t%s", parts[0], p.apart(w), p.apart(turnsLookOf(laters[0])), w.apart(turnsLookOf(laters[1])), p.lit, w.lit, same)
		fmt.Fprintln(report, row) //nolint:errcheck // a report
		fmt.Println(row)
		a, b := halved(shots[0]), halved(shots[1])
		both := image.NewRGBA(image.Rect(0, 0, a.Rect.Dx(), 2*a.Rect.Dy()+4))
		draw.Draw(both, both.Rect, image.White, image.Point{}, draw.Src)
		draw.Draw(both, a.Rect, a, image.Point{}, draw.Src)
		draw.Draw(both, b.Rect.Add(image.Pt(0, a.Rect.Dy()+4)), b, image.Point{}, draw.Src)
		f, err := os.Create(filepath.Join(*turnsOut, unsafe.ReplaceAllString(parts[0], "_")+".jpg")) //nolint:gosec // the folder the caller names
		if err != nil {
			fail("turns: %v", err)
		}
		if err := jpeg.Encode(f, both, &jpeg.Options{Quality: 80}); err != nil {
			fail("turns: %v", err)
		}
		if err := f.Close(); err != nil {
			fail("turns: %v", err)
		}
	}
	if err := report.Close(); err != nil {
		fail("turns: %v", err)
	}
}
