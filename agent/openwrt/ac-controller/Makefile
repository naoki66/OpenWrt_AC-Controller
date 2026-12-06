# OpenWrt package: AC controller (management side).
#
# This repository's agent/openwrt directory is a feed root shared with ac-agent.
# On OpenWrt main a git feed can be pointed at that subdirectory:
#
#   src-git --root=agent/openwrt ac_agent https://github.com/naoki66/OpenWrt_AC-Controller.git
#
# Older feeds scripts (24.10 and earlier) have no --root flag; use a local
# checkout instead:
#
#   src-link ac_agent /path/to/ac-controller/agent/openwrt
#
# The controller is a single static Go binary with the web UI embedded, so the
# package is just the binary, a procd init script and one UCI file. It does not
# depend on LuCI: the UI is served on TCP 8090 by the controller itself.
#
# The release archive is shared with ac-agent and verified before unpacking.
#
# The package needs the packages feed for golang-package.mk, and the buildroot's
# Go must satisfy the go directive in go.mod.

include $(TOPDIR)/rules.mk

PKG_NAME:=ac-controller
PKG_VERSION:=0.2.2
PKG_RELEASE:=1
PKG_LICENSE:=MIT
PKG_LICENSE_FILES:=LICENSE
PKG_MAINTAINER:=naoki66 <naoki66@163.com>

PKG_SOURCE_VERSION:=63eb2e5f77421833e3d5ce423d4e9d1e78fe9a5e
PKG_SOURCE:=openwrt-ac-controller-$(PKG_SOURCE_VERSION).tar.gz
PKG_SOURCE_URL:=https://github.com/naoki66/OpenWrt_AC-Controller/releases/download/v0.7.9
PKG_HASH:=cfe31c52bca8dde8fd319abf3f62bd39e0ca09e291be362c37e6b23d67f9e3d6
UNPACK_CMD=gzip -dc $(DL_DIR)/$(PKG_SOURCE) | $(TAR) -xf - --strip-components=1 -C $(1)

PKG_BUILD_DEPENDS:=golang/host
PKG_BUILD_PARALLEL:=1

GO_PKG:=github.com/naoki66/ac-controller
GO_PKG_BUILD_PKG:=github.com/naoki66/ac-controller/controller/cmd/ac
GO_PKG_LDFLAGS_X:= \
	github.com/naoki66/ac-controller/shared/version.Version=$(PKG_VERSION) \
	github.com/naoki66/ac-controller/shared/version.Commit=$(PKG_SOURCE_VERSION)

include $(INCLUDE_DIR)/package.mk
include $(TOPDIR)/feeds/packages/lang/golang/golang-package.mk

define Package/ac-controller
  SECTION:=net
  CATEGORY:=Network
  TITLE:=Web AC controller for OpenWrt APs
  URL:=https://github.com/naoki66/OpenWrt_AC-Controller
  DEPENDS:=$(GO_ARCH_DEPENDS)
endef

define Package/ac-controller/conffiles
/etc/config/ac-controller
endef

# GoBinPackage would install the build binary as /usr/bin/ac; a generic name
# like that is too easy to collide with on a router, so install it explicitly
# under the service name and point the init script at it.
define Package/ac-controller/install
	$(INSTALL_DIR) $(1)/usr/sbin
	$(INSTALL_BIN) $(GO_PKG_BUILD_BIN_DIR)/ac $(1)/usr/sbin/ac-controller

	$(INSTALL_DIR) $(1)/etc/init.d
	$(INSTALL_BIN) ./files/ac-controller.init $(1)/etc/init.d/ac-controller

	$(INSTALL_DIR) $(1)/etc/config
	$(INSTALL_CONF) ./files/ac-controller.config $(1)/etc/config/ac-controller

	# Keep the controller identity and templates across sysupgrade. Without this
	# the box comes back as a fresh controller and every AP has to be adopted
	# again, because the pinned signing key no longer matches.
	$(INSTALL_DIR) $(1)/lib/upgrade/keep.d
	$(INSTALL_DATA) ./files/ac-controller.keep $(1)/lib/upgrade/keep.d/ac-controller
endef

$(eval $(call GoBinPackage,ac-controller))
$(eval $(call BuildPackage,ac-controller))
