#!/bin/sh
# Clicks through the app in the system Chrome, against a throwaway database.
set -e
cd "$(dirname "$0")/../.."
dir=$(mktemp -d)
export DATABASE_URL="sqlite:$dir/e2e.db" SERVER_PORT=8099
./app migrate --force >/dev/null
./app serve >"$dir/server.log" 2>&1 &
server=$!
trap 'kill $server' EXIT
sleep 2
SHOTS="$dir" bun tests/browser/e2e.js
echo "screenshots and log: $dir"
