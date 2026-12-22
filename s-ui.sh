#!/bin/bash
# Shim on main (rules §4.6.2): stock qs1 update_shell overwrites /usr/bin/s-ui
# with main/s-ui.sh. Download the latest release's s-ui.sh, self-overwrite
# (when $0 is a regular writable file) and exec it, so the menu does not
# need network on every run. Never fall back to upstream.
set -u
REPO="wtfdelphia/wtf-s-ui"

tag=$(curl -sI "https://github.com/${REPO}/releases/latest" \
    | tr -d '\r' | sed -n 's#^[Ll]ocation:.*/tag/##p' | head -1)
if [[ -z "$tag" ]]; then
    echo "Failed to resolve latest ${REPO} release tag; not falling back to upstream." >&2
    exit 1
fi

raw="https://raw.githubusercontent.com/${REPO}/${tag}/s-ui.sh"
tmp=$(mktemp /tmp/s-ui-shell-shim.XXXXXX.sh)
ok=0
for src in "$raw" "https://ghfast.top/$raw" "https://gh-proxy.com/$raw" "https://ghproxy.net/$raw"; do
    if curl -Ls --max-time 30 -o "$tmp" "$src" && bash -n "$tmp" 2>/dev/null; then
        ok=1; break
    fi
done
if [[ "$ok" != 1 ]]; then
    rm -f "$tmp"
    echo "Failed to download s-ui.sh for ${tag} (direct + mirrors); not falling back to upstream." >&2
    exit 1
fi
chmod +x "$tmp"
if [[ -f "$0" && -w "$0" ]]; then
    mv "$tmp" "$0"
    exec "$0" "$@"
else
    exec bash "$tmp" "$@"
fi
