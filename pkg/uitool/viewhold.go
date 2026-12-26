// Subcommand viewhold: the camera stays where it is while a knob is turned.
//
// Every model is chosen, and each of its parameter knobs turned to both ends of
// its range and back. The camera is fitted when the model is chosen and at no
// other time, so what it is fitted to is the same after every turn. The native
// rack's twin is pkg/rackhost's TestNoKnobMovesTheView.
//
// Usage:
//
//	chaosrack uitool viewhold --headless --serve ./chaosrack
//	chaosrack uitool viewhold --target 127.0.0.1:8305 --models gyroid,lorenz

package uitool

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/0magnet/chaosrack/pkg/attractor"
	"github.com/0magnet/chaosrack/pkg/dynamics"
)

// viewHoldAnew are the knobs that choose another figure, which is framed anew.
// In silence the Waterfall has none to frame until its source is not the sound.
var viewHoldAnew = map[string]bool{"rutt-src": true, "wfall-src": true}

// viewHoldFrames waits n frames of the page.
const viewHoldFrames = `new Promise(function(r){var n=%d;(function f(){n--?requestAnimationFrame(f):r(1)})()})`

func runViewHold() {
	c, err := dial()
	if err != nil {
		fmt.Println("viewhold:", err)
		exit(1)
	}
	defer c.Close() //nolint:errcheck // the process is ending
	models := strings.Split(*shotModels, ",")
	if *shotModels == "" {
		models = models[:0]
		for _, m := range toList(anyJSON(c.Eval(modelsJS))) {
			models = append(models, str(m["v"]))
		}
	}
	// camera is where it is after wait frames, once the page answers: some
	// figures take it seconds to make. A model just chosen is given time to find
	// the middle it is drawn about. It is empty when the page gave no answer.
	camera := func(wait int, patience time.Duration) string {
		for start := time.Now(); ; {
			c.Eval(fmt.Sprintf(viewHoldFrames, wait))
			at, found := strings.CutPrefix(str(c.Eval(`rackctl.view()`)), "settled ")
			if at != "" && (found || time.Since(start) > patience) || time.Since(start) > time.Minute {
				return at
			}
		}
	}
	fails, turns, unseen := 0, 0, 0
	for _, mode := range models {
		c.Eval(fmt.Sprintf(`(function(){var s=document.getElementById('mode-select');s.value=%q;s.dispatchEvent(new Event('change'));})()`, mode))
		at := camera(3, 3*time.Second)
		knobs := attractor.GridCellKnobs(mode)
		for _, k := range attractor.ModelOf(mode).Knobs {
			knobs = append(knobs, attractor.GridParam{ID: k.ID, Min: k.Min, Max: k.Max})
		}
		for _, k := range dynamics.Constants(mode) {
			knobs = append(knobs, attractor.GridParam{ID: k.ID, Min: k.Min, Max: k.Max})
		}
		done := map[string]bool{}
		for _, k := range knobs {
			was := c.Eval(fmt.Sprintf(`rackctl.get(%q)`, k.ID))
			if was == nil || done[k.ID] || viewHoldAnew[k.ID] {
				continue
			}
			done[k.ID] = true
			for _, v := range []string{strconv.FormatFloat(float64(k.Min), 'g', -1, 32), strconv.FormatFloat(float64(k.Max), 'g', -1, 32), str(was)} {
				c.Eval(fmt.Sprintf(`rackctl.set(%q,%q)`, k.ID, v))
				turns++
				now := camera(2, 0)
				switch {
				case now == "":
					unseen++
					fmt.Printf("  ?? %s: no answer with %s at %s\n", mode, k.ID, v)
				case at == "":
					at = now // the first answer since the model was chosen
				case now != at:
					fails++
					fmt.Printf("  !! %s: %s at %s moved the view\n     from %s\n     to   %s\n", mode, k.ID, v, at, now)
					at = now
				}
			}
		}
	}
	fmt.Printf("viewhold: %d models, %d turns, %d moved the view, %d had no answer\n", len(models), turns, fails, unseen)
	if fails > 0 || turns == unseen {
		exit(1)
	}
}
