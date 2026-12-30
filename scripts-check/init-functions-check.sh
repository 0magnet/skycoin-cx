#!/bin/sh
# Checks the init rule in README.md. No func init() outside package main.
F=$(mktemp)
find . -path ./vendor -prune -o -path ./.git -prune -o -path ./.claude -prune -o -name '*.go' -print |
	xargs grep -l '^func init()' | sed 's#^\./##' | while read -r f; do
	grep -q '^package main$' "$f" || echo "$f"
done | sort >"$F"
rc=0
for f in $(cat "$F"); do echo "func init() outside main, call an explicit Init from main instead: $f"; rc=1; done
echo "$(wc -l <"$F") files with func init() outside main"
rm -f "$F"
exit $rc
