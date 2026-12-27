#!/bin/sh
# CLI smoke test, the same checks as blood-test-data's CI smoke step plus a few more.
# Usage: tools/smoke.sh [path/to/testdata]   (default: build/testdata)
set -eu

t=${1:-build/testdata}

$t --help | grep -q "Usage: testdata"
$t --version | grep -qx "testdata 0.1.0"
$t person --seed 42 | grep -q "@example"
test "$($t people --seed 42 --count 5 --format csv | wc -l)" -eq 6
test "$($t email --seed demo)" = "$($t email --seed demo)"
test "$($t email --seed demo)" = "malik.williams@example.com"
$t email --seed demo --json | grep -q '^{"email": '
$t date --seed 7 --from 2020-01-01 --to 2026-12-31 | grep -Eq '^20(2[0-6])-[0-9]{2}-[0-9]{2}$'
test "$($t person --seed 42 | head -n 1)" = "first_name: Anna"
test "$($t company --seed 2 --count 4 --format csv | sed -n 4p)" = '"Perez, Flores & Miller"'
test -z "$($t city --count 0)"

expect_exit() {
	want=$1
	shift
	set +e
	"$t" "$@" >/dev/null 2>&1
	code=$?
	set -e
	if [ "$code" -ne "$want" ]; then
		echo "smoke: testdata $* exited $code, want $want" >&2
		exit 1
	fi
}

expect_exit 2 people --count nope
expect_exit 2
expect_exit 2 robot
expect_exit 2 email --format xml
expect_exit 2 date --from 2026-01-02 --to 2026-01-01
expect_exit 0 --help

msg=$("$t" robot 2>&1 >/dev/null || true)
test "$msg" = "testdata: unknown kind 'robot'
Run 'testdata --help' for usage."

echo "smoke: ok"
