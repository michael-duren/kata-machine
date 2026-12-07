package fenwick

import (
	"math/rand/v2"
	"testing"
)

func TestFenwick(t *testing.T) {
	const n = 64
	f := New(n)
	ref := make([]int, n)
	r := rand.New(rand.NewPCG(9, 10))
	for range 500 {
		i, d := r.IntN(n), r.IntN(21)-10
		f.Add(i, d)
		ref[i] += d
		l := r.IntN(n)
		rr := l + r.IntN(n-l)
		want := 0
		for k := l; k <= rr; k++ {
			want += ref[k]
		}
		if got := f.RangeSum(l, rr); got != want {
			t.Fatalf("RangeSum(%d, %d) = %d; want %d", l, rr, got, want)
		}
		prefix := 0
		for k := 0; k <= rr; k++ {
			prefix += ref[k]
		}
		if got := f.PrefixSum(rr); got != prefix {
			t.Fatalf("PrefixSum(%d) = %d; want %d", rr, got, prefix)
		}
	}
}
