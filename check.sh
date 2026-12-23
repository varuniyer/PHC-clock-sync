#!/usr/bin/env bash
# This script runs every check of this repository, as root on a throwaway Fedora instance with the newest stable Go on PATH.
# $1 is a checkout of confined. The checks run as nobody on copies of the checkouts.
set -euo pipefail
# The lock makes the checks of the other repositories on this instance wait, because one dnf runs at a time.
flock /var/tmp/check-dnf.lock dnf -y -q install git diffutils findutils util-linux
work=$(mktemp -d /var/tmp/c.XXXXXX)
trap 'rm -rf "$work"' EXIT
cp -a "$(dirname "$(realpath "$0")")" "$work/repository"
cp -a "$(realpath "$1")" "$work/confined"
mkdir "$work/home" "$work/tmp"
chown -R nobody:nobody "$work"
chmod 755 "$work"
# /tmp is memory on Fedora, so builds and tests write under $work.
export work CGO_ENABLED=0 GOFLAGS='-trimpath -buildvcs=false' architectures='arm64 amd64'

# in_parallel runs each command in the background, prints each log whole, and fails if any command failed. A
# background job starts with SIGINT and SIGQUIT ignored, which the tests of signals must not inherit.
in_parallel() {
    local command pid status=0 index=0 pids=() logs=()
    for command in "$@"; do
        logs+=("$(mktemp "$work/tmp/log.XXXXXX")")
        (trap - INT QUIT; $command) > "${logs[-1]}" 2>&1 &
        pids+=($!)
    done
    for command in "$@"; do
        pid=${pids[index]}
        if wait "$pid"; then echo "=== The check $command passed."; else echo "=== The check $command failed."; status=1; fi
        cat "${logs[index]}"
        index=$((index + 1))
    done
    return "$status"
}

static_checks() {
    unformatted=$("$(go env GOROOT)/bin/gofmt" -l .)
    [ -z "$unformatted" ] || { echo "gofmt would change these files: $unformatted"; exit 1; }
    for architecture in $architectures; do
        GOARCH=$architecture go vet ./...
    done
    outside=$(go list -deps -f '{{with .Module}}{{if not .Main}}{{$.ImportPath}}{{end}}{{end}}' .)
    [ -z "$outside" ] || { echo "These packages come from outside the standard library: $outside"; exit 1; }
    go run golang.org/x/vuln/cmd/govulncheck@latest ./...
}

cross_builds() {
    for architecture in $architectures; do
        GOARCH=$architecture go build -o "$work/phc-clock-sync-linux-$architecture" .
    done
}

# confined's analyzer fails on an access that it cannot derive from the source.
accesses() {
    go build -C "$work/confined/generator" -o "$work/bin/" ./go-accesses
    for architecture in $architectures; do
        GOARCH=$architecture "$work/bin/go-accesses" .
    done
}

unprivileged_checks() {
    cd "$work/repository"
    in_parallel static_checks 'go test ./...' cross_builds accesses
}
export -f unprivileged_checks in_parallel static_checks cross_builds accesses
setpriv --reuid=nobody --regid=nobody --clear-groups --no-new-privs env -u GOPATH -u GOCACHE -u GOMODCACHE -u XDG_CACHE_HOME HOME="$work/home" TMPDIR="$work/tmp" SHELL=/bin/bash bash -euo pipefail -c unprivileged_checks
