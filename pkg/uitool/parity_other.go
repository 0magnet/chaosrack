//go:build !linux && !js

package uitool

import "errors"

// parityNativeCapture needs Xvfb, so a Linux host.
func parityNativeCapture(string, *parityPage) (*parityPanel, error) {
	return nil, errors.New("parity runs the native rack on Xvfb, on Linux only")
}
