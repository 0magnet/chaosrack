//go:build gio && cgo && unix && !js && !android

package commands

// micPermissionAskSet does nothing where an app records with no asking.
func micPermissionAskSet() {}
