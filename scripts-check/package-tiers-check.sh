#!/bin/sh
# Checks the layout rule in README.md. Every package folder is
# t<N>-cx-<system>-<subject>, and no .go file is deeper than <folder>/<file>.go.
# The tiers are a convention:
#   t0  imports no other CX package
#   t1  the other shared packages
#   t2  the compiler, the runtime, operating system access and built-in packages
#   t3  the terminal programs, and only these
# A package imports its own tier or a lower one, tests and every build tag set
# included. A package that imports no CX package is t0 unless it is a terminal
# program. Compiler and runtime packages do not import operating system access or
# built-in packages. package-tiers-allowed.txt lists the imports that break this.
# The packages of the two nested Go modules sit at <module>/<folder>/<file>.go.
# An import of a published module version whose folders have names of before
# 2026-12-31 is not checked.
# A folder of tests/ may hold Go files, which are all tests and have no tier.
M=$(go list -m)
FILES=t0-cx-runtime-file-system-go-module
TASKS=t3-cx-terminal-program-cx-task-server-go-module
E=$(mktemp)
S=$(mktemp)
# tiers_check reads the packages on stdin and their import edges from $E.
tiers_check() {
	awk -v E="$E" -v S="$S" '
	function tier(p) { return p ~ /^t[0-3]-cx-/ ? substr(p, 2, 1) + 0 : -1 }
	function systemof(p, s) { for (s in known) if (index(p, "-cx-" s "-") == 3) return s; return "" }
	function report(what) { print what; bad = 1 }
	BEGIN { known["compiler"]; known["runtime"]; known["operating-system-access"]; known["built-in-package"]; known["terminal-program"]
		while ((getline l < "scripts-check/package-tiers-allowed.txt") > 0) if (l !~ /^#/ && l != "") allowed[l] = 1 }
	{ pk[$0] = 1; if (tier($0) < 0 || systemof($0) == "") report("folder is not t<0 to 3>-cx-<system>-<subject>: " $0) }
	(systemof($0) == "terminal-program") != (tier($0) == 3) { report("t3 is for the terminal programs and only for these: " $0) }
	END {
		while ((getline l < E) > 0) {
			split(l, a, " "); from = systemof(a[1]); to = systemof(a[2]); imports[a[1]] = 1
			if (to == "") continue
			n++
			if (tier(a[1]) == 0) { fault = "import by a t0 package: " l }
			else if (tier(a[1]) < tier(a[2])) { fault = "import of a higher tier: " l }
			else if ((from == "compiler" || from == "runtime") && (to == "operating-system-access" || to == "built-in-package")) { fault = "import of " to " by the " from ": " l }
			else continue
			if (l in allowed) print l >>S; else report(fault)
		}
		for (p in pk) if (!(p in imports) && tier(p) != 0 && tier(p) != 3) report("package without CX imports is not t0: " p)
		printf "%d packages, %d import edges, tiers and systems ok unless listed above\n", length(pk), n
		exit bad
	}'
}
edges='.ImportPath as $p | ((.Imports//[])+(.TestImports//[])+(.XTestImports//[]))[] | select(startswith($m+"/")) | select(. != $p) | "\($p) \(.)"'
module_check() {
	(cd "$1" && go list -e -json ./... | jq -r --arg m "$M" "$edges") | sed "s#$M/##g; s#$1/##g; s# $FILES/# #" | sort -u >"$E"
	(cd "$1" && go list -e ./...) | sed "s#^$M/$1/##" | tiers_check
}
# js/wasm builds packages of their own, such as sys/js, and other imports.
{
	for tags in "" cxfx ptr64 "nocipher,nocxos,noregexp" cxcore "cxcore,cxcorelibrarynet,cxcorelibraryfile"; do
		go list -e -tags "$tags" -json ./... | jq -r --arg m "$M" "$edges"
	done
	for tags in "" cxfx; do
		GOOS=js GOARCH=wasm go list -e -tags "$tags" -json ./... | jq -r --arg m "$M" "$edges"
	done
} | sed "s#$M/##g; s#^$M #t3-cx-terminal-program-root #; s# $FILES/# #" | grep -v "^tests/" | sort -u >"$E"
go list -e ./... | sed "s#^$M/##; s#^${M}\$#t3-cx-terminal-program-root#" | grep -v "^tests/" | tiers_check
rc=$?
module_check $FILES || rc=1
module_check $TASKS || rc=1
grep -v '^#' scripts-check/package-tiers-allowed.txt | grep . | while read -r l; do
	grep -qxF "$l" "$S" || echo "fixed, remove from scripts-check/package-tiers-allowed.txt: $l"
done | grep . && rc=1
deep=$( (find . -path ./vendor -prune -o -path ./.git -prune -o -path ./.claude -prune -o -path ./$FILES -prune -o -path ./$TASKS -prune -o -path "./tests/*/*_test.go" -prune -o -name '*.go' -print | awk -F/ 'NF > 3'; find ./$FILES ./$TASKS -name '*.go' | awk -F/ 'NF > 4') )
[ -n "$deep" ] && { echo "go files deeper than <folder>/<file>.go:"; echo "$deep"; rc=1; }
# A program for developers is a command of cx or a Go test, not a tool.
tools=$(find . -maxdepth 1 -path ./tools -type d)
[ -n "$tools" ] && { echo "folder of the deleted system tools, use a command of cx or a Go test under tests/:"; echo "$tools"; rc=1; }
rm -f "$E" "$S"
exit $rc
