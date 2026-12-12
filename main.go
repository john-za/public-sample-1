package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

// clockInterval is how often the web process logs the current time.
const clockInterval = 5 * time.Minute

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, World. It works 1234567890!")
	log.Println("Logging request:", r.Method, r.URL.Path)
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "ok")
}

func main() {
	// Tag every log line with the hostname: in Kubernetes that's the pod name,
	// so lines from different instances can be told apart.
	host, err := os.Hostname()
	if err != nil {
		host = "unknown-host"
	}
	log.SetPrefix("[" + host + "] ")

	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/healthz", healthzHandler)

	// Log the current time at startup, then every 5 minutes alongside serving requests.
	log.Println("Web process time:", time.Now().UTC().Format(time.RFC3339))
	go func() {
		for now := range time.Tick(clockInterval) {
			log.Println("Web process time:", now.UTC().Format(time.RFC3339))
		}
	}()

	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
