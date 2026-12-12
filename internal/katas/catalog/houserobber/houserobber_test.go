package houserobber

import "testing"

func TestRob(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{1, 2, 3, 1}, 4},
		{[]int{2, 7, 9, 3, 1}, 12},
		{[]int{2, 1, 1, 2}, 4},
		{[]int{5}, 5},
		{nil, 0},
		{[]int{2, 1}, 2},
		{[]int{1, 2}, 2},
		{[]int{2, 3, 2}, 4},
		{[]int{1, 3, 1, 3, 100}, 103},
		{[]int{0, 0, 0}, 0},
	}
	for _, c := range cases {
		if got := Rob(c.nums); got != c.want {
			t.Errorf("Rob(%v) = %d; want %d", c.nums, got, c.want)
		}
	}
}

func TestRobCircle(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{2, 3, 2}, 3},
		{[]int{1, 2, 3, 1}, 4},
		{[]int{1, 2, 3}, 3},
		{[]int{7}, 7},
		{nil, 0},
		{[]int{2, 3}, 3},
		{[]int{3, 2}, 3},
		{[]int{5, 1, 1, 5}, 6},
		{[]int{2, 1, 1, 2}, 3},
		{[]int{1, 3, 1, 3, 100}, 103},
		{[]int{100, 3, 1, 3, 1}, 103},
		{[]int{200, 3, 140, 20, 10}, 340},
		{[]int{0, 0, 0}, 0},
		{[]int{1, 2, 3, 4, 5, 1, 2, 3, 4, 5}, 16},
	}
	for _, c := range cases {
		if got := RobCircle(c.nums); got != c.want {
			t.Errorf("RobCircle(%v) = %d; want %d", c.nums, got, c.want)
		}
	}
}

func TestClimbStairs(t *testing.T) {
	want := []int{1, 1, 2, 3, 5, 8, 13}
	for n, w := range want {
		if got := ClimbStairs(n); got != w {
			t.Errorf("ClimbStairs(%d) = %d; want %d", n, got, w)
		}
	}
	if got := ClimbStairs(45); got != 1836311903 {
		t.Errorf("ClimbStairs(45) = %d", got)
	}
}
