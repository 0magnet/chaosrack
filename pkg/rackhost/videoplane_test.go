package rackhost

import (
	"image"
	"slices"
	"testing"

	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/rasterview"
	"github.com/0magnet/chaosrack/pkg/sceneframe"
	"github.com/0magnet/chaosrack/pkg/videoin"
)

// videoRack is a rack on the Video model with v on, or nothing for nil.
func videoRack(t *testing.T, v *videoMade, pairs ...string) *Rack {
	t.Helper()
	r := newRack(t)
	if c := &r.ctls[r.byID[r.modelControl()]]; !slices.Contains(c.Options, "video") {
		c.Options = append(slices.Clone(c.Options), "video") // a catalog from before the model
	}
	if v != nil {
		r.mu.Lock()
		r.videoIn.src = v
		r.mu.Unlock()
	}
	set(t, r, append([]string{r.modelControl(), "video"}, pairs...)...)
	return r
}

// videoSides is a w by h video, red on its left and blue on its right.
func videoSides(w, h int, seq uint64) *videoMade {
	f := &videoin.Frame{W: w, H: h, Pix: make([]byte, 4*w*h), Seq: seq}
	for i := range w * h {
		c := 0
		if i%w >= w/2 {
			c = 2
		}
		f.Pix[4*i+c], f.Pix[4*i+3] = 250, 255
	}
	return &videoMade{frame: f, closed: make(chan struct{})}
}

func scenePicture(t *testing.T, r *Rack, w, h int) *rackpic.Image {
	t.Helper()
	m, err := r.Scene(w, h, 1)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func pixelAt(m *rackpic.Image, x, y int) [3]uint8 {
	return [3]uint8(m.Px[3*(y*m.W+x) : 3*(y*m.W+x)+3])
}

// pictureBounds is where m is not the scene's background.
func pictureBounds(m *rackpic.Image) image.Rectangle {
	var b image.Rectangle
	for y := range m.H {
		for x := range m.W {
			if pixelAt(m, x, y) != [3]uint8{sceneBack.R, sceneBack.G, sceneBack.B} {
				b = b.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return b
}

var red, blue = [3]uint8{250, 0, 0}, [3]uint8{0, 0, 250}

func TestVideoKeepsThePicturesShapeAndTheView(t *testing.T) {
	v := videoSides(160, 90, 1)
	r := videoRack(t, v)
	wide := pictureBounds(scenePicture(t, r, 320, 180))
	if a := float64(wide.Dx()) / float64(wide.Dy()); a < 1.74 || a > 1.82 || wide.Dy() < 165 {
		t.Errorf("a 16 to 9 picture is at %v", wide)
	}
	r.scene.mu.Lock()
	scale := r.scene.scale
	r.scene.mu.Unlock()
	v.frame = videoSides(90, 160, 2).frame
	tall := pictureBounds(scenePicture(t, r, 320, 180))
	if a := float64(tall.Dy()) / float64(tall.Dx()); a < 1.72 || a > 1.84 || tall.Dy() != wide.Dy() {
		t.Errorf("a 9 to 16 picture is at %v, the wide one at %v", tall, wide)
	}
	r.scene.mu.Lock()
	defer r.scene.mu.Unlock()
	if r.scene.scale != scale {
		t.Errorf("another picture moved the view from %g to %g", scale, r.scene.scale)
	}
}

func TestVideoIsMirroredFromBehind(t *testing.T) {
	r := videoRack(t, videoSides(160, 90, 1))
	if m := scenePicture(t, r, 160, 90); pixelAt(m, 40, 45) != red || pixelAt(m, 120, 45) != blue {
		t.Errorf("from the front it is %v and %v", pixelAt(m, 40, 45), pixelAt(m, 120, 45))
	}
	r.mu.Lock()
	r.poseTo = &[3]float64{0, 3.141592653589793, 0}
	r.mu.Unlock()
	if m := scenePicture(t, r, 160, 90); pixelAt(m, 40, 45) != blue || pixelAt(m, 120, 45) != red {
		t.Errorf("from behind it is %v and %v", pixelAt(m, 40, 45), pixelAt(m, 120, 45))
	}
}

func TestVideoShowsTheTestPictureWithNothingOn(t *testing.T) {
	m := scenePicture(t, videoRack(t, nil), 160, 90)
	colors := map[[3]uint8]bool{}
	for x := range m.W {
		colors[pixelAt(m, x, 20)] = true
	}
	if len(colors) < 6 {
		t.Errorf("a row of it has %d colors", len(colors))
	}
}

func TestVideoFillsTheScreenCutToItsShape(t *testing.T) {
	r := videoRack(t, videoSides(160, 160, 1), "spect-fill", "1")
	m := scenePicture(t, r, 200, 80)
	if b := pictureBounds(m); b != image.Rect(0, 0, 200, 80) {
		t.Errorf("it fills %v", b)
	}
	if pixelAt(m, 5, 5) != red || pixelAt(m, 195, 75) != blue {
		t.Error("it does not lie as it does on the plane")
	}
}

func TestVideoIsSeenThroughWhereItIsTransparent(t *testing.T) {
	v := videoSides(160, 90, 1)
	r := videoRack(t, v)
	f := v.frame
	f.Holes = true
	for i := range f.W * f.H {
		if i%f.W < f.W/2 {
			clear(f.Pix[4*i : 4*i+4])
		}
	}
	behind := image.NewRGBA(image.Rect(0, 0, 160, 90))
	for i := 0; i < len(behind.Pix); i += 4 {
		behind.Pix[i+1], behind.Pix[i+3] = 180, 255
	}
	r.mu.Lock()
	h := r.hear("video", true, 160)
	r.mu.Unlock()
	v0 := rasterFront()
	m := videoPicture(h, v0, gridSet{n: 1}, 160, 90, [3]float32{}, behind, nil, nil)
	green := [3]uint8{0, 180, 0}
	if pixelAt(m, 40, 45) != green || pixelAt(m, 120, 45) != blue || pixelAt(m, 0, 0) != green {
		t.Errorf("it is %v, %v and at the corner %v", pixelAt(m, 40, 45), pixelAt(m, 120, 45), pixelAt(m, 0, 0))
	}
	rec := &sceneRecord{frame: newRecordFrame()}
	videoPicture(h, v0, gridSet{n: 1}, 160, 90, [3]float32{}, behind, rec, nil)
	if len(rec.frame.Cells) != 1 || len(rec.frame.Cells[0].Quads) != 1 || rec.backdrop != behind {
		t.Fatalf("recorded as %+v", rec.frame.Cells)
	}
	if c := rec.frame.Cells[0].Quads[0].Pic.RGBAAt(40, 45); c.G != 180 || c.A != 255 {
		t.Errorf("the graphics card gets %v where it is transparent", c)
	}
}

func TestVideoIsRecordedForTheGPUAsAPlane(t *testing.T) {
	r := videoRack(t, videoSides(160, 90, 1))
	f, err := r.SceneFrame(320, 180)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Cells) != 1 || len(f.Cells[0].Quads) != 1 || !f.Cells[0].Quads[0].Smooth {
		t.Fatalf("recorded as %+v", f.Cells)
	}
	q := f.Cells[0].Quads[0]
	b := pictureBounds(scenePicture(t, r, 320, 180))
	if x, y := int(q.TL[0]+0.5), int(q.TL[1]+0.5); x != b.Min.X || y != b.Min.Y || int(q.BR[0]+0.5) != b.Max.X {
		t.Errorf("the graphics card has it from %v to %v, the CPU at %v", q.TL, q.BR, b)
	}
}

func rasterFront() rasterview.View {
	return rasterview.View{Scale: zoomScale(0, 0), PixelAspect: 1}
}

func newRecordFrame() *sceneframe.Frame { return &sceneframe.Frame{Size: image.Pt(160, 90)} }
