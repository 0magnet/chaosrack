package attractor

import (
	"os"
	"strings"
	"testing"
)

// The GPU layer (panelglsource.go) paints the LED ring as panel.css says to,
// without reading the cascade for every LED. These are the rules it copies:
// a change to one of them has to change the layer too.
func TestTheGLLayerPaintsTheRingAsTheStylesheetDoes(t *testing.T) {
	css, err := os.ReadFile("panel.css")
	if err != nil {
		t.Fatal(err)
	}
	const dark = ".modules .dmdcell:is(.cell-blank,.dormant,.cell-off,[data-mode]:not(.live)) .value-dial"
	if !strings.Contains(panelGLSource, `var DARK = "`+dark+`"`) {
		t.Error("the layer's DARK is not the stylesheet's dark ring")
	}
	for _, rule := range []string{
		// Dark: its background and a 1 px inset band (LED_BAND).
		dark + " .vdial-tick{background:var(--led-bg,#170000);box-shadow:inset 0 0 0 1px var(--led-bd,#3a0000);}",
		"border-radius:50%;background:var(--led-bg,#170000);box-shadow:inset 0 0 0 1px var(--led-bd,#3a0000);}",
		// Lit and under: a 4 px glow (LED_GLOW), the lap colors first.
		"{background:var(--lap-col,var(--led-col,#ff3b30));box-shadow:0 0 4px var(--lap-glow,var(--led-glow,#ff2a20));}",
		"{background:var(--under-col);box-shadow:0 0 4px var(--under-glow);}",
		// The caps it draws have no pointer.
		":is(.dmdcell,.ledsel,.ledring) .knobb>.knob-ptr{display:none;}",
	} {
		if !strings.Contains(string(css), rule) {
			t.Errorf("panel.css no longer has %q", rule)
		}
	}
	for _, v := range []string{`var LED_BAND = 1, LED_GLOW = 4;`, `"--led-bg": "#170000"`, `"--led-bd": "#3a0000"`, `"--led-col": "#ff3b30"`, `"--led-glow": "#ff2a20"`} {
		if !strings.Contains(panelGLSource, v) {
			t.Errorf("the layer no longer has %s", v)
		}
	}
}

// The layer draws a step knob's or a mini's bar where the bar's transform
// turns it about its bottom middle by --a (barLook), and hides the bar it
// draws so that a turn paints nothing.
func TestTheGLLayerDrawsTheBarsTheStylesheetTurns(t *testing.T) {
	css, err := os.ReadFile("panel.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, rule := range []string{
		"transform-origin:50% 100%;transform:translate(-50%,-100%) rotate(var(--a,-135deg));}",
		"transform:translate(-50%,-100%) rotate(var(--a));transform-origin:50% 100%;",
		".panelgl .stepknob[data-gl]{opacity:0;}",
		".panelgl .stepknob[data-gl]>i,.panelgl .miniknob>.knob[data-gl]>.knob-ptr{display:none;}",
	} {
		if !strings.Contains(string(css), rule) {
			t.Errorf("panel.css no longer has %q", rule)
		}
	}
	if !strings.Contains(panelGLSource, `box.querySelectorAll(".stepknob, .miniknob > .knob")`) {
		t.Error("the layer no longer looks for the step knobs and minis")
	}
}

// The layer lies over the rack only where the rack is one stacking context.
// A rack scaled to its window is one anyway, so a missing rule shows only
// where the rack is at its full size, with every display's words covered.
func TestTheGLLayerLiesOverTheDisplays(t *testing.T) {
	css, err := os.ReadFile("panel.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(css), ".panelgl .modules{isolation:isolate;}") {
		t.Error("panel.css does not keep the rack's raised parts under the layer")
	}
}
