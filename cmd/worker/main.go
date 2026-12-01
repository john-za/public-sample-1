// Command worker is a background process: no port, it just runs and logs.
// Run it as an extra process with the start command /app/worker.
package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	interval := flag.Duration("interval", 300*time.Second, "time between ticks")
	flag.Parse()

	// Kubernetes sends SIGTERM on shutdown; stop cleanly.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("Worker started, ticking every %s", *interval)
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			log.Println("Worker stopping")
			return
		case <-ticker.C:
			log.Printf("Worker tick %d", n)
		}
	}
}
