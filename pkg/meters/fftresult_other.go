//go:build !js

package meters

import "slices"

// fftResult is a transform's result as a caller gets it: its own copy, as
// the scratch goes back for another goroutine's call.
func fftResult(x []float64) []float64 { return slices.Clone(x) }
