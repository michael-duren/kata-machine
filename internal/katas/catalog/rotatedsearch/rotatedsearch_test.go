package rotatedsearch

import "testing"

func TestSearch(t *testing.T) {
	arrays := [][]int{{4, 5, 6, 7, 0, 1, 2}, {1, 2, 3, 4, 5}, {5, 1, 3}, {3, 1}, {1}}
	for _, nums := range arrays {
		for i, v := range nums {
			if got := Search(nums, v); got != i {
				t.Errorf("Search(%v, %d) = %d; want %d", nums, v, got, i)
			}
		}
		if got := Search(nums, 100); got != -1 {
			t.Errorf("Search(%v, 100) = %d; want -1", nums, got)
		}
	}
	for _, v := range []int{3, -1} {
		if got := Search([]int{4, 5, 6, 7, 0, 1, 2}, v); got != -1 {
			t.Errorf("Search([4 5 6 7 0 1 2], %d) = %d; want -1", v, got)
		}
	}
	if got := Search(nil, 1); got != -1 {
		t.Errorf("Search(nil) = %d", got)
	}
}

func TestFindMin(t *testing.T) {
	cases := []struct {
		nums []int
		want int
	}{
		{[]int{3, 4, 5, 1, 2}, 1},
		{[]int{4, 5, 6, 7, 0, 1, 2}, 0},
		{[]int{11, 13, 15, 17}, 11},
		{[]int{2, 1}, 1},
		{[]int{9}, 9},
		{[]int{3, 1, 2}, 1},
		{[]int{2, 3, 1}, 1},
	}
	for _, c := range cases {
		if got := FindMin(c.nums); got != c.want {
			t.Errorf("FindMin(%v) = %d; want %d", c.nums, got, c.want)
		}
	}
}
