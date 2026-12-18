//go:build !js && ((windows && !amd64 && !arm64) || (darwin && !cgo))

package audiocap

import (
	"fmt"
	"runtime"
)

// start reports that this build cannot capture audio. On macOS the capture
// needs cgo, so a CGO_ENABLED=0 build (the release's pure binary) lands here.
func (o Options) start(func([]float32) error) (func(), error) {
	if runtime.GOOS == "darwin" {
		return nil, fmt.Errorf("audio capture on macOS needs a cgo build (CGO_ENABLED=1, the chaosrack-gio-darwin release); this binary was built without cgo")
	}
	return nil, fmt.Errorf("audio capture is not supported on %s/%s", runtime.GOOS, runtime.GOARCH)
}
