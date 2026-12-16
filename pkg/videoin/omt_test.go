//go:build !js

package videoin

import (
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/omt"
)

func TestOMTCamera(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s, err := omt.SenderListen(omt.SenderConfig{Name: "cam", Listener: l, AdvertiseOff: true})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close() //nolint:errcheck // test
	cam, err := Open(OMTPrefix + "127.0.0.1:" + strconv.Itoa(s.Port()))
	if err != nil {
		t.Fatal(err)
	}
	defer cam.Close() //nolint:errcheck // test
	w, h := 1280, 720
	bgra := make([]byte, 4*w*h)
	for i := 0; i < len(bgra); i += 4 {
		bgra[i], bgra[i+1], bgra[i+2], bgra[i+3] = 40, 120, 200, 255 // B, G, R
	}
	for range 500 {
		if _, err := s.VideoSend(&omt.VideoFrame{Codec: omt.CodecBGRA, Width: w, Height: h, Stride: 4 * w,
			FrameRateN: 30, FrameRateD: 1, Timestamp: -1, Data: bgra}); err != nil {
			t.Fatal(err)
		}
		if f := cam.Frame(); f != nil {
			if f.W != WidthMax || f.H != 360 {
				t.Errorf("frame %dx%d", f.W, f.H)
			}
			c := f.At(0.5, 0.5)
			if c[0] < 0.75 || c[0] > 0.82 || c[2] < 0.12 || c[2] > 0.19 {
				t.Errorf("color %v, want red 200 and blue 40", c)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no frame: %v", cam.Err())
}
