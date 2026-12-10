// Command chaosrack-gio is chaosrack's rack in a native window drawn with
// Gio: the rack engine itself (pkg/rackhost), heard on this machine's
// speakers, with every module laid out in its bay and every control drawn
// from the panel's atlas. Drag a knob, wheel it, or press a switch, and the
// rack's parameter moves. The model is drawn on the CPU in a pane over the
// rack. Close the window or press Q to quit.
//
// `chaosrack-gio preview` opens the older knob-grid preview instead, whose
// dials sweep on their own.
//
// It is a module of its own so that chaosrack's default build stays pure
// Go: Gio's window needs cgo on Linux.
package main
