#!/usr/bin/env bash
# Usage: ./new.sh <day>   Creates dayNN/ from _template/.
set -euo pipefail

day=$(printf '%02d' "$((10#${1:?usage: ./new.sh <day>}))")
dir="day$day"

if [[ -e $dir ]]; then
  echo "$dir already exists" >&2
  exit 1
fi

cp -r _template "$dir"
mv "$dir/dayNN.go" "$dir/day$day.go"
mv "$dir/dayNN_test.go" "$dir/day${day}_test.go"
sed -i "s/dayNN/day$day/g; s/day NN/day $((10#$day))/" "$dir"/*.go
echo "Created $dir. Register it in cmd/aoc/main.go and save your input to $dir/input.txt."
