# netlayer

A lightweight CLI tool written in Go that diagnoses network problems **layer by layer**.

Instead of running `ping`, `nslookup` and `traceroute` by hand and interpreting each output, netlayer runs a pipeline of checks from the bottom up and stops at the first failure, pointing directly at the layer where the problem lives.

> **Status:** early development. Built as a hands-on project to learn Go and consolidate networking and security fundamentals.

## How it works

Each check builds on the previous one. If a layer fails, everything above it is meaningless, so netlayer stops and reports where things broke.

| # | Check             | Validates                              | If it fails, suspect...        | Status  |
|---|-------------------|----------------------------------------|--------------------------------|---------|
| 1 | Interface         | Active interface with an IPv4 address  | Cable, Wi-Fi, DHCP             | ✅ Done |
| 2 | Gateway           | Default gateway is reachable           | Local network, router          | Planned |
| 3 | Internet (by IP)  | Reaches a public IP (e.g. 8.8.8.8)     | Routing, ISP                   | Planned |
| 4 | DNS               | Names resolve correctly                | DNS server                     | Planned |
| 5 | TCP port          | Connects to a port (e.g. 443)          | Firewall, service down         | Planned |
| 6 | TLS               | Certificate is valid and not expired   | Certificate, interception      | Planned |

## Example output

```
$ netlayer
[OK]     interface wlan0 with IP 192.168.15.9
```

When something is wrong:

```
$ netlayer
[FAIL]   no active interface with IPv4
```

## Installation

Requires [Go](https://go.dev/dl/) 1.21 or later.

```bash
git clone https://github.com/Zawarrudo/netlayer.git
cd netlayer
go build -o netlayer .
./netlayer
```

Or run it directly:

```bash
go run main.go
```

## Roadmap

- [x] Interface check
- [ ] Split link (L1/L2) and IP (L3) checks
- [ ] Gateway, internet, DNS, TCP and TLS checks
- [ ] Concurrent checks with timeouts (goroutines)
- [ ] Structured JSON output
- [ ] Security-oriented checks (unexpected open ports, DNS answer mismatches, certificate anomalies)
- [ ] Cross-platform builds (Linux and Windows)

## Why this project

netlayer is meant to bridge two areas: network troubleshooting and defensive security. The planned JSON output makes the results easy to feed into log analysis tools, such as a brute-force detection pipeline.

## Project structure

```
netlayer/
├── go.mod
├── main.go
└── README.md
```

## License

MIT