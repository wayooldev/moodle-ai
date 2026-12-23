#!/usr/bin/env bash
set -euo pipefail

PIN="1.5.0"

host="unavailable"
if command -v bun >/dev/null 2>&1; then
  host="$(bun --version || true)"
fi
echo "vercel-bun: host bun ${host}, pin ${PIN}"

if [[ "${host}" == "${PIN}" ]]; then
  BUN=(bun)
else
  export BUN_INSTALL="${TMPDIR:-/tmp}/moodle-ai-bun-home"
  if [[ ! -x "${BUN_INSTALL}/bin/bun" ]]; then
    echo "vercel-bun: installing bun ${PIN} from bun.sh into ${BUN_INSTALL}"
    curl -fsSL https://bun.sh/install | bash -s "bun-v${PIN}"
  fi
  BUN=("${BUN_INSTALL}/bin/bun")
fi

ver="$("${BUN[@]}" --version)"
echo "vercel-bun: using bun ${ver}"
if [[ "${ver}" != "${PIN}" ]]; then
  echo "vercel-bun: expected bun ${PIN}, got ${ver}" >&2
  exit 1
fi

exec "${BUN[@]}" "$@"
