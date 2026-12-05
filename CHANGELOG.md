# Changelog

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.4.0] - 2026-12-05

### Changed

- Round trip times are measured with the kernel's receive timestamp on Linux
  (`SO_TIMESTAMPNS`) and Darwin (`SO_TIMESTAMP`), instead of `time.Now()`
  after the receiving goroutine got scheduled. This lowers measured RTTs by
  about 40-50 µs on loopback and brings them in line with `ping(8)`. Other
  platforms are unchanged (#20, #27).
- `New` and `NewUDP` return an error if the timestamp socket option cannot
  be enabled.

## [1.3.0] - 2026-11-20

### Added

- `NewUDP` opens unprivileged ICMP sockets (`udp4`/`udp6`) on Linux and
  Darwin. On Linux, the process's group must be allowed by
  `net.ipv4.ping_group_range`. Unprivileged sockets on Linux use their own
  ICMP identifier instead of `Pinger.Id` and do not receive ICMP errors, so
  an unreachable target results in a timeout (#26).

### Changed

- **Breaking:** `SetLogger` takes a `*slog.Logger` instead of a
  `github.com/digineo/go-logwrap` logger. Without a logger (or with `nil`),
  `slog.Default()` is used at log time.
- Go 1.26 is required (previously 1.23). Dependencies were updated.
- Random payloads are generated with `crypto/rand` instead of `math/rand`.
- `SetMark` accesses the socket via `SyscallConn` instead of reflecting on
  internals of the standard library.

### Fixed

- `PingMulticast` returned a channel that was closed right away, because
  its context was cancelled on return. It now waits for the given duration.
- Closing a multicast request no longer blocks when the caller does not read
  all replies. Unread replies are discarded.
- Pinging an address family without a bound socket returns an error instead
  of panicking.

## [1.2.0] - 2025-08-25

### Added

- `Pinger.SetMark` sets the `SO_MARK` socket option (fwmark) on all bound
  sockets. It is only supported on Linux and returns an error elsewhere.
- `pingnet` has a new flag `-m` to set the socket mark.

### Changed

- Go 1.23 is required (previously 1.20). Dependencies were updated.

## [1.1.0] - 2024-04-06

### Added

- `Pinger.Id` sets the ICMP identifier. It defaults to the process ID.
- `Pinger.SequenceCounter` points to the sequence counter. It defaults to a
  counter shared by all pingers of the process.

### Changed

- Replies are matched by ICMP identifier and sequence number, not by
  sequence number alone.
- Go 1.20 is required (previously 1.15). Dependencies were updated.

[1.4.0]: https://github.com/digineo/go-ping/compare/v1.3.0...v1.4.0
[1.3.0]: https://github.com/digineo/go-ping/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/digineo/go-ping/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/digineo/go-ping/compare/v1.0.1...v1.1.0
