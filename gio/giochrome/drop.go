//go:build gio && ((cgo && unix) || js)

package giochrome

import (
	"io"

	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/pointer"
	"github.com/0magnet/gio/io/transfer"
	"github.com/0magnet/gio/layout"
	"github.com/0magnet/gio/op"
	"github.com/0magnet/gio/op/clip"

	"github.com/0magnet/chaosrack/pkg/filedrop"
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
)

// dropListMost is the longest list of dropped files read, in bytes.
const dropListMost = 16 << 20

// dropTarget takes files dropped anywhere on the window, as on the page.
type dropTarget struct {
	// lists are the drops the rack was not told of yet.
	lists []string
}

// dropLayout lays the target over everything drawn before, letting the pointer
// through, and tells the rack of what was dropped on it.
func (c *Chrome) dropLayout(gtx layout.Context) {
	d := &c.drop
	for {
		e, ok := gtx.Event(transfer.TargetFilter{Target: d, Type: filedrop.ListType})
		if !ok {
			break
		}
		if e, ok := e.(transfer.DataEvent); ok {
			d.read(e)
		}
	}
	for len(d.lists) > 0 {
		select {
		case c.events <- rackcanvas.ChromeEvent{Dropped: d.lists[0]}:
			d.lists = d.lists[1:]
			continue
		default:
		}
		gtx.Execute(op.InvalidateCmd{}) // the rack is behind: the next frame tries again
		break
	}
	defer pointer.PassOp{}.Push(gtx.Ops).Pop()
	defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, d)
}

func (d *dropTarget) read(e transfer.DataEvent) {
	data := e.Open()
	defer data.Close() //nolint:errcheck // only read
	if b, err := io.ReadAll(io.LimitReader(data, dropListMost)); err == nil && len(b) > 0 {
		d.lists = append(d.lists, string(b))
	}
}
