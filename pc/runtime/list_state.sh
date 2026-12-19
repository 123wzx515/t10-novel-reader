#!/bin/sh
# Output the device library and per-book reading positions in one call.
dir=/mnt/app/novel
if [ -f "$dir/library.tsv" ]; then
	cat "$dir/library.tsv"
fi
echo "@@PROGRESS@@"
if [ -d "$dir/books" ]; then
	for f in "$dir"/books/*.pos; do
		[ -f "$f" ] || continue
		b=$(basename "$f" .pos)
		printf '%s\t' "$b"
		cat "$f"
		echo
	done
fi
