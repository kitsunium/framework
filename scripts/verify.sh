#!/usr/bin/env bash
# Run from the repository root. The checker lives in its own module so it
# never becomes a dependency of a product importing the application package.
set -euo pipefail

export GOENV=off GOWORK=off GOTOOLCHAIN=local GOMAXPROCS=1 GOFLAGS=-p=1
root=$(pwd -P)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT

(cd tools/check && go build -mod=readonly -o "$tmp/check" .)
if [[ ${1:-} == generate ]]; then
    (cd tools/check && go generate .)
fi
"$tmp/check" -root "$root"

run_modules() {
    local kind dir module version
    while IFS=$'\t' read -r kind dir module version; do
        [[ "$kind" == kind ]] && continue
        echo "$kind $module (Go $version)"
        (
            cd "$dir"
            "$@" </dev/null
        )
    done < "$root/design/modules.tsv"
}

test_module() {
    if ! go test -mod=readonly -count=1 -p 1 -parallel 1 -json ./... > "$tmp/events"; then
        tail -n 50 "$tmp/events" >&2
        return 1
    fi
    "$tmp/check" -tests < "$tmp/events"
}

lint_module() {
    go mod tidy -diff
    go mod verify
    go vet -mod=readonly ./...
}

case ${1:-verify} in
    generate) run_modules go generate ./... ;;
    build) run_modules go build -mod=readonly -o /dev/null ./... ;;
    test) run_modules test_module ;;
    lint|verify)
        gofmt -l . > "$tmp/format"
        if [[ -s "$tmp/format" ]]; then
            cat "$tmp/format" >&2
            exit 1
        fi
        run_modules lint_module
        if [[ ${1:-verify} == verify ]]; then
            run_modules go build -mod=readonly -o /dev/null ./...
            run_modules test_module
            run_modules go generate ./...
            git diff --exit-code
            git ls-files --others --exclude-standard > "$tmp/new"
            if [[ -s "$tmp/new" ]]; then
                cat "$tmp/new" >&2
                exit 1
            fi
        fi ;;
    *) echo "unknown action $1" >&2; exit 2 ;;
esac
