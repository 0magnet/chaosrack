//go:build (js && canvasonly) || (!js && sceneplayer)

package ssfscript

import "errors"

// The standalone scene player draws no shaders, so its build (the
// sceneplayer tag) leaves goja out and runs no script.
func newEngine(string) (engine, error) {
	return nil, errors.New("script.js: the scene player runs no scripts")
}
