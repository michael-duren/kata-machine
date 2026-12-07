// Package nextgreater is the monotonic stack kata.
package nextgreater

// NextGreater returns, for each index, the next value to its right that is strictly greater, or -1.
// Template: stack of indices with decreasing values; while nums[i] beats the top, pop and answer it; push i.
func NextGreater(nums []int) []int {
	out := make([]int, len(nums))
	var stack []int
	for i, v := range nums {
		out[i] = -1
		for len(stack) > 0 && nums[stack[len(stack)-1]] < v {
			out[stack[len(stack)-1]] = v
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, i)
	}
	return out
}

// DailyTemperatures returns, for each day, how many days until a warmer temperature, or 0 if none.
func DailyTemperatures(temps []int) []int {
	out := make([]int, len(temps))
	var stack []int
	for i, v := range temps {
		for len(stack) > 0 && temps[stack[len(stack)-1]] < v {
			j := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			out[j] = i - j
		}
		stack = append(stack, i)
	}
	return out
}

// NextGreaterCircular is NextGreater on a circular array: iterate 2n indices modulo n.
func NextGreaterCircular(nums []int) []int {
	n := len(nums)
	out := make([]int, n)
	for i := range out {
		out[i] = -1
	}
	var stack []int
	for i := range 2 * n {
		v := nums[i%n]
		for len(stack) > 0 && nums[stack[len(stack)-1]] < v {
			out[stack[len(stack)-1]] = v
			stack = stack[:len(stack)-1]
		}
		if i < n {
			stack = append(stack, i)
		}
	}
	return out
}
