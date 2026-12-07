# kata-machine

Drill algorithm templates (BFS, DFS, Dijkstra, union-find, two pointers, sliding window, DP, ...) until you can
write them from memory. Each day you get a folder of stubs: signatures and doc comments, no bodies. Fill them in,
run the tests, do it again tomorrow.

Module `github.com/michael-duren/kata-machine`, Go 1.26.7.

## Daily loop

```sh
go build -o ~/.local/bin/kata-machine ./cmd/cli   # once; or use `go run ./cmd/cli`

kata-machine list                       # 81 katas in 17 categories
kata-machine new                        # practice/dayN with every kata
kata-machine new -c graphs -c trees     # only some categories
kata-machine new -n 5 --no-hints        # 5 random katas, docs without the "Template:" hint
kata-machine new dijkstra union-find    # specific katas
kata-machine test                       # go test the latest day; prints time since the day started
kata-machine test union-find -v         # one kata, verbose
kata-machine test -d 3                  # an older day
kata-machine solution union-find        # print the reference solution
go run ./cmd/tui                        # interactive picker: space pick, c category, a all, h hints, enter create
```

The practice root defaults to `./practice`; set `APP_PRACTICE_DIR` (for example
`export APP_PRACTICE_DIR=~/Code/kata-machine/practice`) so the binary works from any directory.

`practice/` is its own Go module (`module practice`), so unfinished stubs never break the main module's
build, tests or lint. It is git-ignored. Open Neovim inside `practice/` (or anywhere in the repo; gopls
picks up the nested module) to get completion while you practice.

## How katas work

Every kata is a real, tested package under `internal/katas/catalog/<pkg>/`:

- `<pkg>.go` is the reference solution; its doc comments describe the task, and a `Template:` line sums up the pattern.
- `<pkg>_test.go` tests it with `go test ./...`. The same file is copied into practice days.

Stubs are generated from the reference: exported signatures and docs stay, bodies become `// TODO` plus a
zero-value return (so each test fails on its own instead of panicking), structs that have methods (`UnionFind`,
`LRUCache`, `MinHeap`, ...) are emptied so you design the internals, and unexported helpers are dropped.

To add a kata: create `internal/katas/catalog/<pkg>/` with a solution and test that pass, then register it in the
`catalog` list in `internal/katas/katas.go`. `go test ./internal/katas` checks that every directory is registered and
that every generated stub compiles against its test.

## Commands

- setup: `go mod tidy`
- build: `go build ./...`
- test: `go test ./...`
- lint: `sh .rubric/check.sh lint`
- run-cli: `go run ./cmd/cli`
- run-tui: `go run ./cmd/tui`

Agent guidance lives in `AGENTS.md`; project settings live in `rubric.yaml`.
