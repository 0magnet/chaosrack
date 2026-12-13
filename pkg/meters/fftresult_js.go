//go:build js

package meters

// fftResult is a transform's result as a caller gets it. The page has one
// thread, so it keeps the scratch's own slice, valid until the next call
// of the same size, and the frame loop makes no garbage.
func fftResult(x []float64) []float64 { return x }
