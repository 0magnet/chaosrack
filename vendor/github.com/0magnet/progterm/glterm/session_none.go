//go:build !unix && !js

package glterm

import "io"

// TabStream is a tab's terminal, which there is none of on this system. The type
// is here for Options.
type TabStream struct{}

// Read is at its end.
func (*TabStream) Read([]byte) (int, error) { return 0, io.EOF }

// Write has nowhere to write to.
func (*TabStream) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
