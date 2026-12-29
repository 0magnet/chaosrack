package dla

import (
	"testing"
	"time"
)

func BenchmarkCluster(b *testing.B) {
	for _, s := range []Settings{{Stick: 1}, {Stick: 1, Space: true}, {Stick: 0.05}, {Stick: 0.05, Space: true}} {
		b.Run("", func(b *testing.B) {
			c := Cluster{Want: CountMax}
			for i := range b.N {
				s.Throw = i
				c.Begin(s)
				c.Work(time.Hour)
			}
		})
	}
}
