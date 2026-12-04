package cli

import (
	"flag"
	"strings"
)

type Config struct {
	Targets     []string
	List        string
	Exclude     string
	ExcludeFile string
	PortSpec    string
	Resume      string
	Top         int
	Concurrency int
	Timeout     int
	Rate        int
	NoDetect    bool
	Ping        bool
	PingOnly    bool
	JSON        bool
	XML         bool
	Grep        bool
	Output      string
	NoColor     bool
	Quiet       bool
	Version     bool
}

func Parse(args []string) (*Config, error) {
	set := flag.NewFlagSet("sonar", flag.ContinueOnError)
	config := &Config{}
	set.StringVar(&config.List, "iL", "", "read targets from a file, one per line")
	set.StringVar(&config.Exclude, "exclude", "", "comma-separated hosts, IPs or CIDRs to exclude")
	set.StringVar(&config.ExcludeFile, "exclude-file", "", "read exclusions from a file, one per line")
	set.StringVar(&config.PortSpec, "p", "", "ports: list, ranges, 'top' or 'all' (default: top ports)")
	set.IntVar(&config.Top, "top", 100, "number of top ports when no explicit list is given")
	set.IntVar(&config.Concurrency, "c", 500, "number of concurrent connections")
	set.IntVar(&config.Timeout, "t", 1500, "connection timeout in milliseconds")
	set.IntVar(&config.Rate, "r", 0, "connections per second, 0 disables throttling")
	set.StringVar(&config.Resume, "resume", "", "state file to record progress and resume an interrupted scan")
	set.BoolVar(&config.NoDetect, "no-detect", false, "skip service and version detection")
	set.BoolVar(&config.Ping, "ping", false, "discover live hosts first and scan only those")
	set.BoolVar(&config.PingOnly, "ping-only", false, "only discover live hosts, do not scan ports")
	set.BoolVar(&config.JSON, "json", false, "write results as JSON")
	set.BoolVar(&config.XML, "xml", false, "write results as nmap-compatible XML")
	set.BoolVar(&config.Grep, "grep", false, "write results in grepable format")
	set.StringVar(&config.Output, "o", "", "write output to a file")
	set.BoolVar(&config.NoColor, "nc", false, "disable coloured output")
	set.BoolVar(&config.Quiet, "q", false, "suppress the banner")
	set.BoolVar(&config.Version, "version", false, "print the version and exit")

	flagArgs, targets := partition(args)
	if err := set.Parse(flagArgs); err != nil {
		return nil, err
	}
	config.Targets = append(targets, set.Args()...)
	return config, nil
}

func partition(args []string) ([]string, []string) {
	valueFlags := map[string]bool{
		"p": true, "top": true, "c": true, "t": true, "r": true, "o": true,
		"iL": true, "exclude": true, "exclude-file": true, "resume": true,
	}
	var flagArgs []string
	var targets []string
	for index := 0; index < len(args); index++ {
		token := args[index]
		if strings.HasPrefix(token, "-") && token != "-" {
			flagArgs = append(flagArgs, token)
			name := strings.TrimLeft(token, "-")
			if !strings.Contains(name, "=") && valueFlags[name] && index+1 < len(args) {
				index++
				flagArgs = append(flagArgs, args[index])
			}
			continue
		}
		targets = append(targets, token)
	}
	return flagArgs, targets
}
