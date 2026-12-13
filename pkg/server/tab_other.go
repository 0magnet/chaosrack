//go:build !unix && !js

package server

import "context"

// TabRack reports false: there is no progterm window here.
func TabRack(context.Context) (bool, error) { return false, nil }
