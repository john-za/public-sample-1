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
	// Tag every log line with the hostname: in Kubernetes that's the pod name,
	// so lines from different instances can be told apart.
	host, err := os.Hostname()
	if err != nil {
		host = "unknown-host"
	}
	log.SetPrefix("[" + host + "] ")

	interval := flag.Duration("interval", 10*time.Minute, "time between ticks")
	flag.Parse()

	// Kubernetes sends SIGTERM on shutdown; stop cleanly.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log.Printf("Worker started, ticking every %s, time: %s", *interval, time.Now().UTC().Format(time.RFC3339))
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	for n := 1; ; n++ {
		select {
		case <-ctx.Done():
			log.Println("Worker stopping")
			return
		case now := <-ticker.C:
			log.Printf("Worker tick %d, time: %s", n, now.UTC().Format(time.RFC3339))
		}
	}
}
