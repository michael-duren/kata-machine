// Package threesum is the sort-then-two-pointers kata.
package threesum

import "slices"

// ThreeSum returns every unique triplet summing to zero; each triplet ascending, the list in lexicographic order.
// Template: sort, fix i, run two pointers on the rest, and skip duplicates at every level.
func ThreeSum(nums []int) [][]int {
	nums = slices.Clone(nums)
	slices.Sort(nums)
	out := [][]int{}
	for i := 0; i < len(nums)-2; i++ {
		if i > 0 && nums[i] == nums[i-1] {
			continue
		}
		l, r := i+1, len(nums)-1
		for l < r {
			s := nums[i] + nums[l] + nums[r]
			switch {
			case s < 0:
				l++
			case s > 0:
				r--
			default:
				out = append(out, []int{nums[i], nums[l], nums[r]})
				for l < r && nums[l] == nums[l+1] {
					l++
				}
				for l < r && nums[r] == nums[r-1] {
					r--
				}
				l++
				r--
			}
		}
	}
	return out
}
