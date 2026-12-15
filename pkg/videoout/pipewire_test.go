package videoout

import (
	"bytes"
	"testing"
)

func TestPipewireTargetNamesTheNode(t *testing.T) {
	for _, tc := range []struct {
		target, name string
		ok           bool
	}{
		{"pipewire", "chaosrack", true},
		{"pipewire:", "chaosrack", true},
		{"pipewire:show", "show", true},
		{"-", "", false},
		{"pipewire.y4m", "", false},
		{"/dev/video10", "", false},
	} {
		name, ok := pipewireTarget(tc.target)
		if name != tc.name || ok != tc.ok {
			t.Errorf("%q: got %q %v, want %q %v", tc.target, name, ok, tc.name, tc.ok)
		}
	}
}

// Each layout puts a pixel's bytes where PipeWire's format of that name has
// them, each row at its stride.
func TestPipewirePackLayouts(t *testing.T) {
	rgb := []byte{10, 20, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120} // 2 by 2
	for _, tc := range []struct {
		l      pipewireLayout
		stride int
		want   []byte
	}{
		{pipewireLayoutBGRx, 8, []byte{30, 20, 10, 255, 60, 50, 40, 255, 90, 80, 70, 255, 120, 110, 100, 255}},
		{pipewireLayoutRGBx, 8, []byte{10, 20, 30, 255, 40, 50, 60, 255, 70, 80, 90, 255, 100, 110, 120, 255}},
		{pipewireLayoutRGB, 8, []byte{10, 20, 30, 40, 50, 60, 0, 0, 70, 80, 90, 100, 110, 120, 0, 0}},
	} {
		got := pipewirePack(nil, rgb, 2, 2, tc.stride, tc.l)
		if !bytes.Equal(got, tc.want) {
			t.Errorf("layout %d: got %v, want %v", tc.l, got, tc.want)
		}
	}
	got := pipewirePack(nil, rgb, 2, 2, 4, pipewireLayoutYUY2)
	if want := yuyv(nil, rgb, 2, 2); !bytes.Equal(got, want) {
		t.Errorf("YUY2: got %v, want %v", got, want)
	}
}
