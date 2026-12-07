// Package houserobber is the 1D dynamic programming kata.
package houserobber

// Rob returns the most money from houses in a line without robbing two adjacent houses.
// Template: dp[i] = max(dp[i-1], dp[i-2] + nums[i]), rolled into two variables prev2, prev1.
func Rob(nums []int) int {
	prev2, prev1 := 0, 0
	for _, v := range nums {
		prev2, prev1 = prev1, max(prev1, prev2+v)
	}
	return prev1
}

// RobCircle is Rob where the houses form a circle: answer = max(Rob(without last), Rob(without first)).
func RobCircle(nums []int) int {
	if len(nums) == 1 {
		return nums[0]
	}
	if len(nums) == 0 {
		return 0
	}
	return max(Rob(nums[:len(nums)-1]), Rob(nums[1:]))
}

// ClimbStairs returns the number of ways to climb n steps taking 1 or 2 at a time.
func ClimbStairs(n int) int {
	a, b := 1, 1
	for range n {
		a, b = b, a+b
	}
	return a
}
