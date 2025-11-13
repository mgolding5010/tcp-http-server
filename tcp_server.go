package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"time"
)

// StartTCPServer starts a TCP server that echoes back messages with protocol information
func StartTCPServer(port string) error {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("failed to listen on port %s: %v", port, err)
	}
	defer listener.Close()

	log.Printf("TCP server listening on port %s", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("Error accepting connection: %v", err)
			continue
		}

		// Handle each connection in a goroutine
		go handleTCPConnection(conn)
	}
}

// handleTCPConnection handles a single TCP connection
func handleTCPConnection(conn net.Conn) {
	defer conn.Close()

	remoteAddr := conn.RemoteAddr().String()
	log.Printf("TCP connection established from %s", remoteAddr)

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		message := scanner.Text()
		if message == "" {
			continue
		}

		log.Printf("TCP message received from %s: %s", remoteAddr, message)

		// Create echo response with protocol information
		timestamp := time.Now().Format(time.RFC3339)
		response := fmt.Sprintf("Protocol: TCP | Echo: %s | Timestamp: %s | Remote: %s\n", 
			message, timestamp, remoteAddr)

		// Send echo response
		if _, err := conn.Write([]byte(response)); err != nil {
			log.Printf("Error writing to TCP connection: %v", err)
			return
		}
	}

	if err := scanner.Err(); err != nil {
		log.Printf("Error reading from TCP connection: %v", err)
	}

	log.Printf("TCP connection closed from %s", remoteAddr)
}

