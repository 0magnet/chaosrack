package dynamics

import (
	"sync"
	"testing"
)

// The typed systems are published while the speaker and the scene look them
// up; an unguarded map there ended the whole process.
func TestTypedSystemsArePublishedWhileTheyAreRead(t *testing.T) {
	defer Unregister4(CustomKey)
	defer ClearCustomMap()
	done := make(chan struct{})
	var readers sync.WaitGroup
	for range 4 {
		readers.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
				}
				FlowFor4(CustomKey)
				HasFlow(CustomKey)
				MapFor(CustomKey)
				Keys()
			}
		})
	}
	field := func(x, y, z, w float64) (float64, float64, float64, float64) { return -x, -y, -z, -w }
	for range 20000 {
		RegisterFlow4(CustomKey, FlowSys4{Dt: func() float64 { return 0.01 }, F: field})
		SetCustomMap(func() MapStep {
			return func(x, y, z float64) (float64, float64, float64) { return x, y, z }
		})
		Unregister4(CustomKey)
		ClearCustomMap()
	}
	close(done)
	readers.Wait()
	if !Registered4("hyperrossler") {
		t.Error("publishing a typed system lost a built-in one")
	}
}
