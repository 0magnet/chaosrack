//go:build !linux

package rackosc

import "net"

// Elsewhere the errors do not say which address they are about, so a
// follower stays until it unfollows.
func unreachableAsk(*net.UDPConn) {}

func unreachable(*net.UDPConn) []*net.UDPAddr { return nil }

func unreachableError(error) bool { return false }
