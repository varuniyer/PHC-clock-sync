// phc-clock-sync keeps the system clock on the time of a PTP hardware clock, whose path is its one argument.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("usage: phc-clock-sync <PTP hardware clock device>")
	}
	device, err := os.Open(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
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
	if err := synchronize(systemClock{device}, wait, log.Printf); err != nil {
		log.Fatal(err)
	}
}
