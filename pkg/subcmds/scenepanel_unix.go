//go:build unix

package subcmds

import (
	"github.com/0magnet/chaosrack/pkg/rackcanvas"
	"github.com/0magnet/chaosrack/pkg/rackhost"
	"github.com/0magnet/chaosrack/pkg/scene"
)

// scenePanel draws the panel of a rack for a scene that brings it up.
func scenePanel(r *rackhost.Rack, module string) (scene.PanelPaint, error) {
	p, err := rackcanvas.PanelPictureNew(r, module)
	if err != nil {
		return nil, err
	}
	return p.Draw, nil
}
