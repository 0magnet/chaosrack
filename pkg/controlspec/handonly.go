package controlspec

import "strings"

// RoomButtons is what the ids of the Measure module's buttons begin with, one of which
// has the speakers play.
const RoomButtons = "room-do-"

// HandOnly reports whether control id is a button that no scene presses.
func HandOnly(id string) bool { return strings.HasPrefix(id, RoomButtons) }
