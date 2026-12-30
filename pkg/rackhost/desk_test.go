//go:build !sceneplayer && !canvasonly

package rackhost

import (
	"errors"
	"os"
	"testing"
)

// Where no shell can run the desk keeps its window, which says so.
func TestTheDeskSaysThatNoShellStarts(t *testing.T) {
	var d deskView
	d.begun = true
	w := &deskWin{app: "term", shell: &shellView{run: func(int, int) (*os.File, chan<- os.Signal, func(), error) {
		return nil, nil, nil, errors.New("none here")
	}}}
	w.shell.start()
	d.wins = append(d.wins, w)
	d.sync()
	if len(d.wins) != 1 {
		t.Fatal("the window is gone, and nobody is told why")
	}
	d.closeFocused()
	if len(d.wins) != 0 {
		t.Error("it cannot be closed")
	}
}
