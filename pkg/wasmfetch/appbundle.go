//go:build !js

package wasmfetch

import (
	"archive/zip"
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

// errNoApp is appBundle outside an app package.
var errNoApp = errors.New("not an app package")

// AppAsset is where the Android build keeps the bundle in its APK, stored
// once for all architectures (see android-apk in the Makefile).
const AppAsset = "assets/chaosrack-wasm.tar.gz"

// apkPath is the APK the app runs from, read from /proc/self/maps: the
// system maps base.apk into every app process. Empty when there is none.
func apkPath(maps io.Reader) string {
	s := bufio.NewScanner(maps)
	for s.Scan() {
		f := strings.Fields(s.Text())
		if len(f) >= 6 && strings.HasSuffix(f[len(f)-1], "/base.apk") {
			return f[len(f)-1]
		}
	}
	return ""
}

// zipBundle is the bundle stored as AppAsset in the APK at path.
func zipBundle(path string) (Bundle, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil, err
	}
	defer zr.Close() //nolint:errcheck // read only
	f, err := zr.Open(AppAsset)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	defer f.Close() //nolint:errcheck // read only
	return Read(f)
}
