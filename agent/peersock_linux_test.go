package agent

import (
	"context"
	"net"
	"testing"

	"golang.org/x/sys/unix"
)

func TestPeerRebindWaitsForConfiguredNetwork(t *testing.T) {
	probe, err := net.ListenUDP("udp4", &net.UDPAddr{})
	if err != nil {
		t.Fatal(err)
	}
	port := probe.LocalAddr().(*net.UDPAddr).Port
	_ = probe.Close()

	const status = "ubus call network.interface.mgmt status"
	runner := &fakeRunner{replies: map[string]string{status: `{"up":false}`}}
	bus := NewPeerBusWithOptions(PeerOptions{Port: port, Network: "mgmt", Runner: runner})
	t.Cleanup(bus.Stop)
	ctx := context.Background()
	if err := bus.Start(ctx); err == nil || bus.conn != nil {
		t.Fatalf("start on down network: conn = %v, err = %v", bus.conn, err)
	}
	runner.replies[status] = `{"up":true,"l3_device":"lo"}`
	if err := bus.rebind(ctx); err != nil {
		t.Fatal(err)
	}
	conn := bus.conn
	if bus.device != "lo" || bus.transport != "ipv4" || len(bus.targets) != 1 || bus.targets[0].IP.String() != "127.255.255.255" {
		t.Fatalf("binding = %s/%s %v, want IPv4 loopback broadcast", bus.transport, bus.device, bus.targets)
	}
	raw, err := conn.SyscallConn()
	if err != nil {
		t.Fatal(err)
	}
	var boundDevice string
	var sockErr error
	if err := raw.Control(func(fd uintptr) {
		boundDevice, sockErr = unix.GetsockoptString(int(fd), unix.SOL_SOCKET, unix.SO_BINDTODEVICE)
	}); err != nil || sockErr != nil || boundDevice != "lo" {
		t.Fatalf("socket device = %q, control error = %v, socket error = %v", boundDevice, err, sockErr)
	}
	if err := bus.rebind(ctx); err != nil || bus.conn != conn {
		t.Fatalf("stable network replaced its socket: %v", err)
	}
	runner.replies[status] = `{"up":true,"l3_device":"missing-device"}`
	if err := bus.rebind(ctx); err == nil || bus.conn != nil {
		t.Fatalf("stale binding survived interface change: conn = %v, err = %v", bus.conn, err)
	}
	if _, err := conn.WriteToUDP([]byte("closed"), &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: port}); err == nil {
		t.Fatal("previous socket remains open")
	}
}
