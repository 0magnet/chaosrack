package rackcanvas

import (
	"sort"
	"time"

	"github.com/0magnet/chaosrack/pkg/led"
)

// The Timing module, natively: the page's module reads the page's own frame
// loop (pkg/attractor timing.go), and here it reads this window's, by the
// same rules. FPS, FRAME, MIN and MAX are the presented frames' intervals
// over a second, LATE the share of them longer than one and a half of the
// shortest, MODEL the model pane's drawing, METERS the rack's refresh (its
// meters, games and Matrix), SCOPE the screens' drawing, each in an average
// frame, and REST what is left of the frame.

// timingLateFactor is attractor's lateFactor: how much longer than the
// shortest interval a frame is before it counts as late.
const timingLateFactor = 1.5

// timingDisplays are the Timing module's displays, by the label printed
// over each.
var timingDisplays = map[string]bool{
	"fps": true, "frame": true, "min": true, "max": true, "late": true,
	"rest": true, "model": true, "meters": true, "scope": true,
}

// timingBack is the Timing displays' face, which tells them from its labels.
const timingBack = 0x170000

// timingFind finds the Timing module's value displays in the picture: each
// is under its label, both unmarked in the catalog.
func (c *Canvas) timingFind() {
	pic := c.surf.Picture
	module := -1
	for i, m := range c.surf.Layout.Modules {
		if m.Key == "timing" {
			module = i
		}
	}
	if module < 0 {
		return
	}
	type face struct {
		item  int
		y     float64
		label string
	}
	var faces []face
	for i, it := range pic.Items {
		if it == nil || it.Mark != "" || it.Fill == nil || *it.Fill != timingBack || it.Ink == nil {
			continue
		}
		if m := c.surf.Page.ModuleAt(it.X+it.W/2, it.Y+it.H/2); m != module {
			continue
		}
		f := face{item: i, y: it.Y}
		if it.Align != "r" && timingDisplays[it.Text] {
			f.label = it.Text
		}
		faces = append(faces, f)
	}
	sort.Slice(faces, func(a, b int) bool { return faces[a].y < faces[b].y })
	for k := 1; k < len(faces); k++ {
		label := faces[k-1].label
		if label == "" || faces[k].label != "" {
			continue
		}
		it := pic.Items[faces[k].item]
		box, mod, ok := c.surf.Page.BoxToSurface([4]float64{it.X, it.Y, it.W, it.H})
		if !ok {
			continue
		}
		c.partOf[faces[k].item] = len(c.parts)
		c.parts = append(c.parts, part{item: faces[k].item, kind: partDisplay, module: mod, box: box, timing: label})
	}
}

// TimingTake writes what the Timing displays say, by label.
func (c *Canvas) TimingTake(says map[string]string) {
	for i := range c.parts {
		p := &c.parts[i]
		if p.timing == "" || c.timing[p.timing] == says[p.timing] {
			continue
		}
		c.damage = append(c.damage, c.partRect(p))
	}
	c.timing = says
}

// timingText is what a Timing display says now: its reading, or the page's
// blank before the first.
func (c *Canvas) timingText(label string) string {
	if s, ok := c.timing[label]; ok {
		return s
	}
	return "--.-"
}

// timingMeter is a second of the window's frames and of the time spent on
// each part of them.
type timingMeter struct {
	start     time.Time
	last      time.Time // the last frame presented
	intervals []float64 // in milliseconds
	// The parts, in total over the second.
	model, meters, scope time.Duration
}

// frame notes a frame presented at t.
func (m *timingMeter) frame(t time.Time) {
	if !m.last.IsZero() {
		if ms := float64(t.Sub(m.last).Microseconds()) / 1000; ms > 0 {
			m.intervals = append(m.intervals, ms)
		}
	}
	m.last = t
}

// read is what the displays say for the second up to now, and starts the
// next; false while the second is not up.
func (m *timingMeter) read(now time.Time) (map[string]string, bool) {
	if m.start.IsZero() {
		m.start = now
		return nil, false
	}
	if now.Sub(m.start) < time.Second {
		return nil, false
	}
	defer func() {
		m.start, m.intervals = now, m.intervals[:0]
		m.model, m.meters, m.scope = 0, 0, 0
	}()
	n := len(m.intervals)
	if n == 0 {
		return nil, true
	}
	sum, lo, hi := 0.0, m.intervals[0], m.intervals[0]
	for _, v := range m.intervals {
		sum += v
		lo, hi = min(lo, v), max(hi, v)
	}
	avg := sum / float64(n)
	late := 0
	for _, v := range m.intervals {
		if v > lo*timingLateFactor {
			late++
		}
	}
	per := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 / float64(n) }
	model, meters, scope := per(m.model), per(m.meters), per(m.scope)
	return map[string]string{
		"fps":    led.Format(1000/avg, 3, 1, false),
		"frame":  led.Format(avg, 3, 1, false),
		"min":    led.Format(lo, 3, 1, false),
		"max":    led.Format(hi, 3, 1, false),
		"late":   led.Format(100*float64(late)/float64(n), 3, 1, false),
		"model":  led.Format(model, 2, 2, false),
		"meters": led.Format(meters, 2, 2, false),
		"scope":  led.Format(scope, 2, 2, false),
		"rest":   led.Format(max(0, avg-model-meters-scope), 2, 2, false),
	}, true
}
