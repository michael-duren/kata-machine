<!-- rubric:begin -->
## Project

**kata-machine**

Module `github.com/michael-duren/kata-machine` (Go 1.26.7).

## Stack

- CLI: Cobra
- TUI: Bubble Tea v2
- Configuration: standard-library configuration

## Layout

- `cmd/cli`: cli executable wiring, startup, and shutdown only
- `internal/cli`: cli behavior and its tests
- `cmd/tui`: tui executable wiring, startup, and shutdown only
- `internal/tui`: tui behavior and its tests
- `internal/config`: runtime settings loading and its tests
- `internal/katas`: template catalog (NC150 sections, problem mapping), embedded reference solutions and tests, stub generation
- `internal/katas/catalog/<pkg>`: one reference template per package (solution + test, both shipped to the practice folder)
- `internal/practice`: practice workspace (nested `practice` Go module, `state.json` focus/drill/history, warm-up picks, go test runs)

## Commands

Run from the module root unless noted.

- setup: `go mod tidy`
- build: `go build ./...`
- test: `go test ./...`
- lint: `sh .rubric/check.sh lint`
- run-cli: `go run ./cmd/cli`
- run-tui: `go run ./cmd/tui`

## Configuration

Runtime settings are loaded by `internal/config`:

- `APP_CONFIG_FILE`: leave unset; standard-library settings come only from the environment
- `APP_PRACTICE_DIR`: practice workspace root (default `$HOME/katas`; a leading `~/` expands to `$HOME`)

## Tooling

- `Makefile`: `make test` and the other targets (build, test, lint, setup, run-cli, run-tui) run `sh .rubric/check.sh <target>`
- `.golangci.yml` and `.rubric/style`: `make lint` checks formatting, vet, static analysis, and the comment policy
- `.github/workflows/ci.yml`: runs the same checks in GitHub Actions
- Agent skills: `.agents/skills/rubric-workflow/SKILL.md`, `.agents/skills/rubric-testing/SKILL.md`, `.agents/skills/rubric-style/SKILL.md`

## Testing

- Every Go package with non-exempt code ships meaningful tests of its behavior.
- Exempt only files named `main.go` and files beneath any `cmd/` directory; keep behavior out of them.
- Report the checks you actually ran and their measured results; never claim unexecuted validation passed.

## Style

Follow `.rubric/style.md`. Sources, in precedence order after the overrides below:
[Go Code Review Comments](https://go.dev/wiki/CodeReviewComments),
[Go in production: formatting and style](https://peter.bourgon.org/go-in-production/#formatting-and-style), and
[Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md).

- Do not add explanatory inline or trailing comments in Go code.
- Exported application symbols require documentation comments.
- A declaration's documentation comment has at most two physical lines, each at most 150 Unicode characters including `//`.
<!-- rubric:end -->

## Skills

- `skills/<name>/SKILL.md`: Claude Code skills for using kata-machine, installed by symlink into `~/.claude/skills`
  (see README). Keep them in step with CLI flags and `status --json` fields when those change.

## Katas

- Katas are small generic templates, not full problems; list the NC150 problems each one underlies in `Problems`.
- A kata's test file must use only the exported API (plus `Provided:` code): it is copied next to the generated stub.
- Doc comments are the task statement; keep the pattern hint on a line or sentence starting with `Template:`
  (stripped by `--no-hints`). Mark boilerplate to keep in stubs (heap types, helpers) with `Provided:` in its doc.
- Every kata package needs a `GUIDE.md` with the sections `What it is for`, `Spot it`, `The idea`, `Steps`,
  `Example`, `Complexity`, `Pitfalls` and `In this drill` (naming every exported function); no solution code.
- Give each exported function its own `TestX` where you can: tests that share no function become separate variants,
  and warm-ups drill one random variant per template (`Kata.Variants`, `FilterTests`).
- List a problem under the template that is its primary solution first; warm-ups pick one template per problem.
- Register new kata packages in `catalog` in `internal/katas/katas.go`; `go test ./internal/katas` enforces it.
- golangci-lint v2.13.2 cannot read Go 1.27+ export data; run lint with `GOTOOLCHAIN=go1.26.7` on newer local Go.
