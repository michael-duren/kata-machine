package unionfind

import "testing"

func TestUnionFind(t *testing.T) {
	uf := New(10)
	if uf.Count() != 10 {
		t.Fatalf("Count = %d; want 10", uf.Count())
	}
	merges := []struct {
		a, b int
		want bool
	}{
		{0, 1, true}, {2, 3, true}, {1, 3, true}, {0, 2, false}, {4, 5, true}, {5, 4, false}, {9, 9, false},
	}
	for _, m := range merges {
		if got := uf.Union(m.a, m.b); got != m.want {
			t.Errorf("Union(%d, %d) = %v; want %v", m.a, m.b, got, m.want)
		}
	}
	if uf.Count() != 6 {
		t.Errorf("Count = %d; want 6", uf.Count())
	}
	if !uf.Connected(0, 3) || uf.Connected(0, 4) || !uf.Connected(5, 4) {
		t.Error("Connected gave wrong answers")
	}
	if uf.SizeOf(3) != 4 || uf.SizeOf(5) != 2 || uf.SizeOf(7) != 1 {
		t.Errorf("SizeOf = %d %d %d; want 4 2 1", uf.SizeOf(3), uf.SizeOf(5), uf.SizeOf(7))
	}
	if uf.Find(0) != uf.Find(2) {
		t.Error("Find disagrees within a set")
	}
}

func TestLongChain(t *testing.T) {
	const n = 100000
	uf := New(n)
	for i := 1; i < n; i++ {
		uf.Union(i-1, i)
	}
	if uf.Count() != 1 || !uf.Connected(0, n-1) || uf.SizeOf(0) != n {
		t.Fatal("long chain not merged")
	}
}
