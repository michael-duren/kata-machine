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
