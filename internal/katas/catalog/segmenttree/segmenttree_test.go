package segmenttree

import (
	"math/rand/v2"
	"testing"
)

func TestSegmentTree(t *testing.T) {
	for _, n := range []int{1, 2, 7, 33} {
		r := rand.New(rand.NewPCG(uint64(n), 11))
		ref := make([]int, n)
		for i := range ref {
			ref[i] = r.IntN(100) - 50
		}
		s := New(append([]int(nil), ref...))
		for range 300 {
			if r.IntN(2) == 0 {
				i, v := r.IntN(n), r.IntN(100)-50
				s.Update(i, v)
				ref[i] = v
			}
			l := r.IntN(n)
			rr := l + r.IntN(n-l)
			want := 0
			for k := l; k <= rr; k++ {
				want += ref[k]
			}
			if got := s.Query(l, rr); got != want {
				t.Fatalf("n=%d Query(%d, %d) = %d; want %d", n, l, rr, got, want)
			}
		}
	}
}
