# Changelog

All notable changes to this project are documented in this file. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project adheres to
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0]

### Added
- Concurrent TCP connect scanning of hosts, IP addresses and CIDR ranges, with
  domain resolution, configurable port selection (list, range, top ports or all),
  concurrency, timeout and rate limiting.
- Service and version detection on open ports via banner grabbing and HTTP/TLS probes,
  identifying SSH, FTP, SMTP, POP3, IMAP, VNC, MySQL, HTTP and HTTPS among others.
- Coloured terminal output and JSON output.
