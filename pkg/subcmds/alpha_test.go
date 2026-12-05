//go:build !js

package subcmds

import "testing"

// A pixel keyed from black is laid back over black as the pixel drawn.
func TestKeyFromBlackLaysBackOverBlackAsDrawn(t *testing.T) {
	src := []byte{0, 0, 0, 255, 128, 0, 40, 80, 200, 255, 255, 255}
	dst := make([]byte, 16)
	keyFromBlack(dst, src, 3)
	if a := dst[3]; a != 0 {
		t.Fatalf("black keyed to alpha %d, want 0", a)
	}
	for p := 1; p < 4; p++ {
		a := int(dst[4*p+3])
		for c := range 3 {
			over := (int(dst[4*p+c])*a + 127) / 255
			if d := over - int(src[3*p+c]); d < -1 || d > 1 {
				t.Errorf("pixel %d channel %d: %d over black, drawn %d", p, c, over, src[3*p+c])
			}
		}
	}
	if dst[7] != 255 || dst[15] != 255 {
		t.Errorf("a pixel with a full channel keyed to alpha %d and %d, want 255", dst[7], dst[15])
	}
}
