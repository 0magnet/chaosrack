//go:build unix || js

package rackcanvas

import (
	"os"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
	"github.com/0magnet/chaosrack/pkg/filedrop"
)

// FilesDropper is a rack that takes files dropped on its window. *rackhost.Rack is one.
type FilesDropper interface {
	// FilesDrop takes the files and folders at paths, and answers why it did not.
	FilesDrop(paths []string) error
}

// dropTake gives the rack the files of list, a filedrop.ListType. Reading them may
// take long, so the status line says later what was wrong with them.
func (c *Canvas) dropTake(list string, rack controlsurface.Rack) {
	d, ok := rack.(FilesDropper)
	if !ok {
		c.errText = "this rack takes no dropped files"
		return
	}
	host, _ := os.Hostname() //nolint:errcheck // without one, an address may not name it
	paths, err := filedrop.Paths(list, host)
	if err != nil {
		c.errText = err.Error()
		return
	}
	c.errText = ""
	if c.dropped == nil {
		c.dropped = make(chan error, 1)
	}
	done := c.dropped
	go func() {
		if err := d.FilesDrop(paths); err != nil {
			select {
			case done <- err:
			default: // one that was not read yet says enough
			}
		}
	}()
}

// dropErrTake reads what was wrong with files dropped, and reports whether
// something was.
func (c *Canvas) dropErrTake() bool {
	select {
	case err := <-c.dropped:
		c.errText = err.Error()
		return true
	default:
		return false
	}
}
