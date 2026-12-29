//go:build gio && !js && !android

package giowasm

import "embed"

// Everything here, because an embed pattern that matches no file does not
// compile and the build is not always here to be matched.
//
//go:embed *
var files embed.FS
