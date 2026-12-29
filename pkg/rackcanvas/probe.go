package rackcanvas

import (
	"encoding/json"
	"strings"

	"github.com/0magnet/progterm/glterm"
)

// ProbeRequest is a question of `chaosrack uitool hands` for a rack drawn by
// Run. Answer takes one line and must have room for it.
type ProbeRequest struct {
	Line   string
	Answer chan<- string
}

// ProbeNotShown begins the answer about a control the panel has no place for.
const ProbeNotShown = "not shown: "

// ProbePlace is the answer to "place ID": the control's box in the window's
// device pixels, its width there, and how many of them the picture's pixel is.
type ProbePlace struct {
	X, Y, W, Scale float64
	Err            string `json:",omitempty"`
}

// ProbeHeard counts the events the canvas has been told of since it began.
type ProbeHeard struct {
	Wheels, Presses, Releases, Keys int
	// Open says that a selector's list or a text field is.
	Open bool
}

// probeAnswer answers "heard", "close", "values", "set ID VALUE", "place ID" or
// "looks ID", what the control's cell shows (rackpic.Picture.Looks).
func (c *Canvas) probeAnswer(line string) string {
	word, rest, _ := strings.Cut(line, " ")
	id, value, _ := strings.Cut(rest, " ")
	switch word {
	case "heard":
		c.heard.Open = c.list != nil || c.edit != nil
		return probeText(c.heard)
	case "close":
		c.listClose()
		if c.edit != nil {
			c.editClose()
		}
		return ""
	case "values":
		if _, err := c.surf.Refresh(); err != nil {
			return err.Error()
		}
		out := make(map[string]string, len(c.surf.Controls))
		for i := range c.surf.Controls {
			out[c.surf.Controls[i].ID] = c.surf.Controls[i].Value
		}
		return probeText(out)
	case "set":
		if err := c.surf.Rack().Set(id, value); err != nil {
			return err.Error()
		}
		if _, err := c.surf.Refresh(); err != nil {
			return err.Error()
		}
		return ""
	case "place":
		return probeText(c.probePlace(id))
	case "looks":
		if _, err := c.surf.Refresh(); err != nil {
			return err.Error()
		}
		return c.surf.Picture.Looks(c.surf.Picture.Ctls[id])
	}
	return "unknown: " + line
}

func probeText(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return err.Error()
	}
	return string(b)
}

// probePlace scrolls control id to the middle of the panel and says where it is.
func (c *Canvas) probePlace(id string) ProbePlace {
	box, ok := c.surf.Picture.Ctls[id]
	if !ok || !c.pageOn() {
		return ProbePlace{Err: ProbeNotShown + id}
	}
	c.offset[1] = (box[1]+box[3]/2)*c.scale - float64(c.rack.Dy())/2
	c.clampOffset()
	return ProbePlace{X: float64(c.rack.Min.X) + box[0]*c.scale - c.offset[0], Y: float64(c.rack.Min.Y) + box[1]*c.scale - c.offset[1], W: box[2] * c.scale, Scale: c.scale}
}

func (h *ProbeHeard) count(e glterm.TabSurfaceEvent) {
	switch {
	case e.Kind == glterm.TabSurfaceKey:
		h.Keys++
	case e.Kind != glterm.TabSurfacePointer:
	case e.Mouse.Button == glterm.WheelUp || e.Mouse.Button == glterm.WheelDown:
		h.Wheels++
	case e.Mouse.Action == glterm.Press:
		h.Presses++
	case e.Mouse.Action == glterm.Release:
		h.Releases++
	}
}
