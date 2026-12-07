// Package fixedwindow is the fixed-size sliding window template.
package fixedwindow

// MaxSum returns the largest sum of k consecutive elements; it assumes 1 <= k <= len(nums).
// Template: build the first window, then for i := k; i < n; i++ { add nums[i]; remove nums[i-k]; record }.
func MaxSum(nums []int, k int) int {
	sum := 0
	for _, v := range nums[:k] {
		sum += v
	}
	best := sum
	for i := k; i < len(nums); i++ {
		sum += nums[i] - nums[i-k]
		best = max(best, sum)
	}
	return best
}

// FindAnagrams returns every start index in s where a permutation of p (lowercase) begins.
// Template variant: compare [26]int counts of the window and p; arrays compare with == in Go.
func FindAnagrams(s, p string) []int {
	out := []int{}
	if len(p) > len(s) {
		return out
	}
	var need, have [26]int
	for i := range len(p) {
		need[p[i]-'a']++
		have[s[i]-'a']++
	}
	if need == have {
		out = append(out, 0)
	}
	for i := len(p); i < len(s); i++ {
		have[s[i]-'a']++
		have[s[i-len(p)]-'a']--
		if need == have {
			out = append(out, i-len(p)+1)
		}
	}
	return out
}
