// Package bits is the bit manipulation tricks kata.
package bits

// PopCount returns the number of set bits; x &= x-1 clears the lowest set bit each step.
func PopCount(x uint64) int {
	n := 0
	for x != 0 {
		x &= x - 1
		n++
	}
	return n
}

// IsPowerOfTwo reports whether x is a positive power of two: exactly one set bit.
func IsPowerOfTwo(x int) bool {
	return x > 0 && x&(x-1) == 0
}

// SingleNumber returns the value appearing once when every other value appears twice: XOR everything.
func SingleNumber(nums []int) int {
	x := 0
	for _, v := range nums {
		x ^= v
	}
	return x
}

// CountBits returns popcount(i) for i in 0..n using dp[i] = dp[i>>1] + i&1.
func CountBits(n int) []int {
	dp := make([]int, n+1)
	for i := 1; i <= n; i++ {
		dp[i] = dp[i>>1] + i&1
	}
	return dp
}

// SubsetMasks returns the subsets of nums by iterating masks 0..2^n-1, ordered by mask.
func SubsetMasks(nums []int) [][]int {
	out := make([][]int, 0, 1<<len(nums))
	for mask := range 1 << len(nums) {
		subset := []int{}
		for i, v := range nums {
			if mask>>i&1 == 1 {
				subset = append(subset, v)
			}
		}
		out = append(out, subset)
	}
	return out
}
