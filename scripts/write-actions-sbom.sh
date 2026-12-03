#!/usr/bin/env bash
# CycloneDX 1.6 SBOM of Actions pinned directly in .github/workflows.
# Transitive actions inside composite actions are not expanded.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
out="${1:-$root/dist/github-actions.cdx.json}"
revision="$(grep -o '"catalogRevision": "[^"]*"' "$root/catalog/portfolio-catalog.json" | head -n 1 | cut -d'"' -f4)"
if [[ -z "$revision" ]]; then
  echo "FAIL: catalogRevision not found" >&2
  exit 1
fi
timestamp="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

declare -A seen=()
pins=()
shopt -s nullglob
for file in "$root"/.github/workflows/*.yml "$root"/.github/workflows/*.yaml; do
  while IFS= read -r line || [[ -n "$line" ]]; do
    code="${line%%#*}"
    trimmed="${code#"${code%%[![:space:]]*}"}"
    if [[ "$trimmed" != uses:* ]]; then
      continue
    fi
    uses="${trimmed#uses:}"
    uses="${uses#"${uses%%[![:space:]]*}"}"
    uses="${uses%%[[:space:]]*}"
    uses="${uses#\"}"
    uses="${uses%\"}"
    uses="${uses#\'}"
    uses="${uses%\'}"
    if [[ -n "$uses" ]]; then
      if [[ "$uses" != ./* && "$uses" =~ ^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)(/[A-Za-z0-9_./-]+)?@([0-9a-f]{40})$ ]]; then
        name="${BASH_REMATCH[1]}"
        sha="${BASH_REMATCH[3]}"
        key="${name}@${sha}"
        if [[ -z "${seen[$key]+x}" ]]; then
          seen[$key]=1
          pins+=("$key")
        fi
      fi
    fi
  done < "$file"
done

if [[ ${#pins[@]} -eq 0 ]]; then
  echo "FAIL: no SHA-pinned actions to record" >&2
  exit 1
fi

mkdir -p "$(dirname "$out")"
{
  echo '{'
  echo '  "bomFormat": "CycloneDX",'
  echo '  "specVersion": "1.6",'
  echo '  "version": 1,'
  echo '  "metadata": {'
  echo "    \"timestamp\": \"${timestamp}\","
  echo '    "component": {'
  echo '      "type": "application",'
  echo '      "name": "COPUR/COPUR",'
  echo "      \"version\": \"${revision}\""
  echo '    }'
  echo '  },'
  echo '  "components": ['
  last=$(( ${#pins[@]} - 1 ))
  for i in "${!pins[@]}"; do
    key="${pins[$i]}"
    name="${key%@*}"
    sha="${key##*@}"
    comma=","
    if [[ "$i" -eq "$last" ]]; then
      comma=""
    fi
    echo '    {'
    echo '      "type": "library",'
    echo "      \"name\": \"${name}\","
    echo "      \"version\": \"${sha}\","
    echo "      \"purl\": \"pkg:github/${name}@${sha}\","
    echo '      "properties": ['
    echo '        {"name": "scope", "value": "direct-workflow-pin"}'
    echo '      ]'
    echo "    }${comma}"
  done
  echo '  ]'
  echo '}'
} > "$out"

echo "OK: wrote ${#pins[@]} components to ${out#"$root"/}"
