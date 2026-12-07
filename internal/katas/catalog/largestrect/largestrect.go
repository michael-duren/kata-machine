// Package largestrect is the monotonic stack for nearest smaller elements kata.
package largestrect

// LargestRectangle returns the area of the largest rectangle in a histogram of unit-width bars.
// Template: increasing stack of indices; when a bar is popped, its width spans from the new top+1 to i-1.
func LargestRectangle(heights []int) int {
	best := 0
	var stack []int
	for i := 0; i <= len(heights); i++ {
		h := 0
		if i < len(heights) {
			h = heights[i]
		}
		for len(stack) > 0 && heights[stack[len(stack)-1]] >= h {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			left := -1
			if len(stack) > 0 {
				left = stack[len(stack)-1]
			}
			best = max(best, heights[top]*(i-left-1))
		}
		stack = append(stack, i)
	}
	return best
}
