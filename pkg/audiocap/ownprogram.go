//go:build !js && !windows && !darwin

package audiocap

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// programAt is the program at the other end of a connection from addr on this
// machine, as the path of its file, or "" when that cannot be seen: on a
// system without Linux's /proc, or for another user's program.
func programAt(addr string) string {
	_, p, err := net.SplitHostPort(addr)
	if err != nil {
		return ""
	}
	port, err := strconv.ParseUint(p, 10, 16)
	if err != nil {
		return ""
	}
	sockets := map[string]bool{}
	for _, table := range []string{"tcp", "tcp6", "udp", "udp6"} {
		b, err := os.ReadFile("/proc/net/" + table) //nolint:gosec // one of the four above
		if err != nil {
			continue
		}
		for _, inode := range socketsOn(string(b), uint16(port)) {
			sockets["socket:["+inode+"]"] = true
		}
	}
	if len(sockets) == 0 {
		return ""
	}
	open, err := filepath.Glob("/proc/[0-9]*/fd/*")
	if err != nil {
		return ""
	}
	for _, fd := range open {
		if to, err := os.Readlink(fd); err == nil && sockets[to] {
			return programOf(strings.Split(fd, "/")[2])
		}
	}
	return ""
}

// socketsOn is the inodes of the sockets bound to port in one of /proc/net's
// tables (proc_net(5)): the second field is the local address and port in hex,
// the tenth the inode.
func socketsOn(table string, port uint16) []string {
	var inodes []string
	for _, line := range strings.Split(table, "\n") {
		f := strings.Fields(line)
		if len(f) < 10 {
			continue
		}
		_, hex, ok := strings.Cut(f[1], ":")
		if n, err := strconv.ParseUint(hex, 16, 16); ok && err == nil && n == uint64(port) && f[9] != "0" {
			inodes = append(inodes, f[9])
		}
	}
	return inodes
}

// programOf is the path of the file process runs, or "".
func programOf(process string) string {
	if _, err := strconv.Atoi(process); err != nil {
		return ""
	}
	path, err := os.Readlink("/proc/" + process + "/exe")
	if err != nil {
		return ""
	}
	return strings.TrimSuffix(path, " (deleted)") // it was updated as it ran
}
