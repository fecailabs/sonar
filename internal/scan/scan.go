package scan

import (
	"context"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/fecailabs/sonar/internal/probe"
	"github.com/fecailabs/sonar/internal/target"
)

var discoveryPorts = []int{80, 443, 22, 3389, 445}

func Discover(hosts []target.Host, timeout time.Duration, concurrency int) []target.Host {
	if concurrency < 1 {
		concurrency = 1
	}
	semaphore := make(chan struct{}, concurrency)
	up := make([]bool, len(hosts))
	var waitGroup sync.WaitGroup
	for index := range hosts {
		waitGroup.Add(1)
		semaphore <- struct{}{}
		go func(position int) {
			defer waitGroup.Done()
			defer func() { <-semaphore }()
			up[position] = alive(hosts[position].IP, timeout)
		}(index)
	}
	waitGroup.Wait()
	var live []target.Host
	for index, host := range hosts {
		if up[index] {
			live = append(live, host)
		}
	}
	return live
}

func alive(ip string, timeout time.Duration) bool {
	for _, port := range discoveryPorts {
		conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, strconv.Itoa(port)), timeout)
		if err == nil {
			conn.Close()
			return true
		}
		if strings.Contains(err.Error(), "refused") {
			return true
		}
	}
	return false
}

type Result struct {
	Host    string        `json:"host"`
	IP      string        `json:"ip"`
	Port    int           `json:"port"`
	Service probe.Service `json:"service"`
}

type Options struct {
	Ports       []int
	Concurrency int
	Timeout     time.Duration
	Rate        int
	Detect      bool
}

type job struct {
	host target.Host
	port int
}

func Run(ctx context.Context, hosts []target.Host, options Options) []Result {
	concurrency := options.Concurrency
	if concurrency < 1 {
		concurrency = 1
	}
	semaphore := make(chan struct{}, concurrency)
	var delay time.Duration
	if options.Rate > 0 {
		delay = time.Second / time.Duration(options.Rate)
	}

	var mutex sync.Mutex
	var results []Result
	var waitGroup sync.WaitGroup

	for _, host := range hosts {
		for _, port := range options.Ports {
			waitGroup.Add(1)
			semaphore <- struct{}{}
			go func(current job) {
				defer waitGroup.Done()
				defer func() { <-semaphore }()
				if delay > 0 {
					time.Sleep(delay)
				}
				if !dial(current.host.IP, current.port, options.Timeout) {
					return
				}
				result := Result{Host: current.host.Label, IP: current.host.IP, Port: current.port}
				if options.Detect {
					result.Service = probe.Detect(current.host.IP, current.port, options.Timeout)
				}
				mutex.Lock()
				results = append(results, result)
				mutex.Unlock()
			}(job{host: host, port: port})
		}
	}
	waitGroup.Wait()

	sort.Slice(results, func(a, b int) bool {
		if results[a].IP != results[b].IP {
			return results[a].IP < results[b].IP
		}
		return results[a].Port < results[b].Port
	})
	return results
}

func dial(ip string, port int, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(ip, strconv.Itoa(port)), timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}
