package songdeck

import (
	"math/rand/v2"
	"slices"
	"testing"
)

// shuffleOf is a Shuffle of count songs whose order seed decides, song on on air.
func shuffleOf(count, on int, seed uint64) *Shuffle {
	s := &Shuffle{Pick: rand.New(rand.NewPCG(seed, 1)).IntN} //nolint:gosec // a test's order
	s.Fresh(count, on)
	return s
}

// shuffled is what n turns of Next put on air.
func shuffled(t *testing.T, s *Shuffle, n int) (songs []int) {
	t.Helper()
	for range n {
		i, ok := s.Next()
		if !ok {
			t.Fatalf("nothing after %v", songs)
		}
		s.Heard()
		songs = append(songs, i)
	}
	return songs
}

func TestEverySongComesOnceInARound(t *testing.T) {
	orders := map[string]bool{}
	for seed := range uint64(300) {
		count := 2 + int(seed%5) //nolint:gosec // small
		got := shuffled(t, shuffleOf(count, -1, seed), 6*count)
		for round := range slices.Chunk(got, count) {
			sorted := slices.Sorted(slices.Values(round))
			for i, song := range sorted {
				if song != i {
					t.Fatalf("a round of %d is %v", count, round)
				}
			}
			if count == 4 {
				orders[string([]byte{byte(round[0]), byte(round[1]), byte(round[2]), byte(round[3])})] = true //nolint:gosec // small
			}
		}
		for i := 1; i < len(got); i++ {
			if got[i] == got[i-1] {
				t.Fatalf("song %d comes twice running in %v", got[i], got)
			}
		}
	}
	if len(orders) != 24 {
		t.Errorf("four songs came in %d orders, want all 24", len(orders))
	}
}

func TestVisitsDiffer(t *testing.T) {
	var a, b Shuffle
	a.Fresh(300, -1)
	b.Fresh(300, -1)
	if slices.Equal(shuffled(t, &a, 300), shuffled(t, &b, 300)) {
		t.Error("two visits have one order")
	}
}

func TestPrevGoesBackThroughWhatWasPlayed(t *testing.T) {
	s := shuffleOf(6, -1, 3)
	got := shuffled(t, s, 9)
	for back := 7; back >= -1; back-- {
		if i, ok := s.Prev(); !ok || i != got[max(back, 0)] {
			t.Fatalf("Prev gives %d, want %d of %v", i, got[max(back, 0)], got)
		}
	}
	if again := shuffled(t, s, 8); !slices.Equal(again, got[1:]) {
		t.Errorf("Next then gives %v, want %v", again, got[1:])
	}
}

func TestPrevBeforeAnySongStartsOne(t *testing.T) {
	s := shuffleOf(3, -1, 1)
	if _, ok := s.Prev(); !ok || !s.Begun() {
		t.Error("Prev starts nothing")
	}
}

func TestAPickIsPlayedForThisRound(t *testing.T) {
	for seed := range uint64(50) {
		s := shuffleOf(6, -1, seed)
		got := shuffled(t, s, 2)
		pick := (max(got[0], got[1]) + 1) % 6
		if slices.Contains(got, pick) {
			continue
		}
		s.On(pick)
		got = append(append(got, pick), shuffled(t, s, 3)...)
		slices.Sort(got)
		if !slices.Equal(got, []int{0, 1, 2, 3, 4, 5}) {
			t.Fatalf("with a pick the round is %v", got)
		}
	}
}

func TestAPickAfterPrevLeavesTheWayBack(t *testing.T) {
	s := shuffleOf(9, -1, 5)
	got := shuffled(t, s, 3)
	s.Prev()
	pick := slices.IndexFunc([]int{0, 1, 2, 3}, func(i int) bool { return !slices.Contains(got, i) })
	s.On(pick)
	if i, _ := s.Prev(); i != got[1] {
		t.Errorf("before the pick was %d, want %d", i, got[1])
	}
}

// Turned on while a song plays, the round has that one played.
func TestARoundGoesOnFromTheSongOnAir(t *testing.T) {
	for seed := range uint64(50) {
		s := shuffleOf(5, 2, seed)
		if got := shuffled(t, s, 4); slices.Contains(got[:4], 2) {
			t.Fatalf("song 2 was on air, and comes again in %v", got)
		}
		s = shuffleOf(5, 0, seed)
		s.On(1)
		s.Round()
		if got := shuffled(t, s, 1); got[0] == 1 {
			t.Fatal("a round begins with the song on air")
		}
		s.Prev()
		if i, _ := s.Prev(); i != 0 {
			t.Fatalf("what was played before the round is lost: %d", i)
		}
	}
}

func TestOneSongAndNone(t *testing.T) {
	if got := shuffled(t, shuffleOf(1, -1, 1), 3); !slices.Equal(got, []int{0, 0, 0}) {
		t.Errorf("one song goes %v", got)
	}
	for _, s := range []*Shuffle{{}, shuffleOf(0, -1, 1), shuffleOf(0, 3, 1)} {
		_, next := s.Next()
		_, prev := s.Prev()
		_, dead := s.Dead()
		if next || prev || dead || s.Begun() {
			t.Error("a song comes from an empty dial")
		}
	}
}

// deadRun is what is tried from song first on until one of good plays, and
// whether one did.
func deadRun(t *testing.T, s *Shuffle, first int, good ...int) (tried []int, ok bool) {
	t.Helper()
	i, ok := first, true
	for ok && !slices.Contains(good, i) {
		if tried = append(tried, i); len(tried) > 100 {
			t.Fatal("it spins")
		}
		i, ok = s.Dead()
	}
	return append(tried, i), ok
}

func TestSongsThatDoNotPlay(t *testing.T) {
	for seed := range uint64(100) {
		s := shuffleOf(6, -1, seed)
		first, _ := s.Next()
		tried, ok := deadRun(t, s, first)
		slices.Sort(tried[:len(tried)-1])
		if ok || !slices.Equal(tried[:len(tried)-1], []int{0, 1, 2, 3, 4, 5}) {
			t.Fatalf("with none that plays it tried %v, going on %v", tried, ok)
		}
		// A hand tries them all again.
		if first, ok = s.Next(); !ok {
			t.Fatal("Next gives nothing once all have failed")
		}
		// The one that plays is come to each time, and Prev knows of no other.
		for range 4 {
			if _, ok := deadRun(t, s, first, 4); !ok {
				t.Fatal("it stops with one that plays")
			}
			s.Heard()
			if i, ok := s.Prev(); !ok || i != 4 {
				t.Fatalf("Prev gives %d", i)
			}
			first, _ = s.Next()
		}
	}
}

func TestADeadSongIsPassedTheWayTheHandWent(t *testing.T) {
	s := shuffleOf(8, -1, 2)
	got := shuffled(t, s, 5)
	s.Prev()
	if i, ok := s.Dead(); !ok || i != got[2] {
		t.Errorf("back past a dead song is %d, want %d of %v", i, got[2], got)
	}
	if i, _ := s.Next(); i != got[4] {
		t.Errorf("Next is %d, want %d of %v", i, got[4], got)
	}
	s.Prev()
	s.Prev()
	s.Prev() // the first of all
	if i, ok := s.Dead(); !ok || i != got[1] {
		t.Errorf("past a dead first song is %d, want %d of %v", i, got[1], got)
	}
}

// Songs that do not play are left out of the rounds and change nothing else.
func TestRoundsHoldAmongSongsThatDoNotPlay(t *testing.T) {
	for seed := range uint64(500) {
		s := shuffleOf(5, -1, seed)
		var heard []int
		for i, ok := s.Next(); len(heard) < 12; {
			if !ok {
				t.Fatalf("it stops after %v", heard)
			}
			if i == 1 || i == 3 {
				i, ok = s.Dead()
				continue
			}
			s.On(i) // as the Radio says each time
			s.Heard()
			heard = append(heard, i)
			i, ok = s.Next()
		}
		for round := range slices.Chunk(heard, 3) {
			if !slices.Equal(slices.Sorted(slices.Values(round)), []int{0, 2, 4}) {
				t.Fatalf("seed %d: a round has %v of %v", seed, round, heard)
			}
		}
		if len(slices.Compact(slices.Clone(heard))) != len(heard) {
			t.Fatalf("a song comes twice running in %v", heard)
		}
	}
}
