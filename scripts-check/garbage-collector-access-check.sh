#!/bin/sh
# Checks the GC reach rules of docs/GarbageCollector.md. The vm and the IR
# base do not import t1-cx-compiler-program-syntax-tree, which holds the collector, and every
# other reach into the heap and the collector has a GCREACH comment directly
# above it or above its function. With -l it also
# lists every reach as path:line, for the table in the document.
export LC_ALL=C
rc=0
list=0
[ "$1" = -l ] && list=1
for dir in t2-cx-runtime-compiled-program t2-cx-runtime-compiled-program-virtual-machine; do
	for file in "$dir"/*.go; do
		case "$file" in *_test.go) continue ;; esac
		if grep -n '"github.com/skycoin/skycoin-cx/t1-cx-compiler-program-syntax-tree"' "$file"; then
			echo "$file imports t1-cx-compiler-program-syntax-tree, which holds the collector. $dir stays GC free."
			rc=1
		fi
	done
done
find . -path ./vendor -prune -o -path ./.git -prune -o -path ./.claude -prune -o -name '*.go' -print |
	sed 's#^\./##' | grep -v '_test\.go$' |
	grep -v -x -E 't1-cx-compiler-program-syntax-tree/(garbage-collector|garbage-collector-type-cache|gc-collection|collection-[a-z-]+|pointer-to-follow|reference-layout[a-z-]*)\.go' | sort |
	xargs awk -v list="$list" '
function reach(line) {
	if (line ~ /"github\.com\/skycoin\/skycoin-cx\/t1-cx-compiler-program-syntax-tree"/)
		return FILENAME ~ /^(t2-cx-runtime-syntax-tree-interpreter|t2-cx-built-in-package-registration-of-minimum-packages|t3-cx-terminal-program-virtual-machine-or-interpreter-choice|t2-cx-compiler-syntax-tree-to-compiled-program|t2-cx-runtime-language-opcodes)\//
	if (line ~ /^func (\([^)]*\) )?(GarbageCollectorCheck|GarbageCollectorTrigger|SequenceAllocate|StrAllocate|StrAllocateAt|StrBytesAllocateAt|EscapedAllocate|SliceResizeEx|MemoryResize|gcFrameRoots|gcGlobalRoots)\(/)
		return 0
	if (line ~ /(^|[^A-Za-z0-9_])(GarbageCollectorCheck|GarbageCollectorTrigger|GarbageCollectorCollect|SequenceAllocate|StrAllocate|StrAllocateAt|StrBytesAllocateAt|EscapedAllocate|SliceResizeEx|MemoryResize|gcFrameRoots|gcGlobalRoots)\(/)
		return 1
	if (line ~ /(^|[^A-Za-z0-9_])(ListOfSlots|ListOfPointers)([^A-Za-z0-9_]|$)/)
		return 1
	return line ~ /Heap\.(Pressure|PressureLimit|Types|Roots|Collector)([^A-Za-z0-9_]|$)/
}
FNR == 1 { block = 0; funccovered = 0; infunc = 0 }
/^[ \t]*\/\// { if ($0 ~ /GCREACH:/) block = 1; next }
/^[ \t]*$/ { block = 0; next }
{
	if (reach($0)) {
		if (block || (infunc && funccovered)) {
			covered++
			if (list) print FILENAME ":" FNR
		}
		else {
			print FILENAME ":" FNR ": GC reach without a GCREACH comment: " $0
			missing++
		}
	}
	if ($0 ~ /^func /) { infunc = 1; funccovered = block }
	if ($0 ~ /^}/) infunc = 0
	block = 0
}
END {
	print covered + 0 " GC reaches with a GCREACH comment, see docs/GarbageCollector.md"
	exit missing > 0
}' || rc=1
exit $rc
