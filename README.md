# tcpprobe-go

`tcpprobe-go` opens a TCP connection to every target in a list, measures how long the handshake takes, and reports the results. It is one Go binary with no runtime dependencies, built for checking resolver and service endpoints from inside a network.

## Quick start

```
go build -o tcpprobe .
./tcpprobe targets.txt --workers 16
```

`targets.txt` holds one `host` or `host:port` per line. Lines starting with `#` are comments and repeated entries are collapsed.

```
# public resolvers
1.1.1.1:53
8.8.8.8:53
dns.google
```

Sample output:

```
TARGET           STATUS  LATENCY   ERROR
1.1.1.1:53       ok      12.418ms
8.8.8.8:53       ok      24.905ms
dns.google:443   fail              dial tcp: i/o timeout

2/3 reachable  min=12.418ms mean=18.662ms p95=24.905ms max=24.905ms
```

## How it works

The target file is read with a buffered scanner, so a large list never has to fit in memory at once. Each target index is pushed through a fixed-size worker pool; every worker dials with a context deadline and closes the socket as soon as it is established. Results are written back at the original index, so output order always matches input order.

Latency covers the connect call only. DNS resolution happens inside the dialer and is included in the measurement.

## Options

| Flag | Default | Meaning |
| --- | --- | --- |
| `--workers` | `8` | number of concurrent connect attempts |
| `--timeout` | `2s` | per-target deadline for the connect |
| `--json` | `false` | emit machine-readable results instead of the table |

Exit codes: `0` when every target answered, `1` when at least one failed, `2` for usage errors.

The JSON form reports each target plus an aggregate summary:

```json
{
  "results": [
    {"target": "1.1.1.1:53", "ok": true, "latency_ms": 12.418}
  ]
}
```

## Project layout

- `main.go` - flag parsing, table and JSON writers
- `probe.go` - dialer interface, worker pool, latency summary
- `targets.go` - scanner-based target parsing and default port handling
- `probe_test.go` - pool ordering, parsing and summary tests

## Development

```
gofmt -l .
go vet ./...
go test ./...
```

Source: https://github.com/ammyymmay/tcpprobe-go
