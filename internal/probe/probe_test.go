package probe

import "testing"

func TestIdentifySSH(t *testing.T) {
	service := identify("SSH-2.0-OpenSSH_6.6.1p1 Ubuntu-2ubuntu2.13\r\n")
	if service.Name != "ssh" {
		t.Fatalf("expected ssh, got %q", service.Name)
	}
	if service.Version != "OpenSSH_6.6.1p1" {
		t.Fatalf("expected OpenSSH_6.6.1p1, got %q", service.Version)
	}
}

func TestHTTPServiceParsesServer(t *testing.T) {
	service := httpService("http", "HTTP/1.1 200 OK\r\nServer: Apache/2.4.7 (Ubuntu)\r\n\r\n")
	if service.Name != "http" || service.Version != "2.4.7" {
		t.Fatalf("unexpected: %+v", service)
	}
}
