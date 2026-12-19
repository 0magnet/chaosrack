package sceneplayer

import "embed"

// Empty on Android, which carries no copy of the player: scene export is a
// desktop command.
var files embed.FS
