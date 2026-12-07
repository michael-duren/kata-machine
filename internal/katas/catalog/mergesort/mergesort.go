// Package mergesort is the divide-and-conquer merge sort kata.
package mergesort

// MergeSort returns a new ascending slice and leaves nums unchanged.
// Template: base case len <= 1; sort halves recursively; merge with two indices, then append leftovers.
func MergeSort(nums []int) []int {
	if len(nums) <= 1 {
		return append([]int{}, nums...)
	}
	mid := len(nums) / 2
	left, right := MergeSort(nums[:mid]), MergeSort(nums[mid:])
	out := make([]int, 0, len(nums))
	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if left[i] <= right[j] {
			out = append(out, left[i])
			i++
		} else {
			out = append(out, right[j])
			j++
		}
	}
	out = append(out, left[i:]...)
	return append(out, right[j:]...)
}

// CountInversions returns the number of pairs i < j with nums[i] > nums[j], counted during the merge step.
func CountInversions(nums []int) int {
	buf := append([]int{}, nums...)
	var sortCount func(a []int) int
	sortCount = func(a []int) int {
		if len(a) <= 1 {
			return 0
		}
		mid := len(a) / 2
		count := sortCount(a[:mid]) + sortCount(a[mid:])
		merged := make([]int, 0, len(a))
		i, j := 0, mid
		for i < mid && j < len(a) {
			if a[i] <= a[j] {
				merged = append(merged, a[i])
				i++
			} else {
				merged = append(merged, a[j])
				count += mid - i
				j++
			}
		}
		merged = append(merged, a[i:mid]...)
		merged = append(merged, a[j:]...)
		copy(a, merged)
		return count
	}
	return sortCount(buf)
}
