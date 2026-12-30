#!/bin/sh
# Checks the file name rule of docs/Conventions.md (#754). A Go file in a tier
# folder is lower case words joined by hyphens, two or more, before any _suffix
# such as _test, _js or _tinygo. A _gid and a _mng file has the name of its object,
# which may be one word.
export LC_ALL=C
F=$(mktemp)
find . -path './t[0-9]*-*/*.go' | sed 's#^\./##' | awk '{
	base = $0; sub(/^.*\//, "", base); sub(/\.go$/, "", base)
	subject = base; sub(/_.*$/, "", subject)
	if (base ~ /^[a-z0-9]+_(gid|mng)$/) next
	if (subject !~ /^[a-z0-9]+(-[a-z0-9]+)+$/) print
}' | sort >"$F"
rc=0
for f in $(cat "$F"); do echo "file name is not two or more lower case words joined by hyphens, name it after what it declares: $f"; rc=1; done
echo "$(wc -l <"$F") Go file names break the rule"
rm -f "$F"
exit $rc
