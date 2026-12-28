//go:build js && wasm && !canvasonly

package attractor

import (
	"syscall/js"
	"testing"
)

// Two that ask for a picture each frame are each told once, not in turns for ever.
func TestTheHintForAPictureIsNotWrittenEachFrame(t *testing.T) {
	now, last, box := frameNowMs, aud.msgLast, aud.overlay
	aud.overlay = js.ValueOf(map[string]any{"style": map[string]any{}})
	defer func() { frameNowMs, aud.msgLast, aud.overlay = now, last, box }()
	c := &webcam{}
	c.offSay("Rutt-Etra")
	c.offSay("SRC")
	told := aud.msgLast
	for range 100 {
		frameNowMs += 16
		c.offSay("Rutt-Etra")
		if aud.msgLast != told {
			t.Fatal("the first hint came back while both go on asking")
		}
		c.offSay("SRC")
	}
	frameNowMs += 2 * offAskedLong
	if c.offSay("Rutt-Etra"); aud.msgLast == told {
		t.Error("one that asks again later is not told")
	}
}
