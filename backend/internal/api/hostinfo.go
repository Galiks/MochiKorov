package api

import (
	"net"
	"sort"
	"strconv"
	"strings"
)

type HostInfoResponse struct {
	URLs     []string `json:"urls"`
	LocalURL string   `json:"local_url"`
	Port     int      `json:"port"`
}

var interfaceAddrs = net.InterfaceAddrs

func HostInfo(addr string) HostInfoResponse {
	_, portStr, _ := net.SplitHostPort(addr)
	port, _ := strconv.Atoi(portStr)
	if port == 0 {
		port = 8080
	}

	urls := make([]string, 0, 4)
	for _, ip := range lanIPs() {
		urls = append(urls, "http://"+net.JoinHostPort(ip, strconv.Itoa(port)))
	}

	return HostInfoResponse{
		URLs:     urls,
		LocalURL: "http://" + net.JoinHostPort("localhost", strconv.Itoa(port)),
		Port:     port,
	}
}

func lanIPs() []string {
	addrs, err := interfaceAddrs()
	if err != nil {
		return nil
	}

	type ipEntry struct {
		ip   string
		prio int
	}
	var found []ipEntry
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip := ipnet.IP
		if ip == nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.To4() == nil {
			continue
		}
		found = append(found, ipEntry{ip: ip.To4().String(), prio: ipPriority(ip.To4())})
	}

	sort.SliceStable(found, func(i, j int) bool { return found[i].prio < found[j].prio })

	ips := make([]string, 0, len(found))
	for _, e := range found {
		ips = append(ips, e.ip)
	}
	return ips
}

func ipPriority(ip4 net.IP) int {
	a, b := ip4[0], ip4[1]
	switch {
	case a == 10:
		return 0
	case a == 172 && b >= 16 && b <= 31:
		return 0
	case a == 192 && b == 168:
		return 0
	case a == 100 && b >= 64 && b <= 127:
		return 1
	default:
		return 2
	}
}

func isLocalHost(host string) bool {
	h := strings.ToLower(strings.TrimSpace(host))
	return h == "localhost" || strings.HasPrefix(h, "127.") || h == "::1"
}