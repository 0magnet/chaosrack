// Package filechooser has the desktop ask for files, by the file chooser of
// xdg-desktop-portal.
package filechooser

import "errors"

// ErrMissing is that this desktop has no file chooser that a program can call.
var ErrMissing = errors.New("no file chooser on this desktop")

// Ask is what is asked for.
type Ask struct {
	Title string
	// Folder asks for one folder, and else for one file or several.
	Folder bool
	// Kinds are the media types offered, as audio/*, under the name KindsName.
	KindsName string
	Kinds     []string
}
