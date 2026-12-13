//go:build !android && !js

package wasmfetch

// appBundle is only on Android. Elsewhere the bundle is embedded or fetched.
func appBundle() (Bundle, error) { return nil, errNoApp }
