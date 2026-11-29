package target

import (
	"net"
	"strings"
)

type Host struct {
	Label string
	IP    string
}

func Resolve(args []string) []Host {
	seen := make(map[string]bool)
	var hosts []Host
	add := func(label, ip string) {
		key := label + "|" + ip
		if ip == "" || seen[key] {
			return
		}
		seen[key] = true
		hosts = append(hosts, Host{Label: label, IP: ip})
	}
	for _, raw := range args {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		if strings.Contains(raw, "/") {
			for _, ip := range expandCIDR(raw) {
				add(ip, ip)
			}
			continue
		}
		if net.ParseIP(raw) != nil {
			add(raw, raw)
			continue
		}
		for _, ip := range lookup(raw) {
			add(raw, ip)
		}
	}
	return hosts
}

func expandCIDR(cidr string) []string {
	ip, network, err := net.ParseCIDR(cidr)
	if err != nil {
		return nil
	}
	var out []string
	for current := ip.Mask(network.Mask); network.Contains(current); increment(current) {
		out = append(out, current.String())
	}
	if len(out) > 2 && network.IP.To4() != nil {
		out = out[1 : len(out)-1]
	}
	return out
}

func increment(ip net.IP) {
	for index := len(ip) - 1; index >= 0; index-- {
		ip[index]++
		if ip[index] != 0 {
			break
		}
	}
}

func lookup(host string) []string {
	addresses, err := net.LookupHost(host)
	if err != nil {
		return nil
	}
	return addresses
}
