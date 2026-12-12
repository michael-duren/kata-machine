package knapsack

import "testing"

func TestKnapsack(t *testing.T) {
	cases := []struct {
		w, v     []int
		cap, out int
	}{
		{[]int{1, 3, 4, 5}, []int{1, 4, 5, 7}, 7, 9},
		{[]int{10, 20, 30}, []int{60, 100, 120}, 50, 220},
		{[]int{5}, []int{10}, 4, 0},
		{[]int{1, 1, 1}, []int{10, 20, 30}, 2, 50},
		{nil, nil, 10, 0},
		{[]int{5}, []int{10}, 10, 10},
	}
	for _, c := range cases {
		if got := Knapsack(c.w, c.v, c.cap); got != c.out {
			t.Errorf("Knapsack(%v, %v, %d) = %d; want %d", c.w, c.v, c.cap, got, c.out)
		}
	}
}

func TestCanPartition(t *testing.T) {
	cases := []struct {
		nums []int
		want bool
	}{
		{[]int{1, 5, 11, 5}, true},
		{[]int{1, 2, 3, 5}, false},
		{[]int{2, 2}, true},
		{[]int{1}, false},
		{[]int{1, 2, 5}, false},
		{[]int{3, 3, 3, 4, 5}, true},
	}
	for _, c := range cases {
		if got := CanPartition(c.nums); got != c.want {
			t.Errorf("CanPartition(%v) = %v; want %v", c.nums, got, c.want)
		}
	}
}
