//go:build !linux

package agent

import (
	"fmt"
	"net"
)

// The agent itself targets OpenWrt/Linux. On a workstation build the IPv6
// multicast transport is unavailable.
func listenPeerMulticast(port int, device, group string) (*net.UDPConn, error) {
	return nil, fmt.Errorf("IPv6 multicast peer transport is only implemented on Linux")
}

func listenPeerBroadcast(port int, device string) (*net.UDPConn, error) {
	return nil, fmt.Errorf("device-bound IPv4 peer transport is only implemented on Linux")
}
