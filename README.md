# PHC-clock-sync

<p><img src="docs/logo.svg" alt="The logo shows a chip with a clock face." height="200"></p>

PHC-clock-sync is a Linux daemon that keeps the system clock on the time of a PTP hardware clock (PHC), written in Go with the standard library alone. It runs on arm64 and amd64, and its binary is `phc-clock-sync`.

## Quickstart

You need Go, a checkout of this repository, and a machine with a PTP hardware clock.

1. Build the binary with this command:
   ```
   CGO_ENABLED=0 go build -o phc-clock-sync .
   ```
2. Stop any other program that sets the system clock.
3. Link `/dev/ptp_ena` to the clock's device, and start it as root (see [Running](docs/running.md)):
   ```
   sudo ln -s ptp0 /dev/ptp_ena
   sudo ./phc-clock-sync
   ```

## Documentation

- [Running](docs/running.md) covers the device, the privileges, and the log lines.
- [Clock Correction](docs/servo.md) states how PHC-clock-sync measures and corrects the clock.
- [Builds](docs/builds.md) covers the image build and the checks.
- [Tests](docs/tests.md) covers what the Go tests simulate and what only a hardware clock shows.
