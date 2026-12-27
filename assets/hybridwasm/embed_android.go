package hybridwasm

import "embed"

// Empty on Android: the app fetches the build when /hybrid/ is first opened.
var files embed.FS
