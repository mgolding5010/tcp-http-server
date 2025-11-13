package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
)

func main() {
	// Command line flags
	tcpPort := flag.String("tcp-port", "8080", "Port for TCP server")
	httpPort := flag.String("http-port", "8081", "Port for HTTP server")
	flag.Parse()

	log.Println("Starting TCP and HTTP Echo Servers...")
	log.Printf("TCP server will run on port %s", *tcpPort)
	log.Printf("HTTP server will run on port %s", *httpPort)

	// Channel to receive OS signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Use WaitGroup to manage goroutines
	var wg sync.WaitGroup
	wg.Add(2)

	// Start TCP server in a goroutine
	go func() {
		defer wg.Done()
		if err := StartTCPServer(*tcpPort); err != nil {
			log.Fatalf("Failed to start TCP server: %v", err)
		}
	}()

	// Start HTTP server in a goroutine
	go func() {
		defer wg.Done()
		if err := StartHTTPServer(*httpPort); err != nil {
			log.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	// Wait for interrupt signal
	<-sigChan
	log.Println("Shutting down servers...")

	// Here you could add graceful shutdown logic if needed
	log.Println("Servers stopped")
}
