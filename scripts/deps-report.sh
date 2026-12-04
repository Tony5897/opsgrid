#!/usr/bin/env bash
# Prints a Markdown report of available dependency upgrades. Read-only:
# it never modifies files. Used by `make deps` and the weekly workflow.
set -uo pipefail
cd "$(dirname "$0")/.."
export GOTOOLCHAIN=${GOTOOLCHAIN:-go1.27.4}

echo "# Dependency report"
echo
echo "Generated $(date -u +%Y-%m-%dT%H:%M:%SZ). Upgrades are applied and committed by the maintainer (ADR-022); pnpm refuses releases younger than 24 hours."
echo
echo "## Go modules (direct)"
echo
echo '```'
go list -u -m -f '{{if and (not .Indirect) .Update}}{{.Path}} {{.Version}} -> {{.Update.Version}}{{end}}' all 2>/dev/null | sed '/^$/d' || true
echo '```'
echo
echo "## Go tools (tools/go.mod)"
echo
echo '```'
go list -modfile=tools/go.mod -u -m -f '{{if and (not .Indirect) .Update}}{{.Path}} {{.Version}} -> {{.Update.Version}}{{end}}' all 2>/dev/null | sed '/^$/d' || true
echo '```'
echo
echo "## JavaScript (pnpm)"
echo
echo '```'
pnpm -r outdated 2>/dev/null || true
echo '```'
echo
echo "## Container images"
echo
echo "Pinned in compose.yaml:"
echo
echo '```'
grep -hoE 'image: [^ ]+' compose.yaml | sort -u
echo '```'

echo
echo "Dockerfile base images (multi-architecture index digests):"
echo

go_version=$(sed -n 's/^ARG GO_VERSION=//p' Dockerfile)
node_version=$(sed -n 's/^ARG NODE_VERSION=//p' Dockerfile)

while IFS= read -r ref; do
  ref=${ref//\$\{GO_VERSION\}/$go_version}
  ref=${ref//\$\{NODE_VERSION\}/$node_version}
  tag=${ref%@*}
  pinned_digest=${ref#*@}
  current_digest=$(docker buildx imagetools inspect "$tag" 2>/dev/null | awk '$1 == "Digest:" { print $2; exit }')
  if [[ -z "$current_digest" ]]; then
    echo "- $ref — registry digest unavailable"
  elif [[ "$current_digest" == "$pinned_digest" ]]; then
    echo "- $ref — current"
  else
    echo "- $tag — digest update: $pinned_digest -> $current_digest"
  fi
done < <(awk '$1 == "FROM" { for (i = 2; i <= NF; i++) if ($i !~ /^--/) { print $i; break } }' Dockerfile)

go_minor=${go_version%.*}
latest_go=$(curl -fsSL "https://hub.docker.com/v2/repositories/library/golang/tags?page_size=100&name=$go_minor." 2>/dev/null |
  jq -r '.results[].name' 2>/dev/null |
  grep -E "^${go_minor//./\\.}\\.[0-9]+-trixie$" |
  sort -V |
  tail -1)
if [[ -z "$latest_go" ]]; then
  echo "- golang:$go_version-trixie — newer-tag check unavailable"
elif [[ "$latest_go" != "$go_version-trixie" ]]; then
  echo "- golang:$go_version-trixie — tag update: $latest_go"
else
  echo "- golang:$go_version-trixie — latest $go_minor patch tag"
fi

echo
echo "The rolling node:24-alpine and distroless tags are checked by digest; Go also checks for a newer patch tag in the pinned minor line."
