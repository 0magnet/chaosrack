//go:build !js

package server

import "sync"

// racksRunning are the stops of the racks of this program that run.
var racksRunning struct {
	mu    sync.Mutex
	stops map[*func()]func()
}

// rackStopOnce is stop, for RacksStop to call too: the first call does it, and any other
// waits for that.
func rackStopOnce(stop func()) func() {
	var once sync.Once
	key := new(func())
	*key = func() {
		once.Do(stop)
		racksRunning.mu.Lock()
		delete(racksRunning.stops, key)
		racksRunning.mu.Unlock()
	}
	racksRunning.mu.Lock()
	defer racksRunning.mu.Unlock()
	if racksRunning.stops == nil {
		racksRunning.stops = map[*func()]func(){}
	}
	racksRunning.stops[key] = *key
	return *key
}

// RacksStop stops the racks still running and waits for the takes they save. A window
// that closes ends the program, which would take them along.
func RacksStop() {
	racksRunning.mu.Lock()
	var stops []func()
	for _, stop := range racksRunning.stops {
		stops = append(stops, stop)
	}
	racksRunning.mu.Unlock()
	for _, stop := range stops {
		stop()
	}
}
