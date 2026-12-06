# OpenWrt package: AP-side agent (ac-agent).
#
# This repository's agent/openwrt directory is a feed root. On OpenWrt main a
# git feed can be pointed at that subdirectory:
#
#   src-git --root=agent/openwrt ac_agent https://github.com/naoki66/OpenWrt_AC-Controller.git
#
# Older feeds scripts (24.10 and earlier) have no --root flag; use a local
# checkout instead:
#
#   src-link ac_agent /path/to/ac-controller/agent/openwrt
#
# The release archive is shared with ac-controller and verified before unpacking.
#
# This package needs the packages feed for golang-package.mk, and the buildroot's
# Go must satisfy the go directive in go.mod. Older SDKs ship an older Go and
# set GOTOOLCHAIN=local; the release workflow relaxes that in its SDK container.

include $(TOPDIR)/rules.mk

PKG_NAME:=ac-agent
PKG_VERSION:=0.3.2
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
GO_PKG_BUILD_PKG:=github.com/naoki66/ac-controller/agent/cmd/acagent
GO_PKG_LDFLAGS_X:= \
	github.com/naoki66/ac-controller/shared/version.Version=$(PKG_VERSION) \
	github.com/naoki66/ac-controller/shared/version.Commit=$(PKG_SOURCE_VERSION)
ifneq ($(strip $(AC_CONTROLLER_PUBKEY)),)
GO_PKG_LDFLAGS_X += github.com/naoki66/ac-controller/agent.FirmwareControllerKey=$(AC_CONTROLLER_PUBKEY)
endif

include $(INCLUDE_DIR)/package.mk
include $(TOPDIR)/feeds/packages/lang/golang/golang-package.mk

define Package/ac-agent
  SECTION:=net
  CATEGORY:=Network
  TITLE:=Agent for the OpenWrt AC controller
  URL:=https://github.com/naoki66/OpenWrt_AC-Controller
  DEPENDS:=$(GO_ARCH_DEPENDS)
endef

define Package/ac-agent/conffiles
/etc/config/ac
endef

# GoBinPackage's default install would drop the binary under its build name
# ("acagent") in /usr/bin; the init script and every doc expect ac-agent in
# /usr/sbin, so install it explicitly.
define Package/ac-agent/install
	$(INSTALL_DIR) $(1)/usr/sbin
	$(INSTALL_BIN) $(GO_PKG_BUILD_BIN_DIR)/acagent $(1)/usr/sbin/ac-agent

	$(INSTALL_DIR) $(1)/etc/init.d
	$(INSTALL_BIN) ./files/ac-agent.init $(1)/etc/init.d/ac-agent

	$(INSTALL_DIR) $(1)/etc/config
	$(INSTALL_CONF) ./files/ac.config $(1)/etc/config/ac

	$(INSTALL_DIR) $(1)/lib/upgrade/keep.d
	$(INSTALL_DATA) ./files/ac-agent.keep $(1)/lib/upgrade/keep.d/ac-agent
endef

$(eval $(call GoBinPackage,ac-agent))
$(eval $(call BuildPackage,ac-agent))
