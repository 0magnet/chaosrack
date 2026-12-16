//go:build !wasip1 && !tinygo

package scenekit

import "embed"

// Source is this package's own source, for a host that builds a scene from
// its Go source with no copy of chaosrack's at hand (pkg/scenebuild). A
// scene is built for wasip1, which leaves this file out.
//
//go:embed *.go synth/*.go
var Source embed.FS
