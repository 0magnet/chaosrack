//go:build unix && !android && !ios && !linux && !darwin

package x11panel

import (
	"errors"
	"image"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/shm"
)

// sharedImage is never made here: frames go with PutImage.
type sharedImage struct {
	segment shm.Seg
	pix     []byte
	size    image.Point
	stride  int
}

func sharedImageOpen(*xgb.Conn, image.Point, int) (*sharedImage, error) {
	return nil, errors.New("x11: no SysV shared memory on this system")
}

func (s *sharedImage) close(*xgb.Conn) error { return nil }
