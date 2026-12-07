.POSIX:
.PHONY: build test lint setup run-cli run-tui

build:
	sh .rubric/check.sh build

test:
	sh .rubric/check.sh test

lint:
	sh .rubric/check.sh lint

setup:
	sh .rubric/check.sh setup

run-cli:
	sh .rubric/check.sh run-cli

run-tui:
	sh .rubric/check.sh run-tui
