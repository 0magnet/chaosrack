//go:build !sceneplayer && !(js && canvasonly)

package ssfscript

import _ "embed" // api.js

// api is the SSF script API, run before the scene's script.
//
//go:embed api.js
var api string

// glue keeps the API's step function under a name of its own, before the
// scene's script runs.
const glue = `
var __ssfStepBound = __ssfStep;
`

// source is the whole program an engine runs: the API, then the scene's
// script.
func source(script string) string {
	return api + "\n" + glue + "\n" + script + "\n"
}
