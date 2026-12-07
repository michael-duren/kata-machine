---
name: rubric-workflow
description: "Use when building, running, or changing kata-machine; lists the commands this repository actually provides and how to report results."
---

# kata-machine workflow

Run commands from the module root.

- setup: `go mod tidy`
- build: `go build ./...`
- test: `go test ./...`
- lint: `sh .rubric/check.sh lint`
- run-cli: `go run ./cmd/cli`
- run-tui: `go run ./cmd/tui`

- Keep executables under `cmd/` limited to wiring; put behavior in tested packages.
- Record new commands in `rubric.yaml` instead of inventing them in prose.
- Report which commands you ran and their actual results; never claim a check passed without running it.
