//go:build cgo && !js

package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/0magnet/chaosrack/gio/controlsurface"
	"github.com/0magnet/chaosrack/pkg/rackpic"
	"github.com/0magnet/chaosrack/pkg/racksurface"
	"github.com/0magnet/chaosrack/pkg/racktui"
)

// rackLogged is a rack that writes every change a hand makes to out, with
// the value the rack reads back after it.
type rackLogged struct {
	rack controlsurface.Rack
	out  io.Writer
}

func (r rackLogged) Modules() ([]racksurface.Item, int, error) { return r.rack.Modules() }
func (r rackLogged) Controls() ([]racktui.Control, error)      { return r.rack.Controls() }
func (r rackLogged) Picture() (*rackpic.Picture, error)        { return r.rack.Picture() }

func (r rackLogged) PictureChanges(gen int) (*rackpic.Patch, error) {
	return r.rack.PictureChanges(gen)
}

func (r rackLogged) Set(id, value string) error {
	err := r.rack.Set(id, value)
	readBack := "?"
	if ctls, cerr := r.rack.Controls(); cerr == nil {
		for _, c := range ctls {
			if c.ID == id {
				readBack = c.Value
			}
		}
	}
	if _, werr := fmt.Fprintf(r.out, "set %s=%s err=%v rack=%s\n", id, value, err, readBack); werr != nil {
		return errors.Join(err, werr)
	}
	return err
}
