package target

import "testing"

func TestExpandCIDRStripsNetworkAndBroadcast(t *testing.T) {
	ips := expandCIDR("192.168.1.0/30")
	want := map[string]bool{"192.168.1.1": true, "192.168.1.2": true}
	if len(ips) != 2 {
		t.Fatalf("expected 2 hosts, got %v", ips)
	}
	for _, ip := range ips {
		if !want[ip] {
			t.Fatalf("unexpected host %s", ip)
		}
	}
}

func TestResolveLiteralIP(t *testing.T) {
	hosts := Resolve([]string{"10.0.0.1"})
	if len(hosts) != 1 || hosts[0].IP != "10.0.0.1" {
		t.Fatalf("unexpected: %+v", hosts)
	}
}

func TestResolveWithExclude(t *testing.T) {
	hosts := ResolveWith([]string{"127.0.0.0/29"}, []string{"127.0.0.2"})
	for _, host := range hosts {
		if host.IP == "127.0.0.2" {
			t.Fatalf("excluded IP present: %+v", hosts)
		}
	}
	if len(hosts) == 0 {
		t.Fatal("expected some hosts")
	}
}
