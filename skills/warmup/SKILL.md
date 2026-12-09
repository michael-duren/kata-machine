---
name: warmup
description: Build today's kata-machine template warm-up from the user's LeetGrinder data in the Career MCP (templates for the NeetCode problems they are about to solve, plus one for today's review), and with "log" record the finished drill in Career. Use for /warmup, /warmup log, "today's warm-up", or "log my warm-up".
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

1. **Read Career** (both calls in parallel):
   - `get_leetgrinder_today`: `reviewPicks` (today's reviews) and `newPicks` (today's new problems, may be empty).
   - `list_leetgrinder_todos` with `fields: "compact"`, `done: false`, `limit: 6`.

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

4. **Pick the reviews.** Every `reviewPicks` entry with `done: false`, up to `goal.review` (usually 1); skip if none.
   For each, check `kata-machine lookup "<title>"`. If nothing matches, fall back to a section from its `topics`:
   dynamic-programming → dp, graph / breadth-first-search / depth-first-search / union-find → graphs,
   tree / binary-tree → trees, binary-search → binary-search, sliding-window → sliding-window,
   two-pointers → two-pointers, stack / monotonic-stack → stack, linked-list → linked-list,
   backtracking → backtracking, trie → tries, interval / sorting → intervals,
   bit-manipulation / greedy → greedy-bits, hash-table / prefix-sum / array → arrays-hashing.

5. **Build the drill** (replaces the previous practice stubs; that is expected):

   ```sh
   kata-machine warmup -t "<new problem>" -r "<review title or fallback section>"
   ```

   One `-t` per target and one `-r` per review; do not pass `-n`. Each gets exactly one template. A target with no
   template is reported as skipped and the focus section fills its slot. Never pass `--start`: the user starts the
   clock themselves when they sit down. If it fails with "the current drill has unfinished work", stop and tell the
   user which files have edits; never pass `--force` unless they say to replace that work.

6. **Report briefly:**
   - The targets and the review (title + `neetcodeUrl`), and which template each one maps to. Each warm-up stub holds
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
