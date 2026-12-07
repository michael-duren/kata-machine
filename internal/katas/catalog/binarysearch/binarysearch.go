// Package binarysearch is the classic closed-interval binary search kata.
package binarysearch

// Search returns the index of target in ascending nums, or -1.
// Template: lo, hi := 0, n-1; for lo <= hi { mid := lo + (hi-lo)/2; ... lo = mid+1 or hi = mid-1 }.
func Search(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		switch {
		case nums[mid] == target:
			return mid
		case nums[mid] < target:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return -1
}

// SearchMatrix reports whether target is in a matrix whose rows, read in order, form one ascending list.
// Treat the grid as a flat array of length rows*cols: index i maps to grid[i/cols][i%cols].
func SearchMatrix(grid [][]int, target int) bool {
	if len(grid) == 0 || len(grid[0]) == 0 {
		return false
	}
	cols := len(grid[0])
	lo, hi := 0, len(grid)*cols-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		v := grid[mid/cols][mid%cols]
		switch {
		case v == target:
			return true
		case v < target:
			lo = mid + 1
		default:
			hi = mid - 1
		}
	}
	return false
}
