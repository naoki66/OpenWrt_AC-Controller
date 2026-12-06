#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
    echo "Usage: $0 OUTPUT_DIR [SOURCE_COMMIT]" >&2
    exit 2
fi

output=$1
agent=agent/openwrt/ac-agent/Makefile
controller=agent/openwrt/ac-controller/Makefile
if [ "$#" -eq 2 ]; then
    commit=$(git rev-parse --verify "$2^{commit}")
    expected_hash=
else
    commit=$(sed -n 's/^PKG_SOURCE_VERSION:=//p' "$agent")
    expected_hash=$(sed -n 's/^PKG_HASH:=//p' "$agent")
    if [[ ! "$commit" =~ ^[0-9a-f]{40}$ || ! "$expected_hash" =~ ^[0-9a-f]{64}$ ]] ||
        [ "$commit" != "$(sed -n 's/^PKG_SOURCE_VERSION:=//p' "$controller")" ] ||
        [ "$expected_hash" != "$(sed -n 's/^PKG_HASH:=//p' "$controller")" ]; then
        echo "Both OpenWrt Go packages must use the same source commit and SHA-256" >&2
        exit 1
    fi
fi

name=openwrt-ac-controller-$commit
mkdir -p "$output"
archive=$output/$name.tar.gz
# Pass an explicit Git abbreviation and gzip level so user configuration does
# not change the archive. gzip -n omits its timestamp and input file name.
git -c core.abbrev=12 archive --format=tar --prefix="$name/" "$commit" | gzip -n -9 > "$archive"
if [ -n "$expected_hash" ]; then
    printf '%s  %s\n' "$expected_hash" "$archive" | sha256sum -c -
else
    sha256sum "$archive"
fi
