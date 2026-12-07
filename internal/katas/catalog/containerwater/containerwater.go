// Package containerwater is the greedy two pointers kata.
package containerwater

// MaxArea returns the most water two lines can hold: max over i < j of (j-i) * min(h[i], h[j]).
// Template: pointers at both ends; always move the shorter line inward because it caps the area.
func MaxArea(heights []int) int {
	best := 0
	l, r := 0, len(heights)-1
	for l < r {
		best = max(best, (r-l)*min(heights[l], heights[r]))
		if heights[l] < heights[r] {
			l++
		} else {
			r--
		}
	}
	return best
}
