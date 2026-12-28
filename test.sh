#!/bin/sh
# Run all tests via fixed bin/*.test paths, so PortMaster (and other
# firewalls) remember one allow rule per package instead of prompting
# for a new random go-build<random> temp path on every `go test ./...` run.
# Usage: ./test.sh [package]   (package: i18n, model, rpc, ui — default: all)
set -eu
cd "$(dirname "$0")"
mkdir -p bin

run_pkg() {
	echo "==> go test -c -o bin/$1.test ./internal/$1"
	go test -c -o "bin/$1.test" "./internal/$1"
	echo "==> ./bin/$1.test"
	"./bin/$1.test"
}

case "${1:-}" in
	"") run_pkg i18n; run_pkg model; run_pkg rpc; run_pkg ui ;;
	i18n|model|rpc|ui) run_pkg "$1" ;;
	*) echo "Unknown package '$1' — use i18n, model, rpc, ui, or no argument for all."; exit 2 ;;
esac
echo "Done. All test packages passed."
