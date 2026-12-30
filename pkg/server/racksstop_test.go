//go:build !js

package server

import "testing"

// A window's end stops the racks that run, each once.
func TestRacksStopStopsEachOnce(t *testing.T) {
	first, second := 0, 0
	own := rackStopOnce(func() { first++ })
	rackStopOnce(func() { second++ })
	own()
	RacksStop()
	RacksStop()
	own()
	if first != 1 || second != 1 {
		t.Errorf("stopped %d and %d times", first, second)
	}
}
