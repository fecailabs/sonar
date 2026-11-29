package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/fecailabs/sonar/internal/scan"
)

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
