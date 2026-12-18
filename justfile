# Pinned tool versions; keep them in sync with .github/workflows/ci.yml
# and, for GoReleaser, .github/workflows/release.yml.
golangci_lint_version := "v2.15.0"
govulncheck_version := "v1.9.0"
goreleaser_version := "v2.20.3"

default:
    just --list

build:
    go build -gcflags='all=-N -l'

install:
    go install

run: build
    ./jstlogger

test:
    go test ./... -short

format:
    gofmt -w .

vendor:
    go mod tidy && go mod vendor

generate:
    go generate ./...

lint:
    golangci-lint run

vuln:
    govulncheck ./...

# Dry-run a release: check the GoReleaser config, build a snapshot into dist/.
release-check:
    goreleaser check
    goreleaser release --snapshot --clean

# Point the Claude Code plugin at a release, such as 0.2.0, before tagging
# it v0.2.0: the plugin's version, and the tag its marketplace fetches it
# from. Users stay on their cached plugin until the version changes.
plugin-version version:
    #!/usr/bin/env bash
    set -euo pipefail
    if [[ ! "{{version}}" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
        echo "plugin-version: give a version such as 0.2.0, without the v" >&2
        exit 1
    fi
    for f in plugin/.claude-plugin/plugin.json .claude-plugin/marketplace.json; do
        case "$f" in
        plugin/*) filter='.version = $v' ;;
        *) filter='.plugins[0].source.ref = "v" + $v' ;;
        esac
        jq --arg v "{{version}}" "$filter" "$f" > "$f.tmp"
        mv "$f.tmp" "$f"
    done

# Preview the docs site at http://localhost:1313/jstlogger/, rebuilding as
# pages change. Needs Hugo (CI pins it in .github/workflows/docs.yml) and Go.
docs:
    cd docs && hugo server

# Build the docs site into docs/public, failing on broken links, as CI does.
docs-build:
    cd docs && hugo --gc --minify

# Refresh the embedded DXCC country file, and its copyright notice, from
# AD1C's Big CTY release on country-files.com.
cty:
    #!/usr/bin/env bash
    set -euo pipefail
    tmp=$(mktemp -d)
    trap 'rm -rf "$tmp"' EXIT
    curl -fsSL -o "$tmp/bigcty.zip" https://www.country-files.com/bigcty/download/bigcty.zip
    unzip -p "$tmp/bigcty.zip" cty.csv > internal/dxcc/cty.csv
    unzip -p "$tmp/bigcty.zip" copyright.txt > internal/dxcc/cty-copyright.txt

# Regenerate THIRD_PARTY_LICENSES from the module cache. Run it after
# changing dependencies; CI fails if the committed file is out of date.
licenses:
    scripts/third-party-licenses.sh

# Install the pinned lint, vulnerability and release tools into $GOBIN.
tools:
    go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@{{golangci_lint_version}}
    go install golang.org/x/vuln/cmd/govulncheck@{{govulncheck_version}}
    go install github.com/goreleaser/goreleaser/v2@{{goreleaser_version}}
