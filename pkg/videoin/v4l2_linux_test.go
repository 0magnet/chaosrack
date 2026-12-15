//go:build linux

package videoin

import (
	"testing"
	"unsafe"
)

// The structures as linux/videodev2.h lays them out, which the ioctl
// numbers carry the sizes of.
func TestV4L2StructSizes(t *testing.T) {
	word := unsafe.Sizeof(uintptr(0))
	buffer := uintptr(68)
	if word == 8 {
		buffer = 88
	}
	for name, got := range map[string][2]uintptr{
		"v4l2_capability":     {unsafe.Sizeof(v4l2Capability{}), 104},
		"v4l2_format":         {unsafe.Sizeof(v4l2Format{}), 200 + word},
		"v4l2_streamparm":     {unsafe.Sizeof(v4l2StreamParm{}), 204},
		"v4l2_requestbuffers": {unsafe.Sizeof(v4l2RequestBuffers{}), 20},
		"v4l2_buffer":         {unsafe.Sizeof(v4l2Buffer{}), buffer},
	} {
		if got[0] != got[1] {
			t.Errorf("%s is %d bytes, want %d", name, got[0], got[1])
		}
	}
}
