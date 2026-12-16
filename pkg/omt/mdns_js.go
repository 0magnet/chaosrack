//go:build js

package omt

import "errors"

// mdnsListen has no multicast UDP in a browser.
func mdnsListen() (mdnsTransport, error) {
	return nil, errors.New("omt: no mDNS in a browser")
}
