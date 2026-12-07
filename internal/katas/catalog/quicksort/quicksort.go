// Package quicksort is the in-place partition sort kata.
package quicksort

// QuickSort sorts nums ascending in place.
// Template: partition around a pivot (Lomuto: pivot = last, i tracks the < pivot zone), recurse on both sides.
func QuickSort(nums []int) {
	if len(nums) <= 1 {
		return
	}
	nums[len(nums)/2], nums[len(nums)-1] = nums[len(nums)-1], nums[len(nums)/2]
	p := Partition(nums)
	QuickSort(nums[:p])
	QuickSort(nums[p+1:])
}

// Partition uses the last element as pivot, rearranges nums so smaller values precede it, and returns its final index.
func Partition(nums []int) int {
	pivot := nums[len(nums)-1]
	i := 0
	for j := 0; j < len(nums)-1; j++ {
		if nums[j] < pivot {
			nums[i], nums[j] = nums[j], nums[i]
			i++
		}
	}
	nums[i], nums[len(nums)-1] = nums[len(nums)-1], nums[i]
	return i
}
