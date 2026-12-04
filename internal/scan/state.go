package scan

import (
	"bufio"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/fecailabs/sonar/internal/probe"
)

func probeKey(ip string, port int) string {
	return ip + ":" + strconv.Itoa(port)
}

func loadState(path string) (map[string]bool, []Result) {
	done := make(map[string]bool)
	var found []Result
	file, err := os.Open(path)
	if err != nil {
		return done, found
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), "\t")
		if len(fields) < 4 {
			continue
		}
		port, err := strconv.Atoi(fields[2])
		if err != nil {
			continue
		}
		done[probeKey(fields[1], port)] = true
		if fields[3] == "1" {
			result := Result{Host: fields[0], IP: fields[1], Port: port}
			if len(fields) >= 6 {
				result.Service = probe.Service{Name: fields[4], Version: fields[5]}
			}
			found = append(found, result)
		}
	}
	return done, found
}

type stateStore struct {
	mu   sync.Mutex
	file *os.File
}

func newStateStore(path string) *stateStore {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return &stateStore{}
	}
	return &stateStore{file: file}
}

func (s *stateStore) record(label, ip string, port int, open bool, service probe.Service) {
	if s == nil || s.file == nil {
		return
	}
	flag := "0"
	if open {
		flag = "1"
	}
	line := strings.Join([]string{label, ip, strconv.Itoa(port), flag, service.Name, service.Version}, "\t")
	s.mu.Lock()
	s.file.WriteString(line + "\n")
	s.mu.Unlock()
}

func (s *stateStore) close() {
	if s != nil && s.file != nil {
		s.file.Close()
	}
}
