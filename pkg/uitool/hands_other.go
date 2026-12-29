//go:build !linux && !js

package uitool

import "errors"

func handNativeOpen(string) (handRig, error) {
	return nil, errors.New("the native window is driven on Xvfb, on Linux only")
}
