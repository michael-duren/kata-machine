# kata-machine

Warm-up drills for the algorithm templates behind NeetCode 150: BFS on a grid, Kahn's topological sort, union-find,
variable sliding window, lower bound / closest-value binary search, 0/1 knapsack, and so on. Each template is a stub
(signatures plus doc comments, no bodies) with real tests. Fill it in, run the tests, and see your time.

Module `github.com/michael-duren/kata-machine`, Go 1.26.7.

## Daily warm-up

Set the NC150 section you are working through, then warm up with a few of its templates (least recently drilled
first) plus one template for whatever the day's review problem is:

```sh
go build -o ~/.local/bin/kata-machine ./cmd/cli && go build -o ~/.local/bin/kata-machine-tui ./cmd/tui   # once

kata-machine focus graphs                       # saved; several sections are fine
kata-machine warmup -r "daily temperatures"     # 3 graph templates + monotonic-stack, written to ~/katas
kata-machine warmup -t "word ladder" -t "redundant connection" -r "partition equal subset sum"
kata-machine warmup -n 2 -r sliding-window      # review can be a problem, template, or section
kata-machine start                              # start the clock when you sit down
kata-machine test                               # per-template split since the last pass, plus your best
kata-machine status [--json]                    # where the drill stands, without running tests
kata-machine test -v union-find                 # go test output, one template

kata-machine drill graphs nearest dijkstra      # any templates or whole sections; no args = everything
kata-machine lookup course schedule             # which templates a problem is built on
kata-machine list -p                            # every template with the problems it covers
kata-machine solution nearest
```

Practice files live in `~/katas` (override with `APP_PRACTICE_DIR`), away from this source tree. Every `warmup`/`drill`
wipes the previous stubs; the clock waits for `start` (or `--start`). `-t` names problems you are about to solve: their
templates go first and the focus section fills the rest. A template's split is the time from the start (or the previous
template's first pass) to its own first pass. Best splits are saved in `~/katas/state.json`.

The `/warmup` Claude Code skill (`~/.claude/skills/warmup`) fills in `focus`, `-t` and `-r` from LeetGrinder, and
`/warmup log` records the finished drill in Career (the "Daily warmup" schedule session plus a "Template drills" note).

Sections: arrays-hashing, two-pointers, sliding-window, binary-search, linked-list, stack, trees, tries,
backtracking, graphs, advanced-graphs, dp, intervals, greedy-bits. Heap boilerplate is never drilled: in Dijkstra the
`container/heap` type is provided in the stub.

## TUI

`kata-machine-tui`. Picker: `space` select, `s` select section, `f` toggle the section as focus, `w` warm up from
focus, `enter` drill the selection (or the template under the cursor), `d` drill view. Drill view: `s` starts the clock, `e`
starts it and opens the stub in `$EDITOR` (default `nvim`), testing it when you quit the editor, `t` tests all, `esc`
back.

The workspace is its own Go module (`module practice`), so `gopls` and `go test` work there on their own.

## How templates work

Every template is a real, tested package under `internal/katas/catalog/<pkg>/`:

- `<pkg>.go` is the reference solution; doc comments describe the task, and a `Template:` line sums up the pattern.
- `<pkg>_test.go` tests it with `go test ./...`. The same file is copied into the workspace.

Stubs are generated from the reference: exported signatures and docs stay, bodies become `// TODO` plus a zero-value
return, structs with methods are emptied, and unexported code is dropped unless its doc comment says `Provided:`.

To add one: create `internal/katas/catalog/<pkg>/` with a passing solution and test, then register it (section,
title, NC150 problems) in `catalog` in `internal/katas/katas.go`. `go test ./internal/katas` checks registration and
that every stub compiles against its test.

## Commands

- setup: `go mod tidy`
- build: `go build ./...`
- test: `go test ./...`
- lint: `sh .rubric/check.sh lint`
- run-cli: `go run ./cmd/cli`
- run-tui: `go run ./cmd/tui`

Agent guidance lives in `AGENTS.md`; project settings live in `rubric.yaml`.
