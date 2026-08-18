package api

import (
	"net"
	"testing"
)

func TestHostInfoLAN(t *testing.T) {
	old := interfaceAddrs
	defer func() { interfaceAddrs = old }()

	interfaceAddrs = func() ([]net.Addr, error) {
		return []net.Addr{
			&net.IPNet{IP: net.ParseIP("127.0.0.1")},
			&net.IPNet{IP: net.ParseIP("192.168.1.42")},
			&net.IPNet{IP: net.ParseIP("10.0.0.5")},
			&net.IPNet{IP: net.ParseIP("fe80::1")},
		}, nil
	}

	info := HostInfo(":8080")
	if info.Port != 8080 {
		t.Fatalf("expected port 8080, got %d", info.Port)
	}
	if len(info.URLs) != 2 {
		t.Fatalf("expected 2 LAN urls, got %d: %v", len(info.URLs), info.URLs)
	}
	want := map[string]bool{
		"http://192.168.1.42:8080": true,
		"http://10.0.0.5:8080":     true,
	}
	for _, u := range info.URLs {
		if !want[u] {
			t.Fatalf("unexpected url %q", u)
		}
	}
	if info.LocalURL != "http://localhost:8080" {
		t.Fatalf("unexpected local url %q", info.LocalURL)
	}
}

func TestHostInfoPortFromAddr(t *testing.T) {
	old := interfaceAddrs
	defer func() { interfaceAddrs = old }()

	interfaceAddrs = func() ([]net.Addr, error) {
		return []net.Addr{
			&net.IPNet{IP: net.ParseIP("192.168.1.42")},
		}, nil
	}

	info := HostInfo("0.0.0.0:9090")
	if info.Port != 9090 {
		t.Fatalf("expected port 9090, got %d", info.Port)
	}
	if len(info.URLs) != 1 || info.URLs[0] != "http://192.168.1.42:9090" {
		t.Fatalf("unexpected urls: %v", info.URLs)
	}
}

func TestHostInfoNoInterfaces(t *testing.T) {
	old := interfaceAddrs
	defer func() { interfaceAddrs = old }()

	interfaceAddrs = func() ([]net.Addr, error) {
		return nil, nil
	}

	info := HostInfo(":8080")
	if len(info.URLs) != 0 {
		t.Fatalf("expected no urls, got %v", info.URLs)
	}
}

func TestHostInfoPrioritizesRFC1918(t *testing.T) {
	old := interfaceAddrs
	defer func() { interfaceAddrs = old }()

	interfaceAddrs = func() ([]net.Addr, error) {
		return []net.Addr{
			&net.IPNet{IP: net.ParseIP("26.161.98.146")},
			&net.IPNet{IP: net.ParseIP("192.168.1.42")},
			&net.IPNet{IP: net.ParseIP("172.17.0.1")},
			&net.IPNet{IP: net.ParseIP("10.0.0.5")},
			&net.IPNet{IP: net.ParseIP("100.64.0.3")},
		}, nil
	}

	info := HostInfo(":8080")
	if len(info.URLs) != 5 {
		t.Fatalf("expected 5 urls, got %d", len(info.URLs))
	}
	// RFC1918 (prio 0) first, then CGNAT (prio 1), then others (prio 2)
	wantOrder := []string{
		"http://192.168.1.42:8080",
		"http://172.17.0.1:8080",
		"http://10.0.0.5:8080",
		"http://100.64.0.3:8080",
		"http://26.161.98.146:8080",
	}
	for i, u := range info.URLs {
		if u != wantOrder[i] {
			t.Fatalf("url[%d] = %q, want %q (full: %v)", i, u, wantOrder[i], info.URLs)
		}
	}
}

func TestIsLocalHost(t *testing.T) {
	for _, h := range []string{"localhost", "LOCALHOST", "127.0.0.1", "127.0.0.2:8080", "::1"} {
		if !isLocalHost(h) {
			t.Fatalf("expected %q to be local", h)
		}
	}
	for _, h := range []string{"192.168.1.42", "192.168.1.42:8080", "10.0.0.5", "example.com"} {
		if isLocalHost(h) {
			t.Fatalf("expected %q to NOT be local", h)
		}
	}
}