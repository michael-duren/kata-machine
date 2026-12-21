---
name: warmup
description: Build today's kata-machine template warm-up from the user's LeetGrinder data in the Career MCP (templates for the NeetCode problems they are about to solve, plus one from their weakest-recall topic), and with "log" record the finished drill in Career. Use for /warmup, /warmup log, "today's warm-up", or "log my warm-up".
---

# Daily template warm-up

Turn what the user is working on in LeetGrinder (Career MCP) into a kata-machine drill. Building a drill is
read-only on Career. Logging (`/warmup log`, see below) writes only the schedule actual and the "Template drills" note.
Never call `log_leetgrinder_attempt` or edit todos from this skill: templates are not LeetCode problems, and logging
them as attempts would corrupt LeetGrinder's review scheduling.

This skill lives in the kata-machine repo at `skills/warmup` and is installed by symlinking that folder into
`~/.claude/skills/warmup`, so the source checkout is two levels above the resolved skill folder. Practice files live
in `~/katas` (the default workspace, separate from the source). First rebuild the installed binaries so they match
the source:

```sh
cd "$(dirname "$(dirname "$(readlink -f ~/.claude/skills/warmup)")")" && go build -o ~/.local/bin/kata-machine ./cmd/cli && go build -o ~/.local/bin/kata-machine-tui ./cmd/tui
```

Then run `kata-machine <args>` from anywhere. Do not set `APP_PRACTICE_DIR`.

Requires a Career MCP server with the LeetGrinder and schedule tools named below.

## Steps

1. **Read Career** (all three calls in parallel):
   - `get_leetgrinder_today`: `reviewPicks` (today's reviews) and `newPicks` (today's new problems, may be empty).
   - `list_leetgrinder_todos` with `fields: "compact"`, `done: false`, `limit: 6`.
   - `get_leetgrinder_stats` (no arguments): `topics`, weakest `recall` first (a 0-1 fraction; topics with fewer
     than 3 problems are already grouped under `other`).

2. **Pick the targets: the new problems the user will solve today.** One template per problem, no more: the user
   wants one warm-up per problem they actually do that day.
   - If `newPicks` is non-empty, those are the targets.
   - Otherwise take the first `goal.new` undone problems (usually 1) of the NeetCode set (title contains "NeetCode"),
     in set order.
   - Ignore side sets (e.g. "Prefix Sums") unless the NeetCode set is finished.

3. **Map the first target's pattern to a kata-machine section** and set focus with `kata-machine focus <section>`
   (focus only fills in when a target has no template):

   | NeetCode pattern | section |
   |---|---|
   | Arrays & Hashing | arrays-hashing |
   | Two Pointers | two-pointers |
   | Sliding Window | sliding-window |
   | Stack | stack |
   | Binary Search | binary-search |
   | Linked List | linked-list |
   | Trees | trees |
   | Tries | tries |
   | Backtracking | backtracking |
   | Graphs | graphs |
   | Advanced Graphs, Heap / Priority Queue | advanced-graphs |
   | 1-D Dynamic Programming, 2-D Dynamic Programming | dp |
   | Intervals | intervals |
   | Greedy, Bit Manipulation, Math & Geometry | greedy-bits |

4. **Pick the weak spot: one template from the weakest-recall topic.** Not the template for today's review
   problem: drilling a template right before reviewing a problem built on it inflates the review, and LeetGrinder then
   schedules the next one too late. Walk `topics` in order (weakest recall first) and take the first one that maps to
   a section below and passes the skips after the table:

   | LeetCode topic | section |
   |---|---|
   | prefix-sum | arrays-hashing |
   | two-pointers | two-pointers |
   | sliding-window | sliding-window |
   | stack, monotonic-stack | stack |
   | binary-search | binary-search |
   | linked-list | linked-list |
   | tree, binary-tree, binary-search-tree | trees |
   | trie | tries |
   | backtracking | backtracking |
   | graph, breadth-first-search, depth-first-search, union-find, topological-sort | graphs |
   | heap-priority-queue, shortest-path | advanced-graphs |
   | dynamic-programming | dp |
   | interval | intervals |
   | greedy, bit-manipulation | greedy-bits |

   - Any other topic is a generic tag (array, string, hash-table, hash-function, sorting, matrix, math, design,
     counting, simulation, other, untagged, ...): skip it, it says nothing about which template is weak.
   - Skip the section of every target's NeetCode pattern (map each one through the step 3 table, not only the
     first): that pattern is already in the drill.
   - Skip every section an undone review could use, so the drill never primes a review still to do today. For each
     `reviewPicks` entry with `done: false`: run `kata-machine lookup "<title>"` and skip the section of each template
     it prints (`kata-machine list` shows templates under their section). If lookup finds no match (it errors), map each of its
     `topics` through the table above instead, with array, hash-table and string counting as arrays-hashing and
     sorting as intervals here.

   Pass the section as `-r <section>`: kata-machine picks its least recently drilled template, so the slot rotates
   through the section while the topic stays weakest. If no topic qualifies, leave `-r` out and say so in the report.

5. **Build the drill** (replaces the previous practice stubs; that is expected):

   ```sh
   kata-machine warmup -t "<new problem>" [-r <weak-spot section>]
   ```

   One `-t` per target and at most one `-r`, for the weak spot; do not pass `-n`. Each gets exactly one template. A target with no
   template is reported as skipped and the focus section fills its slot. Never pass `--start`: the user starts the
   clock themselves when they sit down. If it fails with "the current drill has unfinished work", stop and tell the
   user which files have edits; never pass `--force` unless they say to replace that work.

6. **Report briefly:**
   - The targets (title + `neetcodeUrl`) and which template each one maps to, and the weak spot: its topic, recall
     (the fraction as a percentage) and the template kata-machine picked for it, or that no weak spot qualified and
     why (every weak topic was skipped, and which skip removed it). Each warm-up stub holds
     one random variant of its template (the `just <Variant>` line in the output), so name the variant too.
   - The drill list from the command output, and that stubs are in `~/katas/<pkg>/<pkg>.go` with a `GUIDE.md` next
     to each (what the template is for, how to spot it, steps, example, pitfalls; also `kata-machine explain <id>`).
   - Next step: `cd ~/katas && kata-machine start` when ready (the clock is not running yet), fill the stubs in, and
     run `kata-machine test`. Or `kata-machine-tui`, where `e` starts the clock and opens the stub.
   - Mention any skipped target so the user knows it has no template yet.
   - After the drill: `/warmup log` records it in Career.

## Logging a finished drill (`/warmup log`)

1. Run `kata-machine status --json`. If `started` is null or no template has `passed: true`, say there is nothing to
   log yet and stop. The drill's date is the date of the computed start (step 2) in the user's local time zone.

2. **Work out what to write:**
   - Times: `kata-machine pause`/`resume` shift `started` and earlier `passedAt` values later by each pause, so never
     use `started` as the start. Duration = `elapsedSeconds` (active time: pauses excluded, frozen while paused).
     End = the latest `passedAt` if `done`, else now (say the drill is unfinished, and paused if `paused` is true).
     Start = end − `elapsedSeconds`. The span is the active practice time, not the wall-clock span including breaks.
   - Note line, one per drill, durations as `XmYYs`:
     `- YYYY-MM-DD · <id>[:<variant>] <split>[ (best)| (best <bestSeconds>)] · <id> ✗ · ... · total <elapsed>`
     where `(best)` marks `newBest`, `✗` marks a template that never passed, and `:<variant>` is the template's
     `variant` from the status JSON when it has one.

3. **Find the schedule slot:** `get_weekly_schedule` with `date` = the drill's date. Take the session on that date
   whose `assignment.title` starts with "Daily warmup" (goal "LeetCode Curriculum") and whose `actual` is null.
   Keep the response's `revision`.

4. **Show the user both writes and ask once to confirm** (Career writes need explicit confirmation): the session
   actual (start-end, minutes) and the note line.

5. **On yes:**
   - `record_schedule_actual` with `revision`, `sessionId`, `status: "explicit"`, `start`, `end`. With no matching
     session, log unplanned work instead: omit `sessionId`, pass `goalId` of "LeetCode Curriculum" and `stepId` of its
     "Daily warmup" step (both from the schedule's `goals`). If the actual is already filled, ask before replacing it.
   - Note: `list_career_entries` with `kind: "note"`, look for the title "Template drills". If missing,
     `create_career_entry` with `kind: "note"` and `{title: "Template drills", topic: "Interview Prep",
     tags: ["leetcode", "templates"], description: "Daily kata-machine template warm-up times",
     body: "# Template drills\n\n<line>\n"}`. If present, `read_career_entry`, then `update_career_entry` with its
     `revision` and the full body plus the new line appended (skip if a line for that date and the same templates
     already exists).

6. Report what was saved, with any new bests.
