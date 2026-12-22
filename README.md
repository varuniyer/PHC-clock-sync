# phc-clock-sync

phc-clock-sync is a Linux daemon that keeps the system clock on the time of a PTP hardware clock (PHC), written in Go with the standard library alone. It runs on arm64 and amd64.

## Quickstart

You need Go, a checkout of this repository, and a machine with a PTP hardware clock.

1. Build the binary with this command:
   ```
   CGO_ENABLED=0 go build -o phc-clock-sync .
   ```
2. Stop any other program that sets the system clock.
3. Start it on the clock's device as root (see [Running](docs/running.md)):
   ```
   sudo ./phc-clock-sync /dev/ptp0
   ```

## Documentation

- [Running](docs/running.md) covers the argument, the privileges, and the log lines.
- [Clock Correction](docs/servo.md) states how phc-clock-sync measures and corrects the clock.
- [Builds and Releases](docs/builds.md) covers the workflow and what a release holds.
- [Tests](docs/tests.md) covers what the Go tests simulate and what only a hardware clock shows.
