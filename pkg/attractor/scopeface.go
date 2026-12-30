package attractor

import "github.com/0magnet/chaosrack/pkg/scope"

// The ruled face behind a scope trace, for the page (scopegrat_js.go) and the native
// rack: which models have it, and its lines (pkg/scope) with how each is drawn.

// OnScopeFace reports whether model is a scope trace of its own, drawn on the ruled
// face and in the tube's look whatever phosphor is chosen.
func OnScopeFace(model string) bool { return model == "lissajou" || model == "graphicartist" }

// ScopeFacePass is the lines of one weight and their color.
type ScopeFacePass struct {
	Weight scope.Weight
	Color  [3]float32
}

// ScopeFacePasses are the face's weights in the order they are drawn: the ticks first,
// so the heavier lines land on top of them where they cross.
var ScopeFacePasses = [...]ScopeFacePass{
	{scope.WeightTick, scopeFaceGray(0.6)},
	{scope.WeightDiv, scopeFaceGray(1)},
	{scope.WeightAxis, scopeFaceGray(1.45)},
}

func scopeFaceGray(shade float32) [3]float32 {
	return [3]float32{GraticuleColor[0] * shade, GraticuleColor[1] * shade, GraticuleColor[2] * shade}
}
