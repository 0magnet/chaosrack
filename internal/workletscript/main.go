// Command workletscript writes Go sound code as the JavaScript an AudioWorklet
// runs, so that the page's audio thread and a native rack have one source.
//
// It knows the part of Go such code is written in: numbers, booleans, arrays
// and slices of them, structs, interfaces, functions and methods, and package
// math. What is left out, and why, is said by the error it stops with.
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	out := flag.String("out", "", "the JavaScript file to write")
	flag.Parse()
	script, err := scriptOf(flag.Args())
	if err == nil {
		err = os.WriteFile(*out, []byte(script), 0o600)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "workletscript:", err)
		os.Exit(1)
	}
}
