# Sweep line over starts and ends (`sweep-line`)

## What it is for

Counting how many intervals are "active" at the same time: rooms needed, maximum overlap, whether anything conflicts.
Instead of comparing intervals pairwise, you sweep through time and process start and end events in order.

## Spot it

- "Meeting rooms" (can one person attend all?), "meeting rooms II" (minimum rooms).
- "Car pooling", "maximum population year", "my calendar": capacity at the busiest moment.
- Any "how many overlap at once" question.

## The idea

Split every interval into two events: a start (+1 active) and an end (-1 active). Walk the events in time order,
keeping a running count; the largest count you see is the maximum overlap = the number of rooms needed.

The sorted-arrays version of the same idea: sort all start times and all end times separately. Walk the starts. For
each meeting, if the earliest ending meeting has ended by now (`ends[j] <= start`), that room is free again: reuse it
(`j++`). Otherwise you need a new room (`rooms++`).

Tie-breaking matters. With **half-open** meetings `[start, end)`, a meeting ending at 10 frees its room for one
starting at 10, so process ends before starts at equal times (`<=` above). With **closed** intervals `[start, end]`,
two intervals sharing an endpoint do overlap at that point, so process starts first.

Can attend all: sort by start; any meeting starting before the previous one ends is a conflict.

## Steps

MinRooms: `starts`, `ends` sorted; `rooms, j := 0, 0`; for each `s` in starts: if `ends[j] <= s` then `j++` else
`rooms++`. Return `rooms`.

CanAttendAll: sort by start; for `i >= 1`: if `m[i][0] < m[i-1][1]` return false. Return true.

MaxOverlap (closed): events `(start, +1)` and `(end, -1)`; sort by time, and at equal times put `+1` first; running
sum, track the max.

## Example

Meetings `[0,30) [5,10) [15,20)`: starts 0,5,15; ends 10,20,30. s=0: 10 > 0, rooms 1. s=5: 10 > 5, rooms 2. s=15:
10 <= 15, reuse, j=1. Answer 2.
`[1,5] [5,8]` as closed intervals: both cover point 5, MaxOverlap = 2. As half-open meetings they fit in 1 room.

## Complexity

O(n log n) for sorting, O(n) for the sweep.

## Pitfalls

- Getting the tie order wrong for the interval type.
- Forgetting to sort starts and ends separately (they do not stay paired, and that is fine).
- CanAttendAll with touching half-open meetings (`[1,5) [5,8)`) is allowed.

## In this drill

- `MinRooms(meetings)`: the fewest rooms needed for half-open meetings `[start, end)`.
- `CanAttendAll(meetings)`: whether no two half-open meetings overlap.
- `MaxOverlap(intervals)`: the largest number of closed intervals `[start, end]` that cover a single point.
