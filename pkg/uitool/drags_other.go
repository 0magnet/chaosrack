//go:build !linux && !js

package uitool

func (d *dragsCheck) nativeDotDragged(string) error { return errDragsNoWindow }
