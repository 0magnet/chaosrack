package rackhost

import (
	"crypto/sha256"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"
)

// offlineWith is an offline rack on model with controls set, id then value.
func offlineWith(t testing.TB, model string, sets ...string) *Offline {
	t.Helper()
	o, err := NewOffline(30)
	if err != nil {
		t.Fatal(err)
	}
	o.SeedSet(1)
	if err := o.SelectModel(model); err != nil {
		t.Fatal(err)
	}
	for i := 0; i+1 < len(sets); i += 2 {
		if err := o.Set(sets[i], sets[i+1]); err != nil {
			t.Fatal(sets[i], err)
		}
	}
	return o
}

// framesHash is o's next frames, picture and speakers, as one hash.
func framesHash(t *testing.T, frames int, o *Offline, beside func()) [32]byte {
	t.Helper()
	h := sha256.New()
	for range frames {
		im, l, r, err := o.Frame(160, 120, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		h.Write(im.Px)
		for i := range l {
			h.Write(strconv.AppendFloat(nil, float64(l[i]+r[i]), 'g', -1, 32))
		}
		if beside != nil {
			beside()
		}
	}
	return [32]byte(h.Sum(nil))
}

// Two racks on one model at different settings each draw and sound their own:
// a constant, the integrator and the equations typed into Custom.
func TestTwoRacksKeepTheirOwnConstants(t *testing.T) {
	heard := []string{pinID(0, srcModel), "1", "mo-lvl", "80"}
	rossler := []string{"custom-eq-0", "-y - z", "custom-eq-1", "x + 0.2*y", "custom-eq-2", "0.2 + z*(x - 5.7)"}
	for _, c := range []struct {
		name, model  string
		mine, others []string
	}{
		{"constant", "lorenz", []string{"lorenz-r", "28.5"}, []string{"lorenz-r", "55"}},
		{"integrator", "lorenz", []string{"lorenz-intg", "0"}, []string{"lorenz-intg", "1"}},
		{"map", "clifford", []string{"clifford-a", "-1.5"}, []string{"clifford-a", "-1.2"}},
		{"equations", "custom", rossler, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			mine := append(append([]string(nil), heard...), c.mine...)
			alone := framesHash(t, 6, offlineWith(t, c.model, mine...), nil)
			a := offlineWith(t, c.model, mine...)
			b := offlineWith(t, c.model, append(append([]string(nil), heard...), c.others...)...)
			beside := framesHash(t, 6, a, func() {
				if _, _, _, err := b.Frame(160, 120, nil, nil); err != nil {
					t.Fatal(err)
				}
			})
			if alone != beside {
				t.Error("the rack draws or sounds differently with another beside it")
			}
		})
	}
}

// A rack played live, its speaker, scene, panel and knobs each on a goroutine,
// with another rendering beside it: for the race detector and for deadlocks.
func TestRackLiveBesideARender(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("one thread, which goroutines that never wait do not share")
	}
	r := newRack(t)
	set := func(id, v string) {
		if err := r.Set(id, v); err != nil {
			t.Error(id, err)
		}
	}
	set(pinID(0, srcModel), "1")
	stop := make(chan struct{})
	var wg sync.WaitGroup
	run := func(f func(i int)) {
		wg.Go(func() {
			for i := 0; ; i++ {
				select {
				case <-stop:
					return
				default:
					f(i)
				}
			}
		})
	}
	left, right := make([]float32, 512), make([]float32, 512)
	run(func(int) { r.Fill(left, right) })
	run(func(int) {
		if _, err := r.Scene(60, 40, 1); err != nil {
			t.Error(err)
		}
	})
	run(func(int) { r.Measures() })
	models := []string{"lorenz", "custom", "bifurcation", "poincare", "clifford", "recurrence"}
	run(func(i int) {
		if i%20 == 0 {
			if err := r.ModelSelect(models[i/20%len(models)]); err != nil {
				t.Error(err)
			}
		}
		set("lorenz-r", strconv.Itoa(20+i%9))
		set("lorenz-intg", strconv.Itoa(i/3%2))
		set("custom-rho", strconv.Itoa(i%9))
		set("custom-eq-0", []string{"10*(y - x)", "sigma*(y - x)"}[i%2])
		time.Sleep(time.Millisecond)
	})
	o := offlineWith(t, "custom", "custom-rho", "8")
	run(func(int) {
		if _, _, _, err := o.Frame(60, 40, nil, nil); err != nil {
			t.Error(err)
		}
	})
	time.Sleep(2 * time.Second)
	close(stop)
	wg.Wait()
}
