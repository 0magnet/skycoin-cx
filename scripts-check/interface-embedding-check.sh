#!/bin/sh
# Checks the interface rule in README.md. No interface embeds another
# interface.
export LC_ALL=C
F=$(mktemp)
go run ./t0-cx-tools-interfacecheck >"$F" || { rm -f "$F"; exit 1; }
rc=0
while read -r l; do echo "interface embeds an interface, list its methods instead: $l"; rc=1; done <"$F"
echo "$(wc -l <"$F") interface embeddings"
rm -f "$F"
exit $rc
