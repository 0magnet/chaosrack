//go:build linux

package videoout

import (
	"testing"
	"unsafe"
)

func TestV4L2FormatIsTheKernels(t *testing.T) {
	want := uintptr(208) // sizeof(struct v4l2_format) on a 64 bit kernel
	if unsafe.Sizeof(uintptr(0)) == 4 {
		want = 204
	}
	if got := unsafe.Sizeof(v4l2Format{}); got != want {
		t.Errorf("v4l2_format is %d bytes, want %d", got, want)
	}
}
