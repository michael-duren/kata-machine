package medianstream

import "testing"

func TestMedian(t *testing.T) {
	m := New()
	steps := []struct {
		add  int
		want float64
	}{
		{5, 5}, {15, 10}, {1, 5}, {3, 4}, {8, 5}, {7, 6}, {9, 7}, {10, 7.5}, {20, 8}, {19, 8.5},
	}
	for _, s := range steps {
		m.Add(s.add)
		if got := m.Median(); got != s.want {
			t.Fatalf("after Add(%d) Median = %v; want %v", s.add, got, s.want)
		}
	}
}

func TestNegatives(t *testing.T) {
	m := New()
	for _, v := range []int{-1, -2, -3, -4, -5} {
		m.Add(v)
	}
	if got := m.Median(); got != -3 {
		t.Fatalf("Median = %v; want -3", got)
	}
}
