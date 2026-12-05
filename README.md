# go-ping

[![GoDoc](https://godoc.org/github.com/digineo/go-ping?status.svg)](https://godoc.org/github.com/digineo/go-ping)
[![build](https://github.com/digineo/go-ping/actions/workflows/build.yml/badge.svg)](https://github.com/digineo/go-ping/actions/workflows/build.yml)
[![Codecov](https://codecov.io/gh/digineo/go-ping/branch/master/graph/badge.svg)](https://codecov.io/gh/digineo/go-ping)

A simple ICMP Echo implementation, based on [golang.org/x/net/icmp][net-icmp].

Some sample programs are provided in `cmd/`:

- [**`ping-test`**][ping-test] is a really simple ping clone
- [**`multiping`**][multiping] provides an interactive TUI to ping multiple hosts
- [**`ping-monitor`**][monitor] pings multiple hosts in parallel, but just prints the summary every so often
- [**`pingnet`**][pingnet] allows to ping every host in a CIDR range (e.g. 0.0.0.0/0 :-))

[net-icmp]: https://godoc.org/golang.org/x/net/icmp
[ping-test]: https://github.com/digineo/go-ping/tree/master/cmd/ping-test
[multiping]: https://github.com/digineo/go-ping/tree/master/cmd/multiping
[monitor]: https://github.com/digineo/go-ping/tree/master/cmd/ping-monitor
[pingnet]: https://github.com/digineo/go-ping/tree/master/cmd/pingnet

## Features

- [x] IPv4 and IPv6 support
- [x] Unicast and multicast support
- [x] Privileged and unprivileged (UDP) support
- [x] configurable retry amount and timeout duration
- [x] configurable payload size (and content)
- [x] round trip time measurement, using kernel receive timestamps on Linux and Darwin

## Usage

For privileged ICMP (requires root or CAP_NET_RAW):
```go
pinger, err := ping.New("0.0.0.0", "::")
```

For unprivileged ICMP (works on Linux and Darwin if allowed):
```go
pinger, err := ping.NewUDP("0.0.0.0", "::")
```

On Linux, the process's group must be allowed by
`net.ipv4.ping_group_range`. For example, to allow all groups:
```sh
sudo sysctl -w 'net.ipv4.ping_group_range=0 2147483647'
```

On Linux, unprivileged sockets use their own ICMP identifiers and ignore
`Pinger.Id`. Darwin uses `Pinger.Id` for both socket types.

On Linux, unprivileged sockets do not receive ICMP errors such as
"destination unreachable". An unreachable target results in a timeout instead.

The tests use IPv4 and IPv6 loopback addresses. Set `RUN_UNPRIVILEGED=1` to
require unprivileged sockets to be available, and `RUN_PRIVILEGED=1` to enable
the tests that require root or `CAP_NET_RAW`.

## Contribute

Simply fork and create a pull-request. We'll try to respond in a timely
fashion.

## Software using this library

* [Ping Exporter for Prometheus](https://github.com/czerwonk/ping_exporter)

Please create a pull request to get your software listed.

## License

MIT License, Copyright (c) 2018 Digineo GmbH

<https://www.digineo.de>
