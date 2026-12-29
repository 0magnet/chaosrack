//go:build !linux

package filechooser

import "context"

// Open answers ErrMissing: the portal is Linux's.
func Open(context.Context, Ask) ([]string, error) { return nil, ErrMissing }
