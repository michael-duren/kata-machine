// Package trappingrain is the two pointers with running maxima kata.
package trappingrain

// Trap returns how much rain water the elevation map holds.
// Template: pointers at both ends with leftMax/rightMax; the side with the smaller max is settled, so add and move it.
func Trap(height []int) int {
	l, r := 0, len(height)-1
	leftMax, rightMax, water := 0, 0, 0
	for l < r {
		if height[l] < height[r] {
			leftMax = max(leftMax, height[l])
			water += leftMax - height[l]
			l++
		} else {
			rightMax = max(rightMax, height[r])
			water += rightMax - height[r]
			r--
		}
	}
	return water
}
