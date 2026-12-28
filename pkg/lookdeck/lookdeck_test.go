package lookdeck

import (
	"image"
	"image/color"
	"math"
	"testing"
)

type memoryStore map[string]string

func (s memoryStore) Load(key string) (string, bool) { v, ok := s[key]; return v, ok && v != "" }
func (s memoryStore) Save(key, value string)         { s[key] = value }

func evenPicture(c color.RGBA) *image.RGBA {
	m := image.NewRGBA(image.Rect(0, 0, StillWide, StillHigh))
	for i := 0; i < len(m.Pix); i += 4 {
		copy(m.Pix[i:], []uint8{c.R, c.G, c.B, 255})
	}
	return m
}

func TestAStoredPadIsThereAtTheNextVisit(t *testing.T) {
	store := memoryStore{}
	factory := []Look{{Name: "aizawa", State: "aizawa"}, {Name: "globe", State: "globe"}}
	first := Book{Factory: factory}
	first.Load(store)
	first.Keep(1, Look{Name: "lorenz", State: "lorenz&lw=3&tx=a%20b", Still: evenPicture(color.RGBA{200, 40, 40, 255})}, store)
	first.Keep(35, Look{Name: "chen", State: "chen"}, store)

	next := Book{Factory: factory}
	next.Load(store)
	got := next.Pad(1)
	if got.Name != "lorenz" || got.State != "lorenz&lw=3&tx=a%20b" || got.Still == nil {
		t.Fatalf("pad 1 came back as %q %q, still %v", got.Name, got.State, got.Still != nil)
	}
	if c := got.Still.RGBAAt(50, 50); math.Abs(float64(c.R)-200) > 6 || c.G > 60 {
		t.Errorf("its still is %v", c)
	}
	if next.Pad(35).State != "chen" || next.Pad(0).State != "aizawa" || next.Pad(2).Filled() {
		t.Error("the other pads are not as they were")
	}
	next.Clear(1, store)
	if next.Pad(1).State != "globe" {
		t.Error("a cleared pad is not what the rack came with")
	}
	again := Book{Factory: factory}
	again.Load(store)
	if again.Pad(1).State != "globe" {
		t.Error("a cleared pad came back")
	}
}

func TestTwoPadsOfABankHaveTwoNames(t *testing.T) {
	var b Book
	for pad := range 3 {
		b.Keep(pad, Look{Name: "thin butterfly", State: "x"}, nil)
	}
	b.Keep(BankPads, Look{Name: "thin butterfly", State: "x"}, nil)
	for pad, want := range map[int]string{0: "thin butte", 1: "thin but 2", 2: "thin but 3", BankPads: "thin butte"} {
		if got := b.Pad(pad).Name; got != want {
			t.Errorf("pad %d is %q, want %q", pad, got, want)
		}
	}
	b.Keep(1, Look{Name: "thin butterfly", State: "y"}, nil)
	if got := b.Pad(1).Name; got != "thin but 2" {
		t.Errorf("stored again it is %q", got)
	}
}

func TestAFrameHasItsShapeAndTheMiddleSquare(t *testing.T) {
	for _, scene := range [][2]float64{{1920, 1080}, {1920, 520}, {600, 1000}, {1000, 1000}} {
		for _, shape := range ShapeNames {
			x, y, w, h := Frame(scene[0], scene[1], shape)
			if k, ok := shapes[shape]; ok && math.Abs(w/h-k) > 1e-9 {
				t.Errorf("%s of %v is %v by %v", shape, scene, w, h)
			}
			side := min(scene[0], scene[1])
			if w < side-1e-9 || h < side-1e-9 || math.Abs(x+w/2-scene[0]/2) > 1e-9 || math.Abs(y+h/2-scene[1]/2) > 1e-9 {
				t.Errorf("%s of %v: %v by %v at %v, %v loses some of the middle square", shape, scene, w, h, x, y)
			}
		}
	}
	if x, y, w, h := Frame(1920, 1080, "16:9"); x != 0 || y != 0 || w != 1920 || h != 1080 {
		t.Errorf("16:9 of a scene of that shape is %v by %v at %v, %v", w, h, x, y)
	}
}

// The pad that is on is the only one with green in it, and the next with amber.
func TestThePadsShowWhatIsOnAndWhatComes(t *testing.T) {
	book := Book{Factory: []Look{{Name: "a", State: "a"}, {Name: "b", State: "b"}, {Name: "c", State: "c"}}}
	const wide, high = 1180, 330
	m := image.NewRGBA(image.Rect(0, 0, wide, high))
	face := Face{On: 1, Next: 2, Led: color.RGBA{255, 59, 48, 255}, LedDark: color.RGBA{23, 0, 0, 255}}
	PadsDraw(m, face, &book)
	rimOf := func(i int) color.RGBA {
		b := PadBox(i, wide, high)
		return m.RGBAAt((b.Min.X+b.Max.X)/2, b.Min.Y)
	}
	if rimOf(1) != padOn || rimOf(2) != padNext || rimOf(0) != padEdge {
		t.Errorf("the rims are %v, %v and %v", rimOf(0), rimOf(1), rimOf(2))
	}
	face.Unlit = true
	PadsDraw(m, face, &book)
	if rimOf(1) != padEdge || rimOf(2) != padEdge {
		t.Error("a pad is lit without power")
	}
	for i := range BankPads {
		b := PadBox(i, wide, high)
		if got := PadAt(float64(b.Min.X+b.Max.X)/2, float64(b.Min.Y+b.Max.Y)/2, wide, high); got != i {
			t.Errorf("the middle of pad %d is pad %d", i, got)
		}
	}
}

func TestDimmedGoesToBlack(t *testing.T) {
	px := []byte{200, 100, 50}
	Dimmed(px, 0.5)
	if px[0] != 100 || px[1] != 50 || px[2] != 25 {
		t.Errorf("half is %v", px)
	}
	Dimmed(px, 1)
	if px[0]+px[1]+px[2] != 0 {
		t.Errorf("full is %v", px)
	}
}
