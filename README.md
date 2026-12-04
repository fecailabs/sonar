# sonar

```
   _________  ____  ____ ______
  / ___/ __ \/ __ \/ __ `/ ___/
 (__  ) /_/ / / / / /_/ / /
/____/\____/_/ /_/\__,_/_/

                   github.com/fecailabs
```

sonar is a fast port and service scanner. It sweeps TCP ports across hosts, IP addresses
and CIDR ranges, then identifies the service and version behind every open port from its
banner and from HTTP/TLS probes — so you learn what is listening, not just that something
is. Written in Go, it ships as one static binary and runs unprivileged.

## Installation

Requires Go 1.23 or newer.

```bash
git clone https://github.com/fecailabs/sonar
cd sonar
go build -o sonar .
```

Or:

```bash
go install github.com/fecailabs/sonar@latest
```

## Usage

Scan the top ports of a host, with service detection:

```bash
sonar scanme.nmap.org
```

Specific ports or ranges, across a range of hosts:

```bash
sonar 10.0.0.0/24 -p 22,80,443,8000-8100
```

Every port, faster, JSON to a file:

```bash
sonar example.com -p all -c 2000 -json -o scan.json
```

Ports only, no service detection:

```bash
sonar 10.0.0.5 --no-detect
```

Read targets from a file, skip out-of-scope hosts:

```bash
sonar -iL scope.txt --exclude 10.0.0.1,10.0.0.0/30 --exclude-file ooscope.txt
```

Find live hosts across a range before scanning, or only list them:

```bash
sonar 10.0.0.0/24 --ping
sonar 10.0.0.0/24 --ping-only
```

Emit nmap-compatible XML to feed other tools (`db_import`, `searchsploit --nmap`, quarry):

```bash
sonar scanme.nmap.org --xml -o scan.xml
```

## Options

| Option | Description |
|--------|-------------|
| `TARGET...` | Hosts, IP addresses or CIDR ranges |
| `-iL <FILE>` | Read targets from a file, one per line |
| `--exclude <LIST>` | Comma-separated hosts, IPs or CIDRs to exclude |
| `--exclude-file <FILE>` | Read exclusions from a file, one per line |
| `-p <SPEC>` | Ports: list, ranges, `top` or `all` (default: top ports) |
| `--top <N>` | Number of top ports when no explicit list is given (default: 100) |
| `-c <N>` | Concurrent connections (default: 500) |
| `-t <MS>` | Connection timeout in milliseconds (default: 1500) |
| `-r <N>` | Connections per second, 0 disables throttling |
| `--resume <FILE>` | Record progress to a state file and skip already-scanned work on re-run |
| `--no-detect` | Skip service and version detection |
| `--ping` | Discover live hosts first and scan only those |
| `--ping-only` | Only discover live hosts, do not scan ports |
| `-json` | Write results as JSON |
| `--xml` | Write results as nmap-compatible XML |
| `--grep` | Write results in grepable format |
| `-o <FILE>` | Write output to a file |
| `-nc` | Disable coloured output |
| `-q` | Suppress the banner |
| `-version` | Print the version and exit |

## Output

Results are grouped by host. Each open port is shown with its detected service and, when
exposed, a version or banner. JSON output is an array of results with the host, IP, port
and service details.

Service detection covers the common cases over a single connection: banner-greeting
services (SSH, FTP, SMTP, POP3, IMAP, VNC, databases) and HTTP/HTTPS servers via their
`Server` header. SYN scanning, UDP and OS detection are not part of this release.

## Legal notice

sonar is intended for authorised security testing, bug bounty programs and educational use
only. Do not scan hosts or networks you do not own or do not have explicit written
permission to test. Unauthorised scanning may be illegal in your jurisdiction. The host
`scanme.nmap.org` is provided by the Nmap project for scan testing.

## License

MIT. See [LICENSE](LICENSE).
