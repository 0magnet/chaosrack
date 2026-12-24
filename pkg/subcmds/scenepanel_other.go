//go:build !js && !unix

package subcmds

import "github.com/0magnet/chaosrack/pkg/scene"

// scenePanel is nothing here: the panel's drawing needs a terminal library
// that is for Unix, and a scene that brings the panel up is drawn alone.
var scenePanel scene.PanelPaintNew
