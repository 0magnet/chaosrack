// Command chaosrack-gio opens an experimental native preview of chaosrack's
// panel drawn with Gio: the rack's dials from the committed catalog, each
// with its legend, LED ring and readout, sweeping on their own. Close the
// window or press Q to quit. It is a module of its own so that chaosrack's
// default build stays pure Go: Gio's window needs cgo on Linux.
package main
