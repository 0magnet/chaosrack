//go:build !linux

package videoout

import (
	"errors"
	"io"
)

func v4l2Open(string, int, int, int) (io.WriteCloser, error) {
	return nil, errors.New("writing to a V4L2 device is Linux only: give --video-out - and pipe it to ffmpeg")
}
