//go:build !android

package sceneplayer

import "embed"

// Everything here, because an embed pattern that matches no file does not
// compile and the build is not always here to be matched.
//
//go:embed *
var files embed.FS
