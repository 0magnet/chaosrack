package rackhost

import (
	"encoding/binary"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/0magnet/chaosrack/pkg/linedraw"
)

// E writes what a sweep about Y kept as an STL and an OBJ in the working
// directory, the STL a closed revolution fitted to 100 mm.
func TestPersistExportWritesARevolution(t *testing.T) {
	t.Chdir(t.TempDir())
	r := newRack(t)
	s := &r.scene
	s.mu.Lock()
	p := &s.persist
	p.on, p.epoch = true, time.Now().Add(-2*time.Second)
	// A square's edges, swept about Y: a cylinder.
	fig := &linedraw.Mesh{Vertices: []float32{-1, -1, -1, 1, -1, -1, 1, 1, -1, -1, 1, -1}, Indices: []uint16{0, 1, 1, 2, 2, 3, 3, 0}}
	for k := range 72 {
		p.core.Next(fig, linedraw.Rotation(0, 2*math.Pi*float64(k)/72, 0), float32(k)/60, linedraw.RingCapDefault, 10, 1.0/60)
	}
	s.mu.Unlock()
	r.persistExport(10, 100, "")
	r.mu.Lock()
	saved := r.persistSaved
	r.mu.Unlock()
	if saved == "" {
		t.Fatal("nothing was written")
	}
	stl, err := os.ReadFile(saved) //nolint:gosec // the test's own export
	if err != nil {
		t.Fatal(err)
	}
	n := int(binary.LittleEndian.Uint32(stl[80:84]))
	if n == 0 || len(stl) != 84+50*n {
		t.Fatalf("an STL of %d bytes for %d triangles", len(stl), n)
	}
	obj, err := os.ReadFile(strings.TrimSuffix(saved, ".stl") + ".obj")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(obj), "revolution") {
		t.Errorf("the OBJ's note is not a revolution's: %.80q", obj)
	}
}
