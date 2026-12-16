package observepic

import (
	"testing"

	"github.com/0magnet/chaosrack/pkg/listen"
)

func solid(w, h int, r, g, b byte) Frame {
	px := make([]byte, 3*w*h)
	for i := 0; i < len(px); i += 3 {
		px[i], px[i+1], px[i+2] = r, g, b
	}
	return Frame{Px: px, W: w, H: h, Label: "#1 0 ms"}
}

func TestFilmstripFitsItsWidth(t *testing.T) {
	var row []Frame
	for range 12 {
		row = append(row, solid(640, 360, 200, 0, 0))
	}
	img := Filmstrip([][]Frame{row}, nil, Columns(12), 1600)
	if b := img.Bounds(); b.Dx() != 1600 || b.Dy() > 1000 {
		t.Fatalf("filmstrip %v", b)
	}
	// The first cell is the frame, scaled.
	if c := img.NRGBAAt(gap+20, gap+20); c.R != 200 || c.G != 0 {
		t.Errorf("the first cell is %v", c)
	}
	two := Filmstrip([][]Frame{row[:4], row[:4]}, []string{"a", "b"}, 4, 1600)
	if b := two.Bounds(); b.Dx() != 1600 || b.Dy() >= img.Bounds().Dy() {
		t.Errorf("two rows of four %v", b)
	}
}

func TestSpectrogramMarksItsTimes(t *testing.T) {
	sp := listen.Spectrogram{Cols: 10, Rows: 10, From: 2, To: 4, LowHz: 30, HighHz: 16000, Level: make([]float32, 100)}
	img := Spectrogram(sp, Marks{Frames: []float64{3}, Sent: []float64{2.5}, Heard: []float64{3.5}}, 1000)
	if b := img.Bounds(); b.Dx() != 1000 || b.Dy() != SpectrogramHeight {
		t.Fatalf("spectrogram %v", b)
	}
	// The frame at 3 s is halfway along the plot (44 to 992).
	x := 44 + (1000-8-44-1)/2
	if c := img.NRGBAAt(x, 100); c != frameMark {
		found := false
		for dx := -1; dx <= 1; dx++ {
			found = found || img.NRGBAAt(x+dx, 100) == frameMark || img.NRGBAAt(x+dx, 101) == frameMark
		}
		if !found {
			t.Errorf("no frame mark at %d: %v", x, c)
		}
	}
}
