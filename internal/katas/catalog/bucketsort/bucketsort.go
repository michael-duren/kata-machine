// Package bucketsort is the count-then-bucket-by-frequency template.
package bucketsort

// TopKFrequent returns the k most frequent values, most frequent first (frequencies in tests are distinct).
// Template: count in a map; buckets[freq] = values; walk buckets from len(nums) down until you have k.
func TopKFrequent(nums []int, k int) []int {
	count := map[int]int{}
	for _, v := range nums {
		count[v]++
	}
	buckets := make([][]int, len(nums)+1)
	for v, c := range count {
		buckets[c] = append(buckets[c], v)
	}
	out := make([]int, 0, k)
	for f := len(buckets) - 1; f > 0 && len(out) < k; f-- {
		out = append(out, buckets[f]...)
	}
	return out[:k]
}
