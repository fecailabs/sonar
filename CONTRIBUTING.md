# Contributing

Contributions are welcome. Please open an issue to discuss significant changes before
sending a pull request.

## Development

```bash
go build ./...
go test ./...
go vet ./...
gofmt -l .
```

`gofmt -l .` must print nothing and `go vet ./...` must pass before a pull request.

## Structure

- `internal/target` resolves hosts, IPs and CIDR ranges to addresses.
- `internal/ports` parses port specifications and holds the top-ports list.
- `internal/scan` runs the concurrent connect scan.
- `internal/probe` performs service and version detection on open ports.

Add a service signature in `internal/probe` with a banner pattern and, where useful, a
version pattern, and cover it with a test.

## Scope

sonar is for authorised security testing and research. Only scan hosts you own or are
explicitly permitted to assess.
