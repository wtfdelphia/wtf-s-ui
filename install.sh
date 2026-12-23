#!/bin/bash
# Shim on main (rules §4.6.2): main is the official archive plus this shim.
# Stock qs1 entry points fetch main/install.sh; forward them to the fork's
# latest release install.sh (fetched by tag). Never fall back to upstream.
set -u
REPO="wtfdelphia/wtf-s-ui"

# Refuse in-container install/update: swap the image instead (purge exempt).
if [[ "${1:-}" != "purge" && "${1:-}" != "uninstall" && "${1:-}" != "--purge" ]]; then
    if [[ -f /.dockerenv ]] || grep -qaE 'docker|containerd|kubepods' /proc/1/cgroup 2>/dev/null; then
        echo "Refusing to run install/update inside a container. Pull the new image instead: ghcr.io/${REPO}:latest" >&2
        exit 1
    fi
fi

latest_tag() {
    curl -sI "https://github.com/${REPO}/releases/latest" \
        | tr -d '\r' | sed -n 's#^[Ll]ocation:.*/tag/##p' | head -1
}

# Version-like argument (e.g. v1.6.3-qs2 or 1.6.3-qs2): fetch that tag's
# installer; purge/uninstall and no-arg use latest.
tag=""
case "${1:-}" in
    ""|purge|uninstall|--purge) tag=$(latest_tag) ;;
    v[0-9]*|[0-9]*)
        tag="$1"
        [[ "$tag" == v* ]] || tag="v$tag"
        ;;
    *) tag=$(latest_tag) ;;
esac
if [[ -z "$tag" ]]; then
    echo "Failed to resolve latest ${REPO} release tag; not falling back to upstream." >&2
    exit 1
fi

raw="https://raw.githubusercontent.com/${REPO}/${tag}/install.sh"
tmp=$(mktemp /tmp/s-ui-install-shim.XXXXXX.sh)
trap 'rm -f "$tmp"' EXIT
ok=0
for src in "$raw" "https://ghfast.top/$raw" "https://gh-proxy.com/$raw" "https://ghproxy.net/$raw"; do
    if curl -Ls --max-time 30 -o "$tmp" "$src" && bash -n "$tmp" 2>/dev/null; then
        ok=1; break
    fi
done
if [[ "$ok" != 1 ]]; then
    echo "Failed to download install.sh for ${tag} (direct + mirrors); not falling back to upstream." >&2
    exit 1
fi
bash "$tmp" "$@"
