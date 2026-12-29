package videochain

import (
	_ "embed" // the script

	"github.com/0magnet/chaosrack/pkg/tubemagnet"
)

// Script is the effects on a graphics card, as the body of a JavaScript function of a
// canvas and of broadcast, ntsc.Script's function. It answers null where there is no
// WebGL 2, or else a function of a picture, the size to work at, a Step, whether time
// goes on, and the ntsc.Step of the broadcast that brings the picture, or null for none.
// Without a picture it draws the last one again. It answers false for a picture that may
// not be read.
var Script = "const magnetField = `" + tubemagnet.Shader + "`;\n" + chainScript

//go:embed chain.js
var chainScript string
