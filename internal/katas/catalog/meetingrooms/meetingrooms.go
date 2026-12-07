// Package meetingrooms is the sweep line kata.
package meetingrooms

import "slices"

// MinRooms returns the fewest rooms needed for half-open meetings [start, end).
// Template: sorted starts and ends; walk starts, and if the earliest end <= start, reuse that room (advance end).
func MinRooms(meetings [][2]int) int {
	starts := make([]int, len(meetings))
	ends := make([]int, len(meetings))
	for i, m := range meetings {
		starts[i], ends[i] = m[0], m[1]
	}
	slices.Sort(starts)
	slices.Sort(ends)
	rooms, e := 0, 0
	for _, s := range starts {
		if ends[e] <= s {
			e++
		} else {
			rooms++
		}
	}
	return rooms
}

// CanAttendAll reports whether no two half-open meetings overlap.
func CanAttendAll(meetings [][2]int) bool {
	sorted := slices.Clone(meetings)
	slices.SortFunc(sorted, func(a, b [2]int) int { return a[0] - b[0] })
	for i := 1; i < len(sorted); i++ {
		if sorted[i][0] < sorted[i-1][1] {
			return false
		}
	}
	return true
}

// MaxOverlap returns the largest number of closed intervals [start, end] covering a single point, via +1/-1 events.
func MaxOverlap(intervals [][2]int) int {
	type event struct{ at, delta int }
	events := make([]event, 0, 2*len(intervals))
	for _, iv := range intervals {
		events = append(events, event{iv[0], 1}, event{iv[1], -1})
	}
	slices.SortFunc(events, func(a, b event) int {
		if a.at != b.at {
			return a.at - b.at
		}
		return b.delta - a.delta
	})
	cur, best := 0, 0
	for _, e := range events {
		cur += e.delta
		best = max(best, cur)
	}
	return best
}
