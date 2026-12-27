//go:build !js

package uitool

import (
	"fmt"
	"time"
)

// The page with its panel on canvases under a finger (docs/hybrid.md). Its
// hands are the page's own, so it has the page's checks, and here that what
// they do is painted.

// hybridPage is where that page is.
const hybridPage = "/hybrid/"

// touchesInkJS is the color the canvases have at x, y of the window, as text.
const touchesInkJS = `(function(x,y){var c=[].filter.call(document.querySelectorAll('.panel-canvas canvas'),function(c){var r=c.getBoundingClientRect();return x>=r.left&&x<r.right&&y>=r.top&&y<r.bottom}).pop();
  if(!c)return 'none';var r=c.getBoundingClientRect(),z=c.width/r.width;
  return [].join.call(c.getContext('2d').getImageData((x-r.left)*z|0,(y-r.top)*z|0,1,1).data,' ')})(%v,%v)`

// ink is the color painted at p.
func (d *dragsCheck) ink(p dragsPoint) string {
	return d.text(fmt.Sprintf(touchesInkJS, p.x, p.y))
}

// inkChanges is whether the color at p goes from was within a second.
func (d *dragsCheck) inkChanges(p dragsPoint, was string) bool {
	for range 20 {
		if d.ink(p) != was {
			return true
		}
		time.Sleep(50 * time.Millisecond)
	}
	return false
}

func (d *dragsCheck) touchesPainted(name string) {
	d.expect(d.yes(`getComputedStyle(document.querySelector('.rack-frame')).opacity==='0'`), name+": the browser paints no panel of its own")
	d.seen(`#keys-bed [data-midi="64"]`)
	time.Sleep(500 * time.Millisecond)
	chord := []dragsPoint{d.pianoKey(60), d.pianoKey(64), d.pianoKey(67)}
	var rest []string
	for _, p := range chord {
		rest = append(rest, d.ink(p))
	}
	d.touch("touchStart", chord...)
	for i, p := range chord {
		d.expect(d.inkChanges(p, rest[i]), fmt.Sprintf("%s: key %d of the chord is painted held, %s to %s", name, i+1, rest[i], d.ink(p)))
	}
	d.picture(fmt.Sprintf("hybrid-chord-%d", d.screen[0]))
	d.touch("touchEnd")
	for i, p := range chord {
		held := d.within(2*time.Second, fmt.Sprintf(touchesInkJS, p.x, p.y)+`===`+fmt.Sprintf("%q", rest[i]))
		d.expect(held, fmt.Sprintf("%s: and key %d as it was", name, i+1))
	}
	// Far down the panel, where nothing was painted yet.
	d.c.Eval(touchesScrollJS + `.scrollTop=1e6`)
	time.Sleep(600 * time.Millisecond)
	l, t, w, h := d.boxOf(touchesScrollJS)
	clear := 0
	for i := range 40 {
		p := dragsPoint{l + w*(0.1+0.02*float64(i)), t + h*(0.1+0.02*float64(i))}
		if d.ink(p) == "none" {
			clear++
		}
	}
	d.expect(clear == 0, fmt.Sprintf("%s: the end of the panel is painted, but for %d places of 40", name, clear))
}
