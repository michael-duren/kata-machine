// Package slidingmax is the monotonic deque kata.
package slidingmax

// MaxSlidingWindow returns the maximum of every window of size k; it assumes 1 <= k <= len(nums).
// Template: deque of indices with decreasing values; drop the front once it leaves the window, pop smaller backs.
func MaxSlidingWindow(nums []int, k int) []int {
	var dq, out []int
	for i, v := range nums {
		if len(dq) > 0 && dq[0] <= i-k {
			dq = dq[1:]
		}
		for len(dq) > 0 && nums[dq[len(dq)-1]] <= v {
			dq = dq[:len(dq)-1]
		}
		dq = append(dq, i)
		if i >= k-1 {
			out = append(out, nums[dq[0]])
		}
	}
	return out
}
