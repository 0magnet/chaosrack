//go:build js

package videoin

import "errors"

// OpenStill has no file to open in a browser.
func OpenStill(string) (Source, error) {
	return nil, errors.New("no files are read here")
}
