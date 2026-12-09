# Sort and merge intervals (`merge-intervals`)

## What it is for

Combining, inserting or pruning ranges `[start, end]`. Sorting by start (or by end, for the greedy variant) puts
overlapping intervals next to each other, so one linear pass handles everything.

## Spot it

- "Merge overlapping intervals", "insert interval".
- "Minimum number of intervals to remove so the rest do not overlap" (Non-overlapping Intervals), "minimum arrows to
  burst balloons": greedy by end.
- Calendars, bookings, time ranges.

## The idea

**Merge**: sort by start. Walk the intervals keeping the last merged one. If the current interval starts at or before
the last one's end (`cur.start <= last.end`, touching counts as overlapping here), they overlap: extend
`last.end = max(last.end, cur.end)` (max, because the current interval might be entirely inside the last one).
Otherwise start a new merged interval.

**Insert** into a sorted, non-overlapping list in three phases:
1. copy every interval that ends before the new one starts (`iv.end < new.start`);
2. merge every interval that overlaps the new one (`iv.start <= new.end`) into it, widening start and end;
3. add the merged new interval, then copy the rest.

**Erase overlap** (greedy): sort by **end**. Keep the interval that ends first; it leaves the most room for the rest.
Walk in order: if an interval starts before the end of the last kept one, it overlaps, so remove it (count it);
otherwise keep it and update the end. Touching (`start == end`) is fine here.

## Steps

Merge: sort by start; `out := [][2]int{}`; for each `iv`: if `len(out) > 0 && iv[0] <= out[len(out)-1][1]`, set the
last end to `max(lastEnd, iv[1])`; else append `iv`.

Insert: index `i`; phase 1 while `intervals[i][1] < iv[0]`; phase 2 while `intervals[i][0] <= iv[1]` widen `iv`;
append `iv`; append the rest.

EraseOverlap: sort by end; `end := first end`, `removed := 0`; for the rest: if `iv[0] < end` `removed++` else
`end = iv[1]`.

## Example

Merge `[1,3] [2,6] [8,10] [15,18]` gives `[1,6] [8,10] [15,18]`; `[1,4] [4,5]` gives `[1,5]`.
Insert `[4,8]` into `[1,2] [3,5] [6,7] [8,10] [12,16]` gives `[1,2] [3,10] [12,16]`.
EraseOverlap `[1,2] [2,3] [3,4] [1,3]` = 1 (remove `[1,3]`).

## Complexity

O(n log n) for sorting, O(n) for the pass. Insert alone is O(n) since the input is already sorted.

## Pitfalls

- `last.end = cur.end` instead of `max(...)`: breaks when one interval contains the next.
- Touching rules differ: Merge treats `[1,4] [4,5]` as overlapping; EraseOverlap treats touching as fine. Read each
  statement.
- Sorting EraseOverlap by start instead of end makes the greedy wrong.
- Modifying the input slice while iterating it in Insert.

## In this drill

- `Merge(intervals)`: combine overlapping closed intervals (touching ones too) and return them sorted by start.
- `Insert(intervals, iv)`: add `iv` to sorted, non-overlapping intervals, merging as needed.
- `EraseOverlap(intervals)`: the fewest intervals to remove so the rest do not overlap (touching is fine).
