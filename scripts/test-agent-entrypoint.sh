#!/usr/bin/env bash
set -euo pipefail

check=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)/check-agent-entrypoint.sh
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
git -C "$tmp" init -q
printf '# Agent instructions\n' > "$tmp/AGENTS.md"

pass() {
  bash "$check" "$tmp"
}
fail() {
  if bash "$check" "$tmp" > "$tmp/result" 2>&1; then
    printf 'gate passed with %s\n' "$1" >&2
    exit 1
  fi
  grep -Fq -- "$1" "$tmp/result"
}

fail 'regular root AGENTS.md'
git -C "$tmp" add AGENTS.md
pass
for path in docs/AGENTS.md .cursor/rules/deep/example.mdc docs/.clinerules/rules.md CONTEXT.md; do
  mkdir -p -- "$tmp/$(dirname -- "$path")"
  touch -- "$tmp/$path"
  pass # Untracked local configuration does not enter CI.
  git -C "$tmp" add -- "$path"
  fail "$path"
  git -C "$tmp" rm -qf -- "$path"
done
git -C "$tmp" rm -q --cached AGENTS.md
touch -- "$tmp/tracked"
git -C "$tmp" add tracked
fail 'regular root AGENTS.md'
mv -- "$tmp/AGENTS.md" "$tmp/real-agents.md"
ln -s real-agents.md "$tmp/AGENTS.md"
git -C "$tmp" add AGENTS.md
rm -- "$tmp/AGENTS.md"
cp -- "$tmp/real-agents.md" "$tmp/AGENTS.md"
fail 'regular root AGENTS.md'
git -C "$tmp" add AGENTS.md
pass
