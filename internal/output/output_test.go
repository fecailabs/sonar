package output

import (
	"bytes"
	"encoding/xml"
	"strings"
	"testing"

	"github.com/fecailabs/sonar/internal/probe"
	"github.com/fecailabs/sonar/internal/scan"
)

func sample() []scan.Result {
	return []scan.Result{
		{Host: "example.com", IP: "93.184.216.34", Port: 80, Service: probe.Service{Name: "http"}},
		{Host: "example.com", IP: "93.184.216.34", Port: 443, Service: probe.Service{Name: "https", Version: "1.3"}},
	}
}

func TestWriteXML(t *testing.T) {
	var buffer bytes.Buffer
	if err := WriteXML(&buffer, sample()); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(buffer.String(), "<?xml version=\"1.0\"") {
		t.Fatalf("missing xml declaration: %q", buffer.String())
	}
	var run xmlRun
	body := buffer.Bytes()
	if index := bytes.Index(body, []byte("<nmaprun")); index >= 0 {
		if err := xml.Unmarshal(body[index:], &run); err != nil {
			t.Fatalf("invalid xml: %v", err)
		}
	}
	if len(run.Hosts) != 1 || len(run.Hosts[0].Ports.Ports) != 2 {
		t.Fatalf("unexpected structure: %+v", run)
	}
}

func TestWriteGrepable(t *testing.T) {
	var buffer bytes.Buffer
	if err := WriteGrepable(&buffer, sample()); err != nil {
		t.Fatal(err)
	}
	text := buffer.String()
	if !strings.Contains(text, "Host: 93.184.216.34 (example.com)") || !strings.Contains(text, "80/open/tcp//http//") {
		t.Fatalf("unexpected grepable output: %q", text)
	}
}
