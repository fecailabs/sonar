package main

import (
	"context"
	"fmt"
	"os"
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

	if len(config.Targets) == 0 {
		fmt.Fprintln(os.Stderr, "error: provide at least one target (host, IP or CIDR)")
		os.Exit(2)
	}

	portList, err := ports.Parse(config.PortSpec, config.Top)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}

	hosts := target.Resolve(config.Targets)
	if len(hosts) == 0 {
		fmt.Fprintln(os.Stderr, "error: no target resolved")
		os.Exit(2)
	}
	if !config.Quiet {
		fmt.Fprintf(os.Stderr, "[*] scanning %d host(s) x %d port(s)\n", len(hosts), len(portList))
	}

	results := scan.Run(context.Background(), hosts, scan.Options{
		Ports:       portList,
		Concurrency: config.Concurrency,
		Timeout:     time.Duration(config.Timeout) * time.Millisecond,
		Rate:        config.Rate,
		Detect:      !config.NoDetect,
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

	if config.JSON {
		if writeErr := output.WriteJSON(writer, results); writeErr != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", writeErr)
			os.Exit(1)
		}
		return
	}
	output.PrintNormal(writer, results, color && config.Output == "")
}
