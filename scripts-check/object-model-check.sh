#!/bin/sh
# Checks the mechanical rules of docs/ObjectModel.md and docs/GidVariants.md.
# A gid file and a manager file have no import, no two objects have the same type
# number, and each number is the one of the table in docs/GidVariants.md. A Def file
# holds one struct and no function, and a Fon or Fof file names no manager, no
# CxIrState and no Create, Find or Remove of a managed type. Every row of
# docs/objectmodel-sites.csv names a comment of its file, and every comment a row.
rc=0
export LC_ALL=C
files=$(find . -path ./vendor -prune -o -path ./.git -prune -o -path ./.claude -prune -o -name '*.go' -print | sed 's#^\./##' | sort)
gid_files=$(echo "$files" | grep '_gid\.go$')
mng_files=$(echo "$files" | grep '_mng\.go$')
for f in $gid_files $mng_files; do
	if grep -nE '^import([^A-Za-z0-9_]|$)' "$f"; then
		echo "$f: a gid or manager file has no import"
		rc=1
	fi
done

# The table is "number object package" and so is the list of the gid files.
table=$(sed -n 's/^| `\(0x[0-9A-F][0-9A-F]\)` | `\([A-Za-z0-9]*\)` | [^|]* | `\([^`]*\)` |.*/\1 \2 \3/p' docs/GidVariants.md | sort)
[ -n "$table" ] || { echo "no type numbers read from docs/GidVariants.md"; exit 1; }
numbers=$(for f in $gid_files; do
	row=$(sed -n 's/^[[:space:]]*\([A-Za-z0-9]*\)GidTypeNumber[[:space:]]*uint8[[:space:]]*= \(0x[0-9A-F][0-9A-F]\)$/\2 \1/p' "$f")
	echo "${row:-none-in-$f} $(dirname "$f")"
done | sort)
for repeated in $(echo "$numbers" | cut -d' ' -f1 | uniq -d); do
	echo "type number $repeated has more than one object: $(echo "$numbers" | sed -n "s/^$repeated \([^ ]*\) .*/\1/p" | paste -sd' ' -)"
	rc=1
done
for repeated in $(echo "$table" | cut -d' ' -f1 | uniq -d); do
	echo "docs/GidVariants.md: type number $repeated has more than one row"
	rc=1
done
if [ "$numbers" != "$table" ]; then
	echo "the gid files and the table in docs/GidVariants.md differ"
	echo "$numbers" | while read -r row; do echo "$table" | grep -qxF "$row" || echo "only in the gid files: $row"; done
	echo "$table" | while read -r row; do echo "$numbers" | grep -qxF "$row" || echo "only in docs/GidVariants.md: $row"; done
	rc=1
fi

objects=$(echo "$numbers" | cut -d' ' -f2 | paste -sd'|' -)
for f in $(echo "$files" | grep '_def\.go$'); do
	types=$(grep -c '^type ' "$f")
	funcs=$(grep -c '^func ' "$f")
	[ "$types" -eq 1 ] && [ "$funcs" -eq 0 ] || { echo "$f: a Def file holds one type and no function, has $types types and $funcs functions"; rc=1; }
done
for f in $(echo "$files" | grep -E '_fo[nf]\.go$'); do
	if grep -nE 'Mng|CxIrState|('"$objects"')(Create|Find|Remove)([^A-Za-z0-9_]|$)' "$f"; then
		echo "$f: a Fon or Fof file names a manager, CxIrState or a manager call"
		rc=1
	fi
done

sites=$(git ls-files -co --exclude-standard -- '*.go' '*.y' ':!vendor' | while read -r f; do [ -f "$f" ] && echo "$f"; done |
	xargs grep -HoE '//.*[Ss]ites?( S[0-9]{4})+' | awk '{ file = $0; sub(/:.*/, "", file); while (match($0, /S[0-9][0-9][0-9][0-9]/)) { print substr($0, RSTART, 5), file; $0 = substr($0, RSTART + 5) } }')
echo "$sites" | awk -F'[ ,]' '
	NR == FNR { found[$1, $2] = 1; commented[$1] = $2; next }
	FNR == 1 { next }
	{
		if ($1 in listed) { print FILENAME ": site " $1 " has two rows"; bad = 1 }
		listed[$1] = 1
		if (!($1 in commented)) { print FILENAME ": site " $1 " is named by no comment, remove the row"; bad = 1 }
		else if (!(($1, $4) in found)) { print FILENAME ": site " $1 " is not in " $4; bad = 1 }
	}
	END {
		for (site in commented) if (!(site in listed)) { print commented[site] ": site " site " has no row in docs/objectmodel-sites.csv"; bad = 1 }
		exit bad
	}' - docs/objectmodel-sites.csv || rc=1

echo "$(echo "$gid_files" | grep -c .) gid files, $(echo "$mng_files" | grep -c .) manager files, $(echo "$files" | grep -c '_def\.go$') Def files, $(echo "$files" | grep -cE '_fo[nf]\.go$') Fon and Fof files, object model ok unless listed above"
exit $rc
