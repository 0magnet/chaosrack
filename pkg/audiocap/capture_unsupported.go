//go:build !js && ((windows && !amd64 && !arm64) || darwin)

package audiocap

import (
	"fmt"
	"runtime"
)

// start reports that this build cannot capture audio.
func (o Options) start(func([]float32) error) (func(), error) {
	return nil, fmt.Errorf("audio capture is not supported on %s/%s", runtime.GOOS, runtime.GOARCH)
}
