package probe

import (
	"crypto/tls"
	"net"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Service struct {
	Name    string `json:"name,omitempty"`
	Version string `json:"version,omitempty"`
	Banner  string `json:"banner,omitempty"`
}

type signature struct {
	pattern *regexp.Regexp
	name    string
	version *regexp.Regexp
}

var signatures = []signature{
	{regexp.MustCompile(`(?i)^SSH-\d`), "ssh", regexp.MustCompile(`(?i)^SSH-[\d.]+-(\S+)`)},
	{regexp.MustCompile(`(?i)^220[- ].*(ftp|filezilla|vsftpd|proftpd|pure-ftpd)`), "ftp", nil},
	{regexp.MustCompile(`(?i)^220[- ].*(smtp|esmtp|postfix|exim|sendmail)`), "smtp", nil},
	{regexp.MustCompile(`^\+OK`), "pop3", nil},
	{regexp.MustCompile(`^\* OK`), "imap", nil},
	{regexp.MustCompile(`(?i)^RFB \d`), "vnc", nil},
	{regexp.MustCompile(`(?i)mariadb|mysql`), "mysql", nil},
	{regexp.MustCompile(`(?i)redis_version`), "redis", nil},
}

var versionPattern = regexp.MustCompile(`\d+(?:\.\d+)+[\w.+-]*`)
var serverHeader = regexp.MustCompile(`(?im)^Server:\s*(.+?)\s*$`)

var defaults = map[int]string{
	21: "ftp", 22: "ssh", 23: "telnet", 25: "smtp", 53: "domain", 80: "http",
	110: "pop3", 111: "rpcbind", 135: "msrpc", 139: "netbios-ssn", 143: "imap",
	443: "https", 445: "microsoft-ds", 465: "smtps", 587: "submission",
	993: "imaps", 995: "pop3s", 1433: "ms-sql", 1723: "pptp", 3306: "mysql",
	3389: "ms-wbt-server", 5432: "postgresql", 5900: "vnc", 6379: "redis",
	8080: "http-proxy", 8443: "https-alt", 9200: "elasticsearch",
	11211: "memcached", 27017: "mongodb",
}

func Detect(ip string, port int, timeout time.Duration) Service {
	address := net.JoinHostPort(ip, strconv.Itoa(port))
	if service, ok := grabPlain(address, ip, timeout); ok {
		return service
	}
	if service, ok := grabTLS(ip, address, timeout); ok {
		return service
	}
	return Service{Name: defaults[port]}
}

func grabPlain(address, ip string, timeout time.Duration) (Service, bool) {
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err != nil {
		return Service{}, false
	}
	defer conn.Close()

	conn.SetReadDeadline(time.Now().Add(timeout))
	buffer := make([]byte, 2048)
	count, _ := conn.Read(buffer)
	if count > 0 {
		return identify(string(buffer[:count])), true
	}

	conn.SetWriteDeadline(time.Now().Add(timeout))
	if _, writeErr := conn.Write([]byte("GET / HTTP/1.0\r\nHost: " + ip + "\r\nUser-Agent: sonar\r\n\r\n")); writeErr != nil {
		return Service{}, false
	}
	conn.SetReadDeadline(time.Now().Add(timeout))
	count, _ = conn.Read(buffer)
	if count > 0 {
		response := string(buffer[:count])
		if strings.HasPrefix(response, "HTTP/") {
			return httpService("http", response), true
		}
		return identify(response), true
	}
	return Service{}, false
}

func grabTLS(ip, address string, timeout time.Duration) (Service, bool) {
	dialer := &net.Dialer{Timeout: timeout}
	conn, err := tls.DialWithDialer(dialer, "tcp", address, &tls.Config{InsecureSkipVerify: true})
	if err != nil {
		return Service{}, false
	}
	defer conn.Close()

	conn.SetWriteDeadline(time.Now().Add(timeout))
	if _, writeErr := conn.Write([]byte("GET / HTTP/1.0\r\nHost: " + ip + "\r\nUser-Agent: sonar\r\n\r\n")); writeErr != nil {
		return Service{Name: "ssl"}, true
	}
	conn.SetReadDeadline(time.Now().Add(timeout))
	buffer := make([]byte, 2048)
	count, _ := conn.Read(buffer)
	if count > 0 && strings.HasPrefix(string(buffer[:count]), "HTTP/") {
		return httpService("https", string(buffer[:count])), true
	}
	return Service{Name: "ssl"}, true
}

func identify(banner string) Service {
	trimmed := strings.TrimSpace(strings.Split(banner, "\n")[0])
	service := Service{Banner: trimmed}
	for _, candidate := range signatures {
		if candidate.pattern.MatchString(banner) {
			service.Name = candidate.name
			if candidate.version != nil {
				if match := candidate.version.FindStringSubmatch(trimmed); match != nil {
					service.Version = match[1]
				}
			}
			break
		}
	}
	if service.Version == "" {
		service.Version = versionPattern.FindString(trimmed)
	}
	return service
}

func httpService(name, response string) Service {
	service := Service{Name: name}
	if match := serverHeader.FindStringSubmatch(response); match != nil {
		service.Banner = match[1]
		service.Version = versionPattern.FindString(match[1])
	}
	return service
}
