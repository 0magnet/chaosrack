package wasmfetch

import (
	"fmt"
	"os"
)

// appBundle is the bundle in the APK this app runs from.
func appBundle() (Bundle, error) {
	maps, err := os.Open("/proc/self/maps")
	if err != nil {
		return nil, err
	}
	defer maps.Close() //nolint:errcheck // read only
	path := apkPath(maps)
	if path == "" {
		return nil, fmt.Errorf("%w: no base.apk is mapped", errNoApp)
	}
	return zipBundle(path)
}
