package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fecailabs/sonar/internal/banner"
	"github.com/fecailabs/sonar/internal/cli"
	"github.com/fecailabs/sonar/internal/output"
	"github.com/fecailabs/sonar/internal/ports"
	"github.com/fecailabs/sonar/internal/scan"
	"github.com/fecailabs/sonar/internal/target"
)

const version = "0.1.0"

func main() {
	config, err := cli.Parse(os.Args[1:])
	if err != nil {
		os.Exit(2)
	}

	if config.Version {
		fmt.Println(version)
		return
	}

	color := !config.NoColor && os.Getenv("NO_COLOR") == ""
	if !config.Quiet {
		fmt.Fprintln(os.Stderr, banner.Render(version, color))
	}

	targets := append([]string{}, config.Targets...)
	targets = append(targets, readLines(config.List)...)
	if len(targets) == 0 {
		fmt.Fprintln(os.Stderr, "error: provide at least one target (host, IP or CIDR)")
		os.Exit(2)
	}

	portList, err := ports.Parse(config.PortSpec, config.Top)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}

	excludes := splitComma(config.Exclude)
	excludes = append(excludes, readLines(config.ExcludeFile)...)
	hosts := target.ResolveWith(targets, excludes)
	if len(hosts) == 0 {
		fmt.Fprintln(os.Stderr, "error: no target resolved")
		os.Exit(2)
	}
	timeout := time.Duration(config.Timeout) * time.Millisecond
	if config.Ping || config.PingOnly {
		hosts = scan.Discover(hosts, timeout, config.Concurrency)
		if !config.Quiet {
			fmt.Fprintf(os.Stderr, "[*] %d host(s) up\n", len(hosts))
		}
	}

	if config.PingOnly {
		writer := os.Stdout
		if config.Output != "" {
			file, createErr := os.Create(config.Output)
			if createErr != nil {
				fmt.Fprintf(os.Stderr, "error: %v\n", createErr)
				os.Exit(1)
			}
			defer file.Close()
			writer = file
		}
		for _, host := range hosts {
			if host.Label != host.IP {
				fmt.Fprintf(writer, "%s (%s)\n", host.IP, host.Label)
			} else {
				fmt.Fprintln(writer, host.IP)
			}
		}
		return
	}

	if !config.Quiet {
		fmt.Fprintf(os.Stderr, "[*] scanning %d host(s) x %d port(s)\n", len(hosts), len(portList))
	}

	results := scan.Run(context.Background(), hosts, scan.Options{
		Ports:       portList,
		Concurrency: config.Concurrency,
		Timeout:     timeout,
		Rate:        config.Rate,
		Detect:      !config.NoDetect,
		StatePath:   config.Resume,
	})

	writer := os.Stdout
	if config.Output != "" {
		file, createErr := os.Create(config.Output)
		if createErr != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", createErr)
			os.Exit(1)
		}
		defer file.Close()
		writer = file
	}

	var writeErr error
	switch {
	case config.JSON:
		writeErr = output.WriteJSON(writer, results)
	case config.XML:
		writeErr = output.WriteXML(writer, results)
	case config.Grep:
		writeErr = output.WriteGrepable(writer, results)
	default:
		output.PrintNormal(writer, results, color && config.Output == "")
	}
	if writeErr != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", writeErr)
		os.Exit(1)
	}
}

func readLines(path string) []string {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	var out []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "#") {
			out = append(out, line)
		}
	}
	return out
}

func splitComma(spec string) []string {
	var out []string
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
