#!/bin/sh
# Runs each test program on the old loop of the native cx and on cx.wasm
# under Node, and fails when the output or the exit code differ. A program
# of several files is one argument with the names apart by spaces. The cx
# program tests of make test check the exit codes and outputs themselves.
# Usage: scripts-test/wasm-and-native-output-compare-test.sh path/to/cx path/to/cx.wasm program...
set -e
cx=$1
wasm="node --no-concurrent-sparkplug --no-concurrent-recompilation $(go env GOROOT)/lib/wasm/wasm_exec_node.js $2"
shift 2
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
for program in "$@"; do
	# A program runs in the class folder of tests that holds it, see docs/Testing.md.
	folder=tests
	for class in functional integration; do
		if [ -e "tests/$class/${program%% *}" ]; then folder=tests/$class; fi
	done
	native=0
	(cd "$folder" && "$cx" --executor=old $program) >"$dir/native" 2>&1 || native=$?
	other=0
	(cd "$folder" && $wasm --executor=old $program) >"$dir/wasm" 2>&1 || other=$?
	if [ "$native" != "$other" ] || ! diff "$dir/native" "$dir/wasm"; then
		echo "$program: native exit $native, cx.wasm exit $other"
		exit 1
	fi
	echo "$program: native and cx.wasm agree, exit $native"
done
