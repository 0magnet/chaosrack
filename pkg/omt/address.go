// MIT License
//
// Copyright (c) 2025 Open Media Transport Contributors
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// Ported to Go from libomtnet: OMTAddress.cs, server/OMTDiscoveryServer.cs
// and server/OMTDiscoveryClient.cs.

package omt

import (
	"bufio"
	"context"
	"encoding/xml"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// fullNameMax is MAX_FULLNAME_LENGTH (OMTAddress.cs:40), a DNS label.
const fullNameMax = 63

// Hostname is the machine name in a full name: the host name in upper
// case (linux/LinuxPlatform.cs:43-56).
func Hostname() string {
	h, err := os.Hostname()
	if err != nil || h == "" {
		h = "localhost"
	}
	return strings.ToUpper(h)
}

// AddressFullName is "MACHINE (Name)", the name shortened to fit 63 bytes
// (OMTAddress.cs:63 LimitNameLength).
func AddressFullName(machine, name string) string {
	full := machine + " (" + name + ")"
	if over := len(full) - fullNameMax; over > 0 && over < len(name) {
		name = strings.TrimSpace(name[:len(name)-over])
		full = machine + " (" + name + ")"
	}
	return full
}

// AddressSplit is a full name's machine and name (OMTAddress.cs Create).
func AddressSplit(fullName string) (machine, name string, ok bool) {
	i := strings.IndexByte(fullName, '(')
	if i < 0 || !strings.Contains(fullName, ")") {
		return "", "", false
	}
	return strings.TrimSpace(fullName[:i]), strings.TrimSuffix(fullName[i+1:], ")"), true
}

// addressXML is an OMTAddress element (OMTAddress.cs:251 ToXML). The
// addresses are IPAddress elements, not Address as PROTOCOL.md has them.
type addressXML struct {
	XMLName   xml.Name `xml:"OMTAddress"`
	Name      string   `xml:"Name"`
	Port      int      `xml:"Port"`
	Removed   string   `xml:"Removed,omitempty"`
	Addresses []string `xml:"Addresses>IPAddress"`
}

// ipText is an address as .NET writes it: IPv4 as IPv4-mapped IPv6, as
// OMTAddress.AddAddress stores it (OMTAddress.cs:74-84).
func ipText(ip net.IP) string {
	if v4 := ip.To4(); v4 != nil {
		return "::ffff:" + v4.String()
	}
	return ip.String()
}

func addressMarshal(s Source, removed bool) string {
	a := addressXML{Name: s.Name, Port: s.Port}
	if removed {
		a.Removed = "True"
	}
	for _, ip := range s.Addresses {
		a.Addresses = append(a.Addresses, ipText(ip))
	}
	b, _ := xml.Marshal(a) //nolint:errcheck // strings and ints always marshal
	return string(b)
}

func addressUnmarshal(s string) (Source, bool, bool) {
	var a addressXML
	if xml.Unmarshal([]byte(s), &a) != nil || a.Name == "" {
		return Source{}, false, false
	}
	src := Source{Name: a.Name, Port: a.Port}
	for _, t := range a.Addresses {
		if ip := net.ParseIP(t); ip != nil {
			src.Addresses = append(src.Addresses, ip)
		}
	}
	return src, strings.EqualFold(a.Removed, "true"), true
}

// DiscoveryServer is the discovery server: clients register their sources
// and hear every source, the address each was registered from taking the
// place of the ones its client sent (OMTDiscoveryServer.cs:178-230).
type DiscoveryServer struct {
	l  net.Listener
	mu sync.Mutex
	// entries by full name and port, each with the connection it came on.
	entries map[string]discoveryEntry
	conns   map[net.Conn]*discoveryConn
	wg      sync.WaitGroup
}

type discoveryEntry struct {
	src  Source
	conn net.Conn
}

type discoveryConn struct {
	mu         sync.Mutex
	w          *bufio.Writer
	subscribed bool
}

func (c *discoveryConn) send(x string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, _ = c.w.Write(metadataFrame(x)) //nolint:errcheck // a broken connection fails its reader, which drops it
	_ = c.w.Flush()                    //nolint:errcheck // a broken connection fails its reader, which drops it
}

// DiscoveryServe serves discovery on l, port 6399 by default, until closed.
func DiscoveryServe(l net.Listener) *DiscoveryServer {
	s := &DiscoveryServer{l: l, entries: map[string]discoveryEntry{}, conns: map[net.Conn]*discoveryConn{}}
	s.wg.Go(func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			s.wg.Go(func() { s.serve(conn) })
		}
	})
	return s
}

func entryKey(s Source) string { return s.Name + "\x00" + strconv.Itoa(s.Port) }

func (s *DiscoveryServer) broadcast(x string) {
	for _, c := range s.conns {
		if c.subscribed {
			c.send(x)
		}
	}
}

func (s *DiscoveryServer) serve(conn net.Conn) {
	dc := &discoveryConn{w: bufio.NewWriter(conn)}
	s.mu.Lock()
	s.conns[conn] = dc
	s.mu.Unlock()
	// As OMTSend.OnAccept, the tally first.
	dc.send(commandTallyNone)
	defer func() {
		_ = conn.Close() //nolint:errcheck // closing on the way out
		s.mu.Lock()
		delete(s.conns, conn)
		for k, e := range s.entries {
			if e.conn == conn {
				delete(s.entries, k)
				s.broadcast(addressMarshal(e.src, true))
			}
		}
		s.mu.Unlock()
	}()
	from := net.IP(nil)
	if a, ok := conn.RemoteAddr().(*net.TCPAddr); ok {
		from = a.IP
	}
	r := bufio.NewReader(conn)
	var f Frame
	var buf []byte
	for {
		var err error
		if buf, err = FrameRead(r, &f, buf); err != nil {
			return
		}
		if f.Type != FrameMetadata {
			continue
		}
		x := MetadataText(f.Data)
		s.mu.Lock()
		if x == commandSubscribeMetadata && !dc.subscribed {
			// Everything known so far, which libomtnet sends on connecting
			// and a client not yet subscribed then misses.
			dc.subscribed = true
			for _, e := range s.entries {
				dc.send(addressMarshal(e.src, false))
			}
		} else if src, removed, ok := addressUnmarshal(x); ok {
			key := entryKey(src)
			e, known := s.entries[key]
			switch {
			case !known && !removed:
				src.Addresses = nil
				if from != nil {
					src.Addresses = []net.IP{from}
				}
				s.entries[key] = discoveryEntry{src, conn}
				s.broadcast(addressMarshal(src, false))
			case known && removed:
				delete(s.entries, key)
				s.broadcast(addressMarshal(e.src, true))
			}
		}
		s.mu.Unlock()
	}
}

// Close stops the server.
func (s *DiscoveryServer) Close() error {
	err := s.l.Close()
	s.mu.Lock()
	for c := range s.conns {
		_ = c.Close() //nolint:errcheck // closing on the way out
	}
	s.mu.Unlock()
	s.wg.Wait()
	return err
}

// DiscoveryClient registers sources with a discovery server and hears the
// server's (OMTDiscoveryClient.cs).
type DiscoveryClient struct {
	conn net.Conn
	dc   *discoveryConn
	mu   sync.Mutex
	srcs map[string]Source
	done chan struct{}
}

// DiscoveryConnect connects to a discovery server at host:port.
func DiscoveryConnect(ctx context.Context, address string) (*DiscoveryClient, error) {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	c := &DiscoveryClient{conn: conn, dc: &discoveryConn{w: bufio.NewWriter(conn)}, srcs: map[string]Source{}, done: make(chan struct{})}
	c.dc.send(commandSubscribeMetadata)
	go c.read()
	return c, nil
}

func (c *DiscoveryClient) read() {
	defer close(c.done)
	r := bufio.NewReader(c.conn)
	var f Frame
	var buf []byte
	for {
		var err error
		if buf, err = FrameRead(r, &f, buf); err != nil {
			return
		}
		if f.Type != FrameMetadata {
			continue
		}
		src, removed, ok := addressUnmarshal(MetadataText(f.Data))
		if !ok {
			continue
		}
		c.mu.Lock()
		if removed {
			delete(c.srcs, entryKey(src))
		} else {
			c.srcs[entryKey(src)] = src
		}
		c.mu.Unlock()
	}
}

// Register tells the server of a source of this machine.
func (c *DiscoveryClient) Register(fullName string, port int) {
	c.dc.send(addressMarshal(Source{Name: fullName, Port: port, Addresses: []net.IP{net.IPv4(127, 0, 0, 1)}}, false))
}

// Deregister tells the server a source is gone.
func (c *DiscoveryClient) Deregister(fullName string, port int) {
	c.dc.send(addressMarshal(Source{Name: fullName, Port: port}, true))
}

// Sources are the sources the server has told of, by name.
func (c *DiscoveryClient) Sources() []Source {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Source, 0, len(c.srcs))
	for _, s := range c.srcs {
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Close disconnects, and the server forgets this client's sources.
func (c *DiscoveryClient) Close() error {
	err := c.conn.Close()
	<-c.done
	return err
}
