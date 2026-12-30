package rackcanvas

// A hand on the rack itself: a module carried by its header, and the screws of a bay.

// RackHolder is a rack whose modules a hand can move: a press where RackHeld says so, and
// the drag after it, go to its Act. *rackhost.Rack is one.
type RackHolder interface {
	RackHeld(x, y float64) bool
}

// rackPress gives a press at x, y of the image to the rack, if it takes hold of it there.
// On a phone a module fills the panel and there is nowhere to carry it.
func (c *Canvas) rackPress(x, y float64) bool {
	holder, ok := c.actor.(RackHolder)
	if !ok || !c.pageOn() || c.phone.on || !holder.RackHeld(c.deviceToPage(x, y)) {
		return false
	}
	c.drag = dragState{active: true, rack: true}
	c.rackAct(x, y, "click")
	return true
}

func (c *Canvas) rackAct(x, y float64, kind string) {
	px, py := c.deviceToPage(x, y)
	if err := c.actor.Act(c.surf.Picture.Gen, px, py, kind, 0); err != nil {
		c.errText = err.Error()
	}
}
