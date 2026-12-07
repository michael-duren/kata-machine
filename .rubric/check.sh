#!/bin/sh
set -eu
cd "$(dirname "$0")/.."

required="1.26.7"

fail() {
	printf 'rubric: %s\n' "$*" >&2
	exit 1
}

version_ge() {
	awk -v have="$1" -v want="$2" 'BEGIN {
		split(have, h, "."); split(want, w, ".")
		for (i = 1; i <= 3; i++) {
			if (h[i] + 0 > w[i] + 0) exit 0
			if (h[i] + 0 < w[i] + 0) exit 1
		}
		exit 0
	}'
}

require_env() {
	for name in "$@"; do
		eval "value=\${$name-}"
		[ -n "$value" ] || fail "$name must be set for this check"
	done
}

packages() {
	list=$(go list ./...) || fail "go list ./... failed; fix the module before running checks"
	[ -n "$list" ]
}

current=$(go env GOVERSION) || fail "the go command is not available"
current=${current#go}
current=${current%% *}
version_ge "$current" "$required" || fail "Go $required or newer is required for these checks; found $current. go.mod was not changed."

op=${1-}
[ $# -eq 0 ] || shift
case "$op" in
	build)
		if packages; then
			'go' 'build' './...'
		else
			echo "rubric: no application packages to build yet"
		fi
		;;
	test)
		if packages; then
			'go' 'test' './...'
		else
			echo "rubric: no application packages to test yet"
		fi
		go test ./.rubric/style
		;;
	lint)
		status=0
		go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.13.2 fmt --diff || status=1
		if packages; then
			go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.13.2 run --allow-parallel-runners || status=1
		else
			echo "rubric: no application packages to lint yet"
		fi
		go run ./.rubric/style . || status=1
		exit "$status"
		;;
	setup)
		'go' 'mod' 'tidy'
		;;
	run-cli)
		exec 'go' 'run' './cmd/cli' "$@"
		;;
	run-tui)
		exec 'go' 'run' './cmd/tui' "$@"
		;;
	*)
		printf 'usage: sh .rubric/check.sh {build|test|lint|setup|run-cli|run-tui}\n' >&2
		exit 2
		;;
esac
