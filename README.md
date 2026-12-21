# kata-machine

Warm-up drills for the algorithm templates behind NeetCode 150: BFS on a grid, Kahn's topological sort, union-find,
variable sliding window, lower bound / closest-value binary search, 0/1 knapsack, and so on. Each template is a stub
(signatures plus doc comments, no bodies) with real tests. Fill it in, run the tests, and see your time.

Module `github.com/michael-duren/kata-machine`, Go 1.26.7.

## Daily warm-up

Set the NC150 section you are working through, then warm up with a few of its templates (least recently drilled
first) plus one review template (a problem, template or section you want to keep fresh):

```sh
go build -o ~/.local/bin/kata-machine ./cmd/cli && go build -o ~/.local/bin/kata-machine-tui ./cmd/tui   # once

kata-machine focus graphs                       # saved; several sections are fine
kata-machine warmup -t "redundant connection" -r "partition equal subset sum"   # one template per problem today
kata-machine warmup -r "daily temperatures"     # no target: 1 focus template + monotonic-stack
kata-machine warmup -n 2 -r sliding-window      # -n tops up from focus; a review can be a problem, template or section
kata-machine warmup --full -r dp-grid           # every function of the template instead of one variant
kata-machine explain union-find                 # what it is for, how to spot it, steps, example, pitfalls
kata-machine start                              # start the clock when you sit down
kata-machine pause                              # stop the clock for a break; the pause never counts
kata-machine resume                             # pick up where you left off
kata-machine test                               # per-template split since the last pass, plus your best
kata-machine status [--json]                    # where the drill stands, without running tests
kata-machine test -v union-find                 # go test output, one template

kata-machine drill graphs nearest dijkstra      # any templates or whole sections; no args = everything
kata-machine drill --one dp-grid                # one random variant, like warmup
kata-machine lookup course schedule             # which templates a problem is built on
kata-machine list -p                            # every template with the problems it covers
kata-machine solution nearest
```

Practice files live in `~/katas` (override with `APP_PRACTICE_DIR`), away from this source tree. Every `warmup`/`drill`
wipes the previous stubs; the clock waits for `start` (or `--start`). Each `-t` (a problem you will solve today) and
each `-r` (a review) gets exactly one template, least recently drilled first; the focus section only fills up to `-n`
(default 1). A warm-up stub holds one random variant of its template (e.g. just `MinPathSum` from dp-grid, with only
its tests), so each template is one problem; `--full` keeps every function, and `drill` is full unless you pass `--one`.
A variant is a group of exported functions that some tests share; templates whose tests all share one type or
function (trie, union-find, lis, ...) are always drilled whole. Variant bests are kept apart from whole-template bests.
If the current drill has edited stubs that have not passed yet, `warmup`/`drill` refuse to replace it
unless you pass `--force`. Every stub folder also gets a `GUIDE.md` explaining the template (skipped with `--no-hints`). A template's split is the time from the start (or the previous
template's first pass) to its own first pass, minus any time spent paused. Best splits are saved in `~/katas/state.json`.

Sections: arrays-hashing, two-pointers, sliding-window, binary-search, linked-list, stack, trees, tries,
backtracking, graphs, advanced-graphs, dp, intervals, greedy-bits. Heap boilerplate is never drilled: in Dijkstra the
`container/heap` type is provided in the stub.

## TUI

`kata-machine-tui`. Picker: `space` select, `s` select section, `f` toggle the section as focus, `w` warm up from
focus (one variant per template), `enter` drill the selection (or the template under the cursor), `d` drill view. Drill view: `?` shows the guide, `s` starts the clock, `p` pauses or resumes it, `e`
starts it and opens the stub in `$EDITOR` (default `nvim`), testing it when you quit the editor, `t` tests all, `esc`
back.

## Claude Code skills

`skills/` holds Claude Code skills for kata-machine, versioned with the tool. Install one by symlinking it into your
skills folder, so pulling the repo updates it:

```sh
mkdir -p ~/.claude/skills && ln -s "$PWD/skills/warmup" ~/.claude/skills/warmup
```

- `warmup`: `/warmup` fills in `focus` and `-t` from the problems you solve today in LeetGrinder and `-r` from your
  weakest-recall topic (never a review still to do that day, so the drill does not prime it), and `/warmup log`
  records the finished drill in Career (the "Daily warmup" schedule session plus a "Template drills" note). It needs a
  Career MCP server with the LeetGrinder and schedule tools, and rebuilds `~/.local/bin/kata-machine` from the
  checkout the symlink points to.

The workspace is its own Go module (`module practice`), so `gopls` and `go test` work there on their own.

## How templates work

Every template is a real, tested package under `internal/katas/catalog/<pkg>/`:

- `<pkg>.go` is the reference solution; doc comments describe the task, and a `Template:` line sums up the pattern.
- `<pkg>_test.go` tests it with `go test ./...`. The same file is copied into the workspace.
- `GUIDE.md` explains the pattern for someone learning it: what it is for, how to spot it, the idea, steps, a worked
  example, complexity, pitfalls, and what each function asks for.

Stubs are generated from the reference: exported signatures and docs stay, bodies become `// TODO` plus a zero-value
return, structs with methods are emptied, and unexported code is dropped unless its doc comment says `Provided:`.

To add one: create `internal/katas/catalog/<pkg>/` with a passing solution and test, then register it (section,
title, NC150 problems) in `catalog` in `internal/katas/katas.go`, and write its `GUIDE.md`. `go test ./internal/katas` checks registration and
that every stub compiles against its test.

## Commands

- setup: `go mod tidy`
- build: `go build ./...`
- test: `go test ./...`
- lint: `sh .rubric/check.sh lint`
- run-cli: `go run ./cmd/cli`
- run-tui: `go run ./cmd/tui`

Agent guidance lives in `AGENTS.md`; project settings live in `rubric.yaml`.
