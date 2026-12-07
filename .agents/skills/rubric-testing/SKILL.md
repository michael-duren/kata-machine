---
name: rubric-testing
description: "Use when adding or changing Go code in kata-machine; states the mandatory testing policy and how to run the tests."
---

# Testing kata-machine

- Every Go package with non-exempt code ships meaningful tests of its behavior.
- Only files named `main.go` and files beneath any `cmd/` directory are exempt; keep behavior out of them.
- Cover success, invalid input, failure, and cancellation paths. No placeholder assertions or permanently skipped tests.
- Default tests must not need credentials, a live database, or a terminal.

Run `go test ./...`.

Report unit and integration results separately, with the commands you ran.
