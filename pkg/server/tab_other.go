//go:build !unix && !js

package server

import (
	"context"

	"github.com/0magnet/chaosrack/pkg/rackhost"
)

// panelInTab reports false: there is no progterm window here.
func panelInTab(context.Context, *rackhost.Rack) (bool, error) { return false, nil }
