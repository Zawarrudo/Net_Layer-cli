# netlayer

A lightweight CLI tool written in Go that diagnoses network problems **layer by layer**.

Instead of running `ping`, `nslookup` and `traceroute` by hand and interpreting each output, netlayer runs a pipeline of checks from the bottom up and stops at the first failure, pointing directly at the layer where the problem lives.

> **Status:** early development. Built as a hands-on project to learn Go and consolidate networking and security fundamentals.

## How it works

Each check builds on the previous one. If a layer fails, everything above it is meaningless, so netlayer stops and reports where things broke.

| # | Check             | Validates                              | If it fails, suspect...        | Status  |
|---|-------------------|----------------------------------------|--------------------------------|---------|
| 1 | Interface         | Active interface with an IPv4 address  | Cable, Wi-Fi, DHCP             | ✅ Done |
| 2 | Gateway           | Default gateway is reachable           | Local network, router          | ✅ Done |
| 3 | Internet (by IP)  | Reaches a public IP (e.g. 8.8.8.8)     | Routing, ISP                   | Planned |
| 4 | DNS               | Names resolve correctly                | DNS server                     | Planned |
| 5 | TCP port          | Connects to a port (e.g. 443)          | Firewall, service down         | Planned |
| 6 | TLS               | Certificate is valid and not expired   | Certificate, interception      | Planned |

### Gateway check details

1. Reads the Linux routing table (`/proc/net/route`) and finds the default route.
2. Decodes the gateway IP, which is stored as little-endian hexadecimal.
3. Tries TCP connections to ports 80, 443 and 53 with a 2-second timeout.

A connection **refused** (RST) still counts as success: it proves the gateway is alive, it just has no service on that port. A **timeout** means nobody answered.

## Example output

All checks passing:

```
$ netlayer
[OK]     Interface: interface wlan0 with IP 192.168.15.9
[OK]     Gateway: gateway 192.168.15.1 responded (port 80 open)
```

Failure at the first layer (Wi-Fi off):

```
$ netlayer
[FAIL]   Interface: no active interface with IPv4
```

Failure at the second layer (connected, but router unreachable):

```
$ netlayer
[OK]     Interface: interface wlan0 with IP 192.168.15.9
[FAIL]   Gateway: gateway 192.168.15.1 did not respond
```

## Installation

Requires [Go](https://go.dev/dl/) 1.21 or later.

```bash
git clone https://github.com/YOUR_USERNAME/netlayer.git
cd netlayer
go build -o netlayer .
./netlayer
```

Or run it directly:

```bash
go run main.go
```

## Known limitations

- **Linux only for now.** The gateway check reads `/proc/net/route`, which does not exist on Windows or macOS. Cross-platform support is planned using Go build tags.
- Some routers silently drop packets to closed ports, which can cause a **false negative** (timeout even though the host is alive). A real ICMP ping or an ARP lookup would avoid this.

## Roadmap

- [x] Interface check
- [x] Default gateway check
- [ ] Split link (L1/L2) and IP (L3) checks
- [ ] Internet, DNS, TCP and TLS checks
- [ ] Refactor checks into a common interface (struct + interface pipeline)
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