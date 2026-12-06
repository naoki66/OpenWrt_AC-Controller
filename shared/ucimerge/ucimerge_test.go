package ucimerge

import (
	"strings"
	"testing"
)

// The deployed AP's network file is the thing that keeps it reachable. This
// fixture mirrors its shape: uplink on wan, bridge on br-lan, gateway set.
const localNetwork = `config interface 'loopback'
	option device 'lo'
	option proto 'static'
	option ipaddr '127.0.0.1'
	option netmask '255.0.0.0'

config device 'br_lan'
	option name 'br-lan'
	option type 'bridge'
	list ports 'lan1'
	list ports 'lan2'
	list ports 'wan'

config interface 'lan'
	option device 'br-lan'
	option proto 'static'
	option ipaddr '10.0.10.250'
	option netmask '255.255.255.0'
	option gateway '10.0.10.1'
`

const acNetwork = `config device 'ac_br_lan_10'
	option type '8021q'
	option ifname 'br-lan'
	option vid '10'
	option name 'br-lan.10'

config interface 'ac_vlan10'
	option device 'br-lan.10'
	option proto 'none'
`

const localWireless = `config wifi-device 'radio0'
	option type 'mac80211'
	option band '2g'
	option channel '6'
	option disabled '0'

config wifi-iface 'default_radio0'
	option device 'radio0'
	option mode 'ap'
	option ssid 'LocalOnly'
	option encryption 'psk2'
	option key 'local-key'
`

const acWireless = `config wifi-device 'ac_radio0'
	option type 'mac80211'
	option band '2g'
	option channel '11'
	option htmode 'HT20'
	option txpower '20'
	option disabled '0'

config wifi-iface 'ac_ssid_corp_2g'
	option device 'ac_radio0'
	option mode 'ap'
	option ssid 'Corp'
	option encryption 'sae'
	option key 'corp-passphrase'
	option network 'ac_vlan10'
`

// The whole point of the merge: the uplink must survive untouched.
func TestMergePreservesLocalSections(t *testing.T) {
	got := Merge(localNetwork, acNetwork, Options{})

	for _, want := range []string{
		"config interface 'loopback'",
		"config device 'br_lan'",
		"config interface 'lan'",
		"option ipaddr '10.0.10.250'",
		"option gateway '10.0.10.1'",
		"list ports 'wan'",
		"config device 'ac_br_lan_10'",
		"config interface 'ac_vlan10'",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("merged network missing %q\n%s", want, got)
		}
	}
}

func TestMergeAppendsACAfterLocal(t *testing.T) {
	got := Merge(localNetwork, acNetwork, Options{})
	lan := strings.Index(got, "config interface 'lan'")
	ac := strings.Index(got, "config interface 'ac_vlan10'")
	if lan < 0 || ac < 0 {
		t.Fatalf("sections missing\n%s", got)
	}
	if ac < lan {
		t.Errorf("ac_ sections must come after local ones\n%s", got)
	}
}

func TestMergeReplacesPreviousAC(t *testing.T) {
	first := Merge(localNetwork, acNetwork, Options{})
	// A second revision moves the VLAN from 10 to 20.
	second := Merge(first, strings.ReplaceAll(acNetwork, "10", "20"), Options{})

	if strings.Contains(second, "ac_vlan10") || strings.Contains(second, "br-lan.10") {
		t.Errorf("stale ac_ section survived\n%s", second)
	}
	if !strings.Contains(second, "config interface 'ac_vlan20'") {
		t.Errorf("new ac_ section missing\n%s", second)
	}
	if strings.Count(second, "config interface 'ac_vlan20'") != 1 {
		t.Errorf("ac_ section duplicated\n%s", second)
	}
}

func TestMergeIsIdempotent(t *testing.T) {
	once := Merge(localNetwork, acNetwork, Options{})
	twice := Merge(once, acNetwork, Options{})
	if once != twice {
		t.Errorf("merge is not idempotent\n--- once ---\n%s\n--- twice ---\n%s", once, twice)
	}
}

func TestDisableLocalWirelessSections(t *testing.T) {
	got := Merge(localWireless, acWireless, Options{
		DisableLocal: true,
		DisableTypes: []string{"wifi-device", "wifi-iface"},
	})

	if !strings.Contains(got, "config wifi-iface 'default_radio0'") {
		t.Fatalf("local section deleted, it must only be disabled\n%s", got)
	}
	// The local device had disabled '0' and must be flipped.
	if !strings.Contains(got, "option disabled '1'") {
		t.Errorf("local sections not disabled\n%s", got)
	}
	// The ac_ radio keeps disabled '0'.
	if strings.Count(got, "option disabled '1'") != 2 {
		t.Errorf("expected exactly 2 disabled sections (local device + local iface)\n%s", got)
	}
	if !strings.Contains(got, "config wifi-iface 'ac_ssid_corp_2g'") {
		t.Errorf("managed section missing\n%s", got)
	}
}

func TestDisableDoesNotDuplicateOption(t *testing.T) {
	got := Merge(localWireless, acWireless, Options{
		DisableLocal: true,
		DisableTypes: []string{"wifi-device", "wifi-iface"},
	})
	section := got[strings.Index(got, "config wifi-device 'radio0'"):]
	section = section[:strings.Index(section, "config wifi-iface")]
	if n := strings.Count(section, "option disabled"); n != 1 {
		t.Errorf("disabled option appears %d times in local radio\n%s", n, section)
	}
}

func TestMergePreservesRadioHardwareBindings(t *testing.T) {
	existing := `config wifi-device 'radio0'
	option type 'mac80211'
	option path 'platform/soc/wifi'
	option radio '1'
	option band '5g'
`
	incoming := `config wifi-device 'radio0'
	option type 'mac80211'
	option band '5g'
	option channel '36'
`

	got := Merge(existing, incoming, Options{})
	for _, want := range []string{
		"option path 'platform/soc/wifi'",
		"option radio '1'",
		"option channel '36'",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("merged wireless config missing %q\n%s", want, got)
		}
	}
}

func TestMergeDoesNotCarryRadioIndexAcrossPathChange(t *testing.T) {
	existing := `config wifi-device 'radio0'
	option type 'mac80211'
	option path 'platform/old'
	option radio '1'
`
	incoming := `config wifi-device 'radio0'
	option type 'mac80211'
	option path 'platform/new'
`

	got := Merge(existing, incoming, Options{})
	if !strings.Contains(got, "option path 'platform/new'") {
		t.Fatalf("new radio path was not applied:\n%s", got)
	}
	if strings.Contains(got, "option radio '1'") {
		t.Errorf("old radio index carried across path change:\n%s", got)
	}
}

func TestPreambleCommentSurvives(t *testing.T) {
	existing := "# generated by hand, keep me\n\n" + localNetwork
	got := Merge(existing, acNetwork, Options{})
	if !strings.HasPrefix(got, "# generated by hand, keep me\n\nconfig interface 'loopback'") {
		t.Errorf("preamble lost or reformatted\n%s", got)
	}
}

func TestMergeIntoEmptyFile(t *testing.T) {
	got := Merge("", acNetwork, Options{})
	if !strings.Contains(got, "config interface 'ac_vlan10'") {
		t.Errorf("merge into empty file failed\n%s", got)
	}
	if strings.HasPrefix(got, "\n") {
		t.Errorf("output starts with a blank line\n%q", got)
	}
}

func TestACNames(t *testing.T) {
	names := ACNames(acNetwork)
	want := []string{"ac_br_lan_10", "ac_vlan10"}
	if len(names) != len(want) {
		t.Fatalf("names = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Errorf("names[%d] = %q, want %q", i, names[i], want[i])
		}
	}
	if got := ACNames(localNetwork); len(got) != 0 {
		t.Errorf("local file reported ac_ names: %v", got)
	}
}

func TestValidate(t *testing.T) {
	if err := Validate(acNetwork); err != nil {
		t.Errorf("valid output rejected: %v", err)
	}
	if err := Validate(localNetwork); err == nil {
		t.Error("file with no ac_ sections accepted")
	}

	dup := acNetwork + "\nconfig interface 'ac_vlan10'\n\toption proto 'none'\n"
	if err := Validate(dup); err == nil {
		t.Error("duplicate section accepted")
	}
}

// Unquoted section names are legal UCI and appear in hand-written files.
func TestUnquotedSectionName(t *testing.T) {
	got := Merge("config interface lan\n\toption proto 'static'\n", acNetwork, Options{})
	if !strings.Contains(got, "config interface lan") {
		t.Errorf("unquoted section lost\n%s", got)
	}
	if err := Validate(got); err != nil {
		t.Errorf("unexpected validation error: %v", err)
	}
}

func TestAnonymousSectionIsNeverOurs(t *testing.T) {
	anon := "config rule\n\toption name 'Allow-DHCP'\n"
	got := Merge(anon, acNetwork, Options{})
	if !strings.Contains(got, "config rule") {
		t.Errorf("anonymous section lost\n%s", got)
	}
}

// A template marks some SSIDs disabled on purpose. The health check must not
// wait for those to come up: on the deployed XR1710G 7 of 18 are off, and
// listing them made every apply time out and roll back a correct config.
func TestACWifiInterfacesSkipsDisabled(t *testing.T) {
	content := `config wifi-iface 'ac_ssid_home_2g'
	option ssid 'SSID-A'
	option disabled '0'

config wifi-iface 'ac_ssid_home2_2g'
	option ssid 'SSID-A2'
	option disabled '1'

config wifi-iface 'ac_ssid_home3_2g'
	option ssid 'SSID-A3'

config wifi-iface 'wifinet0'
	option ssid 'LOCAL'
`
	got := ACWifiInterfaces(content)
	want := []string{"ac_ssid_home_2g", "ac_ssid_home3_2g"}

	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

// Taking over layer 2 means dropping the local bridge definition, because
// `config device` has no `disabled` option. Two sections naming the same bridge
// is exactly what we must not ship.
func TestMergeReplacesLocalDeviceSections(t *testing.T) {
	local := `config interface 'loopback'
	option device 'lo'

config device
	option name 'br-lan'
	option type 'bridge'
	list ports 'lan2'

config interface 'lan'
	option device 'br-lan.1'
	list ipaddr '10.0.10.251/24'
`
	incoming := `config device 'ac_bridge'
	option name 'br-lan'
	option type 'bridge'
	list ports 'lan2'
	list ports 'lan3'

config interface 'ac_lan'
	option device 'br-lan.1'
	list ipaddr '10.0.10.251/24'
`
	got := Merge(local, incoming, Options{
		DisableLocal: true,
		DisableTypes: []string{"interface"},
		ReplaceTypes: []string{"device", "bridge-vlan"},
	})

	if strings.Contains(got, "config device\n") {
		t.Error("local anonymous device section survived; netifd would see two br-lan definitions")
	}
	if n := strings.Count(got, "option name 'br-lan'"); n != 1 {
		t.Errorf("br-lan defined %d times, want 1", n)
	}
	// The local interface stays, disabled, so a rollback is one line.
	if !strings.Contains(got, "config interface 'lan'") {
		t.Error("local interface was deleted instead of disabled")
	}
	if !strings.Contains(got, "config interface 'ac_lan'") {
		t.Error("managed interface missing")
	}
	if !strings.Contains(got, "config interface 'loopback'") {
		t.Error("unrelated local section was dropped")
	}
}

// The safety half: a package that does not describe devices must never delete
// the device's own network configuration. A wireless-only push reaches here with
// an empty network file.
func TestMergeKeepsLocalNetworkWhenPackageIsSilent(t *testing.T) {
	local := `config device
	option name 'br-lan'
	option type 'bridge'

config bridge-vlan
	option device 'br-lan'
	option vlan '1'
`
	// ReplaceTypes is requested but incoming carries neither type.
	got := Merge(local, `config interface 'ac_lan'
	option device 'br-lan.1'
`, Options{
		DisableLocal: true,
		DisableTypes: []string{"interface"},
		ReplaceTypes: []string{"device", "bridge-vlan"},
	})

	if !strings.Contains(got, "option name 'br-lan'") {
		t.Error("device section deleted even though the package has no device sections")
	}
	if !strings.Contains(got, "config bridge-vlan") {
		t.Error("bridge-vlan deleted even though the package has none")
	}
}

// The factory image ships `wan` and `wan6` on the raw wan port. Once the
// controller's bridge owns wan those interfaces cannot carry L3 any more, so
// they must be dropped rather than left behind in routing mode (observed on
// 10.0.10.250 after its first adoption).
func TestMergeDropsInterfacesOnManagedBridgePorts(t *testing.T) {
	local := `config interface 'loopback'
	option device 'lo'
	option proto 'static'
	list ipaddr '127.0.0.1/8'

config interface 'wan'
	option device 'wan'
	option proto 'dhcp'

config interface 'wan6'
	option device 'wan'
	option proto 'dhcpv6'

config interface 'lan'
	option device 'br-lan'
	option proto 'static'
	option ipaddr '192.168.1.1/24'

config device
	option name 'br-lan'
	option type 'bridge'
	list ports 'lan2'
	list ports 'lan3'
	list ports 'wan'
`
	incoming := `config device 'ac_bridge'
	option name 'br-lan'
	option type 'bridge'
	list ports 'lan2'
	list ports 'lan3'
	list ports 'wan'

config interface 'lan'
	option device 'br-lan.1'
	option proto 'static'
	list ipaddr '10.0.10.250/24'
`
	got := Merge(local, incoming, Options{
		ReplaceTypes:                []string{"device", "bridge-vlan"},
		ProtectNames:                []string{"loopback"},
		DropInterfacesOnBridgePorts: true,
	})

	for _, gone := range []string{"config interface 'wan'", "config interface 'wan6'"} {
		if strings.Contains(got, gone+"\n") {
			t.Errorf("%s survived although its device is a bridge port:\n%s", gone, got)
		}
	}
	if !strings.Contains(got, "config interface 'loopback'") {
		t.Error("loopback was dropped")
	}
	if !strings.Contains(got, "10.0.10.250/24") {
		t.Error("managed lan interface missing")
	}
	if strings.Contains(got, "192.168.1.1/24") {
		t.Error("local lan interface was not replaced by the managed one")
	}
}

// The same merge without the switch keeps the uplink: only an explicit request
// may delete a local interface.
func TestMergeKeepsUplinkWithoutBridgePortRule(t *testing.T) {
	local := `config interface 'wan'
	option device 'wan'
	option proto 'dhcp'
`
	incoming := `config device 'ac_bridge'
	option name 'br-lan'
	option type 'bridge'
	list ports 'lan2'
	list ports 'wan'
`
	got := Merge(local, incoming, Options{
		ReplaceTypes: []string{"device", "bridge-vlan"},
	})
	if !strings.Contains(got, "config interface 'wan'") {
		t.Errorf("uplink dropped without DropInterfacesOnBridgePorts:\n%s", got)
	}
}

// A bridge that does not claim the uplink port must leave it alone even with
// the rule enabled.
func TestMergeKeepsUplinkWhenBridgeDoesNotClaimIt(t *testing.T) {
	local := `config interface 'wan'
	option device 'wan'
	option proto 'dhcp'
`
	incoming := `config device 'ac_bridge'
	option name 'br-lan'
	option type 'bridge'
	list ports 'lan2'
	list ports 'lan3'
`
	got := Merge(local, incoming, Options{
		ReplaceTypes:                []string{"device", "bridge-vlan"},
		DropInterfacesOnBridgePorts: true,
	})
	if !strings.Contains(got, "config interface 'wan'") {
		t.Errorf("uplink dropped although the bridge does not own wan:\n%s", got)
	}
}

// loopback is an `interface` like any other, so the rule that disables local
// interfaces would disable it too — and take the device's stack down with it.
func TestMergeNeverDisablesLoopback(t *testing.T) {
	local := `config interface 'loopback'
	option device 'lo'
	option proto 'static'
	list ipaddr '127.0.0.1/8'

config interface 'lan'
	option device 'br-lan.1'
`
	got := Merge(local, `config interface 'ac_lan'
	option device 'br-lan.1'
`, Options{
		DisableLocal: true,
		DisableTypes: []string{"interface"},
		ProtectNames: []string{"loopback"},
	})

	if strings.Contains(got, "config interface 'loopback'\n\toption disabled") {
		t.Error("loopback was disabled")
	}
	loop := got[strings.Index(got, "config interface 'loopback'"):]
	if strings.Contains(loop[:strings.Index(loop[1:], "config ")+1], "disabled") {
		t.Errorf("loopback section carries a disabled option:/n%s", loop[:200])
	}
	if !strings.Contains(got, "config interface 'lan'\n\toption disabled '1'") {
		t.Error("local lan interface was not disabled")
	}
}

// The state 10.0.30.251 was left in, and the fix that has to pull it back out.
//
// An earlier revision rendered `config interface 'ac_lan3'` and disabled the
// device's own `lan3`. The firewall zone lists lan3 by name, so with the zone
// resolving to no device and the default INPUT policy being REJECT, the AP
// became unreachable while still heartbeating: ARP bypasses netfilter and
// OUTPUT was still ACCEPT.
//
// Merging the corrected package must retire the ac_ interfaces, restore lan3
// in place, and leave loopback and anything local alone.
func TestMergeRecoversFromPrefixedInterfaces(t *testing.T) {
	broken := `config interface 'loopback'
	option device 'lo'
	option proto 'static'
	list ipaddr '127.0.0.1/8'

config interface 'lan3'
	option device 'br-lan.3'
	option proto 'static'
	option disabled '1'
	list ipaddr '10.0.30.251'

config interface 'ac_lan3'
	option device 'br-lan.3'
	option proto 'static'
	list ipaddr '10.0.30.251'

config interface 'uplink'
	option device 'wan'
	option proto 'dhcp'
`

	incoming := `config device 'ac_bridge'
	option name 'br-lan'
	option type 'bridge'
	list ports 'lan3'
	list ports 'wan'

config bridge-vlan 'ac_bvlan3'
	option device 'br-lan'
	option vlan '3'
	list ports 'lan3:u*'
	list ports 'wan:t'

config interface 'lan3'
	option device 'br-lan.3'
	option proto 'static'
	list ipaddr '10.0.30.251'
`

	got := Merge(broken, incoming, Options{
		ReplaceTypes: []string{"device", "bridge-vlan"},
		ProtectNames: []string{"loopback"},
	})

	if strings.Contains(got, "ac_lan3") {
		t.Errorf("stale controller interface survived:/n%s", got)
	}
	// One lan3, enabled, with the address on it.
	if n := strings.Count(got, "config interface 'lan3'"); n != 1 {
		t.Errorf("got %d lan3 sections:/n%s", n, got)
	}
	if strings.Contains(got, "config interface 'lan3'\n\toption device 'br-lan.3'\n\toption proto 'static'\n\toption disabled '1'") {
		t.Error("lan3 is still disabled")
	}
	// loopback and a local interface the controller never heard of.
	if !strings.Contains(got, "config interface 'loopback'") {
		t.Errorf("loopback lost:/n%s", got)
	}
	if !strings.Contains(got, "config interface 'uplink'") {
		t.Errorf("local uplink lost:/n%s", got)
	}

	// Idempotent: merging again changes nothing.
	if again := Merge(got, incoming, Options{
		ReplaceTypes: []string{"device", "bridge-vlan"},
		ProtectNames: []string{"loopback"},
	}); again != got {
		t.Errorf("merge is not idempotent:/n%s", again)
	}
}

// Only the AP's own addresses count as management. The uplink is proto dhcp and
// the client VLANs are proto none; opening the firewall for those would expose
// the site's uplink to SSH from every connected client.
func TestManagementInterfaces(t *testing.T) {
	got := ManagementInterfaces(`config interface 'loopback'
	option device 'lo'
	option proto 'static'
	option ipaddr '127.0.0.1'

config interface 'lan'
	option device 'br-lan.1'
	option proto 'static'
	option ipaddr '10.10.10.144'

config interface 'lan2'
	option device 'br-lan.2'
	option proto 'static'
	option ipaddr '10.10.20.250'

config interface 'vlan10'
	option device 'br-lan.10'
	option proto 'none'

config interface 'wan'
	option device 'wan'
	option proto 'dhcp'

config interface 'ac_mgmt'
	option device 'br-lan'
	option proto 'static'
	option ipaddr '10.10.30.5'
`)

	want := []string{"ac_mgmt", "lan", "lan2"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("ManagementInterfaces = %v, want %v", got, want)
	}
}

// A flat bridge gaining vlan_filtering is the one transition netifd's reload
// path cannot complete; the agent must see it and use a full network restart.
func TestVLANFilteringChanged(t *testing.T) {
	flat := `config device 'ac_bridge'
	option name 'br-lan'
	option type 'bridge'
	option vlan_filtering '0'

config device 'guest'
	option name 'br-guest'
	option type 'bridge'
`
	vlan := `config device 'ac_bridge'
	option name 'br-lan'
	option type 'bridge'
	option vlan_filtering '1'

config device 'guest'
	option name 'br-guest'
	option type 'bridge'
`
	if !VLANFilteringChanged(flat, vlan) {
		t.Error("vlan_filtering 0 -> 1 not reported")
	}
	if VLANFilteringChanged(vlan, vlan+"\n") {
		t.Error("trailing newline reported as a change")
	}
	if !VLANFilteringChanged(vlan, "") {
		t.Error("bridge removed not reported as a change")
	}

	got := BridgeVLANFiltering(vlan)
	if !got["br-lan"] || got["br-guest"] {
		t.Errorf("BridgeVLANFiltering = %v", got)
	}
}
