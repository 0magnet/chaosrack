package rackhost

import (
	"math/rand/v2"
	"sync"
)

// chance is a rack's own source of chance. What a rack picks at random (a
// jam's hops, the rain on the water, the games' serves, the morph's paths)
// draws from it, so an offline render given a seed (Offline.SeedSet) draws
// the same each time.
type chance struct {
	mu sync.Mutex
	r  *rand.Rand
}

func newChance() *chance {
	return &chance{r: rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))} //nolint:gosec // a show, not a secret
}

// Float64 is a number from 0 up to 1.
func (c *chance) Float64() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.r.Float64()
}

// Float32 is a number from 0 up to 1.
func (c *chance) Float32() float32 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.r.Float32()
}

// seedSet starts it again from seed.
func (c *chance) seedSet(seed uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.r = rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15)) //nolint:gosec // a show, not a secret
}
