// Package mergeintervals is the sort-by-start interval kata.
package mergeintervals

import "slices"

// Merge combines overlapping closed intervals [start, end] (touching ones too) and returns them sorted by start.
// Template: sort by start; if cur.start <= last.end extend last.end = max(...), else append cur.
func Merge(intervals [][2]int) [][2]int {
	sorted := slices.Clone(intervals)
	slices.SortFunc(sorted, func(a, b [2]int) int { return a[0] - b[0] })
	out := [][2]int{}
	for _, iv := range sorted {
		if n := len(out); n > 0 && iv[0] <= out[n-1][1] {
			out[n-1][1] = max(out[n-1][1], iv[1])
		} else {
			out = append(out, iv)
		}
	}
	return out
}

// Insert adds iv into sorted, non-overlapping intervals and merges as needed: before, overlapping, after.
func Insert(intervals [][2]int, iv [2]int) [][2]int {
	out := [][2]int{}
	i := 0
	for i < len(intervals) && intervals[i][1] < iv[0] {
		out = append(out, intervals[i])
		i++
	}
	for i < len(intervals) && intervals[i][0] <= iv[1] {
		iv[0] = min(iv[0], intervals[i][0])
		iv[1] = max(iv[1], intervals[i][1])
		i++
	}
	out = append(out, iv)
	return append(out, intervals[i:]...)
}

// EraseOverlap returns the fewest intervals to remove so the rest do not overlap (touching is fine): greedy by end.
func EraseOverlap(intervals [][2]int) int {
	sorted := slices.Clone(intervals)
	slices.SortFunc(sorted, func(a, b [2]int) int { return a[1] - b[1] })
	removed := 0
	end := 0
	for i, iv := range sorted {
		if i > 0 && iv[0] < end {
			removed++
			continue
		}
		end = iv[1]
	}
	return removed
}
