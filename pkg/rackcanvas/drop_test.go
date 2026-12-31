//go:build unix || js

package rackcanvas

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/controlsurface"
)

// dropFake is a rack that takes files, and says why not of the ones named bad.
type dropFake struct {
	controlsurface.Rack
	took chan string
}

func (f *dropFake) FilesDrop(paths []string) error {
	f.took <- strings.Join(paths, "|")
	if strings.Contains(paths[0], "bad") {
		return errors.New("bad: no")
	}
	return nil
}

func TestFilesDroppedGoToTheRackAndItsRefusalToTheStatusLine(t *testing.T) {
	c := canvasLookNew(t, true)
	rack := &dropFake{took: make(chan string, 1)}
	c.chromeEventTake(ChromeEvent{Dropped: "file:///a%20b.mp3\r\nfile:///c.mp3\r\n"}, rack)
	if got := <-rack.took; got != "/a b.mp3|/c.mp3" || c.dropErrTake() || c.rackErr() != "" {
		t.Errorf("the rack took %q and it says %q", got, c.rackErr())
	}
	c.chromeEventTake(ChromeEvent{Dropped: "file:///bad"}, rack)
	<-rack.took
	for end := time.Now().Add(5 * time.Second); !c.dropErrTake() && time.Now().Before(end); {
		time.Sleep(time.Millisecond)
	}
	if c.rackErr() != "bad: no" {
		t.Errorf("a refusal says %q", c.rackErr())
	}
	c.chromeEventTake(ChromeEvent{Dropped: "https://example.org/a.mp3"}, rack)
	if len(rack.took) != 0 || !strings.Contains(c.rackErr(), "on this machine") {
		t.Errorf("an address elsewhere says %q", c.rackErr())
	}
	c.chromeEventTake(ChromeEvent{Dropped: "file:///a"}, &searchFake{})
	if !strings.Contains(c.rackErr(), "no dropped files") {
		t.Errorf("a rack that takes none says %q", c.rackErr())
	}
}
