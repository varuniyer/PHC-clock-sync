// phc-clock-sync keeps the system clock on the time of a PTP hardware clock.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const devicePath = "/dev/ptp_ena"

func logf(format string, arguments ...any) { fmt.Fprintf(os.Stderr, format+"\n", arguments...) }

func fail(err error) {
	logf("%v", err)
	os.Exit(1)
}

func main() {
	descriptor, err := syscall.Open(devicePath, syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
	if err != nil {
		fail(fmt.Errorf("open %s: %w", devicePath, err))
	}
	device := os.NewFile(uintptr(descriptor), devicePath)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	ticker := time.NewTicker(updateInterval)
	wait := func() bool {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
			return true
		}
	}
	if err := synchronize(systemClock{device}, wait, logf); err != nil {
		fail(err)
	}
}
