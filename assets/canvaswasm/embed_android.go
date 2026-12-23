package canvaswasm

import "embed"

// Empty on Android: the app fetches the build when /canvas/ is first opened.
var files embed.FS
