#!/usr/bin/env bash
# Build the AP-side packages inside an official OpenWrt SDK container.
#
# Called by .github/workflows/openwrt-packages.yml:
#   docker run --rm --entrypoint /bin/bash \
#     -v <repo>/agent/openwrt:/feed:ro \
#     -v <repo>/.github/scripts:/scripts:ro \
#     -v <artifacts>:/artifacts \
#     -e SDK_TAG -e REQUIRED_GO -e BUILD_CONTROLLER \
#     ghcr.io/openwrt/sdk:<tag> /scripts/build-openwrt-packages.sh
#
# The whole repository is deliberately NOT mounted as the feed: agent/openwrt
# is the feed root, and a src-link to that directory gives us exactly the three
# package Makefiles without the Go sources being scanned as packages.

set -euo pipefail

: "${SDK_TAG:?SDK_TAG is required}"

echo "::group::Locate SDK root ($SDK_TAG)"
# Snapshot images ship a setup.sh that downloads/extracts the SDK first.
if [ -f setup.sh ]; then
    bash setup.sh
fi
if [ ! -f feeds.conf.default ]; then
    sdk_dir=$(find / -maxdepth 5 -name feeds.conf.default -type f -printf '%h\n' 2>/dev/null | head -n 1)
    if [ -z "$sdk_dir" ]; then
        echo "::error::Cannot locate the extracted SDK (feeds.conf.default)"
        exit 1
    fi
    cd "$sdk_dir"
fi
pwd
echo "::endgroup::"

echo "::group::Pre-seed Go source tarballs"
# The Go package Makefiles verify the shared release archive with PKG_HASH.
if [ -d /dl ] && compgen -G '/dl/openwrt-ac-controller-*.tar.gz' > /dev/null; then
    mkdir -p dl
    cp -f /dl/openwrt-ac-controller-*.tar.gz dl/
    ls -lh dl/openwrt-ac-controller-*.tar.gz
else
    echo "::notice::No source archive seed; the SDK will download the release asset"
fi
echo "::endgroup::"

echo "::group::Configure feeds"
# feeds.conf.default points at git.openwrt.org; GitHub mirrors are much more
# reliable from CI. Same rewrite used by openwrt/gh-action-sdk.
sed -e 's,https://git.openwrt.org/feed/,https://github.com/openwrt/,' \
    -e 's,https://git.openwrt.org/openwrt/,https://github.com/openwrt/,' \
    -e 's,https://git.openwrt.org/project/,https://github.com/openwrt/,' \
    feeds.conf.default > feeds.conf
printf 'src-link ac_agent /feed/\n' >> feeds.conf
cat feeds.conf
echo "::endgroup::"

echo "::group::feeds update / install"
./scripts/feeds update -a
# golang/host provides the Go toolchain and golang-package.mk; luci-base is the
# metadata dependency of luci-app-ac-agent. Install only what we need instead
# of `feeds install -a`, which would link several thousand packages.
./scripts/feeds install -p packages golang
./scripts/feeds install -p luci luci-base \
    || echo "::warning::luci-base could not be installed; luci.mk metadata may warn"
./scripts/feeds install -p ac_agent -f -a
echo "::endgroup::"

echo "::group::Go toolchain compatibility"
# The pinned source archive can declare an older Go than the release workflow.
# Select the workflow's toolchain explicitly so Go can fetch it from the module
# proxy even when the archive's go.mod would allow the SDK's bundled version.
go_toolchain=auto
if [ -n "${REQUIRED_GO:-}" ]; then
    go_toolchain="go${REQUIRED_GO}"
fi
golang_mk=feeds/packages/lang/golang/golang-package.mk
if [ -f "$golang_mk" ] && grep -q 'GOTOOLCHAIN=local' "$golang_mk"; then
    sed -i "s/GOTOOLCHAIN=local/GOTOOLCHAIN=$go_toolchain/" "$golang_mk"
else
    export GOTOOLCHAIN="$go_toolchain"
fi
echo "::notice::$SDK_TAG: GOTOOLCHAIN=$go_toolchain"
echo "::endgroup::"

echo "::group::Build packages"
make defconfig
# CONFIG_SIGNED_PACKAGES= keeps the packages unsigned: installing them from a
# local file already needs --allow-untrusted on apk, and no signing key exists
# in CI. gh-action-sdk passes the same empty override.
make V=s CONFIG_SIGNED_PACKAGES= "-j$(nproc)" package/ac-agent/compile
make V=s CONFIG_SIGNED_PACKAGES= "-j$(nproc)" package/luci-app-ac-agent/compile
if [ "${BUILD_CONTROLLER:-false}" = "true" ]; then
    make V=s CONFIG_SIGNED_PACKAGES= "-j$(nproc)" package/ac-controller/compile
fi
echo "::endgroup::"

echo "::group::Collect packages"
mkdir -p bin /artifacts
# An explicit whitelist, not a "*ac-*" glob: the SDK tree also builds luac-*
# (a dependency pulled in by the LuCI feed), and "luac-" matches the glob —
# v0.7.5's Release shipped luac-5.1.5-r11.apk because of it. Name the four
# packages this repo actually produces instead; luci.mk also emits
# luci-i18n-ac-agent-zh-cn, covered by the luci-i18n-ac-agent prefix.
find bin -type f \( -name '*.ipk' -o -name '*.apk' \) \( \
    -name 'ac-agent-*' -o \
    -name 'ac-controller-*' -o \
    -name 'luci-app-ac-agent-*' -o \
    -name 'luci-i18n-ac-agent-*' \) \
    -exec cp -f {} /artifacts/ \;
count=$(find /artifacts -maxdepth 1 -type f \( -name '*.ipk' -o -name '*.apk' \) | wc -l)
if [ "$count" -eq 0 ]; then
    echo "::error::No ipk/apk produced for $SDK_TAG"
    find bin -maxdepth 5 -type f | head -n 50 || true
    exit 1
fi
echo "::notice::$SDK_TAG produced $count package(s)"
ls -lh /artifacts
echo "::endgroup::"
