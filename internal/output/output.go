package output

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"github.com/fecailabs/sonar/internal/scan"
)

type xmlRun struct {
	XMLName xml.Name  `xml:"nmaprun"`
	Scanner string    `xml:"scanner,attr"`
	Hosts   []xmlHost `xml:"host"`
}

type xmlHost struct {
	Address   xmlAddress   `xml:"address"`
	Hostnames xmlHostnames `xml:"hostnames"`
	Ports     xmlPorts     `xml:"ports"`
}

type xmlAddress struct {
	Addr string `xml:"addr,attr"`
	Type string `xml:"addrtype,attr"`
}

type xmlHostnames struct {
	Names []xmlHostname `xml:"hostname"`
}

type xmlHostname struct {
	Name string `xml:"name,attr"`
	Type string `xml:"type,attr"`
}

type xmlPorts struct {
	Ports []xmlPort `xml:"port"`
}

type xmlPort struct {
	Protocol string     `xml:"protocol,attr"`
	PortID   int        `xml:"portid,attr"`
	State    xmlState   `xml:"state"`
	Service  xmlService `xml:"service"`
}

type xmlState struct {
	State string `xml:"state,attr"`
}

type xmlService struct {
	Name    string `xml:"name,attr,omitempty"`
	Version string `xml:"version,attr,omitempty"`
}

type grouped struct {
	label   string
	ip      string
	results []scan.Result
}

func group(results []scan.Result) []grouped {
	order := make(map[string]int)
	var out []grouped
	for _, result := range results {
		index, ok := order[result.IP]
		if !ok {
			order[result.IP] = len(out)
			out = append(out, grouped{label: result.Host, ip: result.IP})
			index = len(out) - 1
		}
		out[index].results = append(out[index].results, result)
	}
	return out
}

func WriteXML(writer io.Writer, results []scan.Result) error {
	run := xmlRun{Scanner: "sonar"}
	for _, host := range group(results) {
		addrType := "ipv4"
		if strings.Contains(host.ip, ":") {
			addrType = "ipv6"
		}
		entry := xmlHost{Address: xmlAddress{Addr: host.ip, Type: addrType}}
		if host.label != host.ip {
			entry.Hostnames.Names = append(entry.Hostnames.Names, xmlHostname{Name: host.label, Type: "user"})
		}
		for _, result := range host.results {
			entry.Ports.Ports = append(entry.Ports.Ports, xmlPort{
				Protocol: "tcp",
				PortID:   result.Port,
				State:    xmlState{State: "open"},
				Service:  xmlService{Name: result.Service.Name, Version: result.Service.Version},
			})
		}
		run.Hosts = append(run.Hosts, entry)
	}
	if _, err := fmt.Fprintln(writer, `<?xml version="1.0" encoding="UTF-8"?>`); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(writer, `<!DOCTYPE nmaprun>`); err != nil {
		return err
	}
	encoder := xml.NewEncoder(writer)
	encoder.Indent("", "  ")
	if err := encoder.Encode(run); err != nil {
		return err
	}
	_, err := fmt.Fprintln(writer)
	return err
}

func WriteGrepable(writer io.Writer, results []scan.Result) error {
	for _, host := range group(results) {
		var entries []string
		for _, result := range host.results {
			entries = append(entries, fmt.Sprintf("%d/open/tcp//%s//%s/", result.Port, result.Service.Name, result.Service.Version))
		}
		if _, err := fmt.Fprintf(writer, "Host: %s (%s)\tPorts: %s\n", host.ip, host.label, strings.Join(entries, ", ")); err != nil {
			return err
		}
	}
	return nil
}

const (
	reset = "\x1b[0m"
	bold  = "\x1b[1m"
	dim   = "\x1b[90m"
	green = "\x1b[32m"
	cyan  = "\x1b[36m"
)

func WriteJSON(writer io.Writer, results []scan.Result) error {
	encoder := json.NewEncoder(writer)
	encoder.SetIndent("", "  ")
	return encoder.Encode(results)
}

func PrintNormal(writer io.Writer, results []scan.Result, color bool) {
	if len(results) == 0 {
		if color {
			fmt.Fprintf(writer, "%sno open ports%s\n", dim, reset)
		} else {
			fmt.Fprintln(writer, "no open ports")
		}
		return
	}
	currentIP := ""
	for _, result := range results {
		if result.IP != currentIP {
			currentIP = result.IP
			header(writer, result, color)
		}
		printPort(writer, result, color)
	}
}

func header(writer io.Writer, result scan.Result, color bool) {
	label := result.IP
	if result.Host != "" && result.Host != result.IP {
		label = fmt.Sprintf("%s (%s)", result.Host, result.IP)
	}
	if color {
		fmt.Fprintf(writer, "\n%s%s%s\n", bold, label, reset)
	} else {
		fmt.Fprintf(writer, "\n%s\n", label)
	}
}

func printPort(writer io.Writer, result scan.Result, color bool) {
	service := result.Service.Name
	detail := strings.TrimSpace(strings.Join(nonEmpty(result.Service.Version, result.Service.Banner), " "))
	if color {
		fmt.Fprintf(writer, "  %s%-7d%s %s%-16s%s %s%s%s\n",
			green, result.Port, reset, cyan, service, reset, dim, detail, reset)
	} else {
		fmt.Fprintf(writer, "  %-7d %-16s %s\n", result.Port, service, detail)
	}
}

func nonEmpty(values ...string) []string {
	out := make([]string, 0, len(values))
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			out = append(out, value)
		}
	}
	return out
}
