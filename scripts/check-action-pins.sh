#!/usr/bin/env bash
# Fail if a workflow step references an Action by tag, branch, or floating ref.
# Allowed: a local "./" action, or owner/repo[@path]@<40 lowercase hex>.
set -euo pipefail

root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
fail=0
found=0

shopt -s nullglob
files=("$root"/.github/workflows/*.yml "$root"/.github/workflows/*.yaml)
if [[ ${#files[@]} -eq 0 ]]; then
  echo "FAIL: no workflow files under .github/workflows" >&2
  exit 1
fi

for file in "${files[@]}"; do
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
      found=$((found + 1))
      if [[ "$uses" == ./* ]]; then
        continue
      fi
      if [[ "$uses" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+(/[A-Za-z0-9_./-]+)?@[0-9a-f]{40}$ ]]; then
        continue
      fi
      echo "FAIL: unpinned action in ${file#"$root"/}: $uses" >&2
      fail=1
    fi
  done < "$file"
done

if [[ "$found" -eq 0 ]]; then
  echo "FAIL: no uses: references found" >&2
  exit 1
fi
if [[ "$fail" -ne 0 ]]; then
  exit 1
fi
echo "OK: ${found} action references are SHA-pinned or local"
