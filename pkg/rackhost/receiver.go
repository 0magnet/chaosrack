package rackhost

import (
	"fmt"
	"strings"

	"github.com/0magnet/chaosrack/pkg/attractor"
)

// The receiver is the bay the Video and the Radio share. Its parts are found by
// what they are titled after their address, which changes with a moved bay.

// receiverKnobChars is how many characters a knob's display has.
const receiverKnobChars = 8

// receiverMonitorTitle begins the title of the monitor's cell, which holds the lines
// under it too, and receiverCountTitle what is titled as a half's count.
const (
	receiverMonitorTitle = "The monitor — what is on"
	receiverCountTitle   = "%s / load / LED readout / How many"
)

// The halves, by which of the displays of one length under the monitor is the first
// of each's two (receiverSay).
const (
	receiverVideo = 0
	receiverRadio = 2
)

// itemNamed is the first item whose title begins, after its address if it has
// one, with name, or -1.
func (r *Rack) itemNamed(name string) int {
	for i, it := range r.pic.Items[:r.outside] {
		if it == nil {
			continue
		}
		title := it.Title
		if _, after, ok := strings.Cut(title, " · "); ok {
			title = after
		}
		if strings.HasPrefix(title, name) {
			return i
		}
	}
	return -1
}

// itemPlace is the address of item i.
func (r *Rack) itemPlace(i int) string {
	place, _, _ := strings.Cut(r.pic.Items[i].Title, " · ")
	return place
}

// receiverLines are half's two displays of chars characters, or -1 twice.
func (r *Rack) receiverLines(half, chars int) (first, second int) {
	monitor := r.itemNamed(receiverMonitorTitle)
	if monitor < 0 {
		return -1, -1
	}
	cell := r.pic.Items[monitor]
	var lines []int
	for i, it := range r.pic.Items[:r.outside] {
		if it != nil && it.DotChars == chars && it.X >= cell.X && it.X < cell.X+cell.W && it.Y >= cell.Y && it.Y < cell.Y+cell.H {
			lines = append(lines, i)
		}
	}
	if len(lines) < half+2 {
		return -1, -1
	}
	return lines[half], lines[half+1]
}

// receiverSay writes text on half's two displays of chars characters.
func (r *Rack) receiverSay(half, chars int, text string) {
	first, second := r.receiverLines(half, chars)
	if first < 0 {
		return
	}
	upper, lower := attractor.DisplayLines(text, chars)
	for i, line := range map[int]string{first: upper, second: lower} {
		shown := *r.pic.Items[i]
		shown.Text = line
		r.setItemAlways(i, &shown)
	}
}

// receiverKnobText writes on the display of the knob that module, "Video" or
// "Radio", has under label.
func (r *Rack) receiverKnobText(module, label, text string) {
	if i := r.itemNamed(module + " / " + label + " / reset"); i >= 0 {
		r.resetNeighborText(i, text)
	}
}

// receiverCount shows how many module has on TUNE.
func (r *Rack) receiverCount(module string, n int) {
	if i := r.itemNamed(fmt.Sprintf(receiverCountTitle, module)); i >= 0 {
		it := *r.pic.Items[i]
		it.Text = fmt.Sprintf("%3d", min(n, 999))
		r.setItemAlways(i, &it)
	}
}

// receiverLampItem is module's TUNED lamp, which stands beside its count, or -1.
func (r *Rack) receiverLampItem(module string) int {
	count := r.itemNamed(fmt.Sprintf(receiverCountTitle, module))
	if count < 0 {
		return -1
	}
	return r.itemTitled(r.itemPlace(count) + " · Tuned")
}

// receiverLamp lights module's TUNED lamp, or puts it out.
func (r *Rack) receiverLamp(module string, on bool) { r.lampLight(r.receiverLampItem(module), on) }
