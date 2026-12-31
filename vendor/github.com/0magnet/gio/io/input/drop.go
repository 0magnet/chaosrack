// SPDX-License-Identifier: Unlicense OR MIT

package input

import (
	"slices"

	"github.com/0magnet/gio/f32"
	"github.com/0magnet/gio/io/event"
	"github.com/0magnet/gio/io/transfer"
)

// DropEvent is data that another program dropped on the window. The [Router]
// delivers Data to the topmost target under Position with a
// [transfer.TargetFilter] for its type.
type DropEvent struct {
	Position f32.Point
	Data     transfer.DataEvent
}

func (DropEvent) ImplementsEvent() {}

// DropType is the MIME type that the topmost target at pos takes of those a
// drag from another program offers.
func (q *Router) DropType(pos f32.Point, offered func(mime string) bool) (string, bool) {
	_, mime := q.pointer.queue.dropTarget(q.handlers, pos, offered)
	return mime, mime != ""
}

// dropTarget is the topmost target at pos of an offered type, and that type.
func (q *pointerQueue) dropTarget(handlers map[event.Tag]*handler, pos f32.Point, offered func(mime string) bool) (tag event.Tag, mime string) {
	q.hitTest(pos, func(n *hitNode) bool {
		h, ok := handlers[n.tag]
		if !ok {
			return true
		}
		mimes := h.filter.pointer.targetMimes
		if i := slices.IndexFunc(mimes, func(m string) bool { return m != "" && offered(m) }); i >= 0 {
			tag, mime = n.tag, mimes[i]
		}
		return mime == ""
	})
	return tag, mime
}
