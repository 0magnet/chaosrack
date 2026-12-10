//go:build linux || (darwin && !ios)

package x11panel

import (
	"errors"
	"image"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/shm"
	"golang.org/x/sys/unix"
)

// sharedImage is a SysV shared memory segment the X server has attached
// (MIT-SHM), holding the window's image in the server's pixel layout, so a
// frame is drawn from it without going over the connection.
type sharedImage struct {
	segment shm.Seg
	pix     []byte
	size    image.Point
	stride  int
}

// sharedImageOpen makes a shared image of size and attaches it to the
// server. It fails where the server has no MIT-SHM or is on another machine.
func sharedImageOpen(c *xgb.Conn, size image.Point, stride int) (*sharedImage, error) {
	if err := shm.Init(c); err != nil {
		return nil, err
	}
	id, err := unix.SysvShmGet(unix.IPC_PRIVATE, stride*size.Y, unix.IPC_CREAT|0o600)
	if err != nil {
		return nil, err
	}
	// Removed once both ends detach, which they do at exit too, so a crash
	// leaves no segment behind. The server attaches before this takes effect.
	defer unix.SysvShmCtl(id, unix.IPC_RMID, nil) //nolint:errcheck // nothing to do if it fails
	pix, err := unix.SysvShmAttach(id, 0, 0)
	if err != nil {
		return nil, err
	}
	seg, err := shm.NewSegId(c)
	if err == nil {
		err = shm.AttachChecked(c, seg, uint32(id), true).Check() //nolint:gosec // a SysV id is not negative
	}
	if err != nil {
		return nil, errors.Join(err, unix.SysvShmDetach(pix))
	}
	return &sharedImage{segment: seg, pix: pix, size: size, stride: stride}, nil
}

func (s *sharedImage) close(c *xgb.Conn) error {
	shm.Detach(c, s.segment)
	return unix.SysvShmDetach(s.pix)
}
