#!/bin/sh
# Checks the no JSON rule of skycoin-cx#509 for every package of the module, its tests
# and every build tag included, except vendor. No CX program links the task server
# module, whose HTTP API speaks JSON, and the file change journal, which stores its
# sequences as JSON for the agents.
found=$(find . -path ./vendor -prune -o -path ./.git -prune -o -path ./.claude -prune -o -path ./t3-cx-terminal-program-cx-task-server-go-module -prune -o -path ./t0-cx-runtime-file-system-go-module/t0-cx-built-in-package-file-change-journal -prune -o -name '*.go' -print |
	xargs grep -l '"encoding/json"' | sed 's#^\./##' | sort)
for f in $found; do echo "encoding/json imported, use the CX text form of t1-cx-runtime-program-network-sockets instead: $f"; done
[ -z "$found" ]
