package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// EchoRequest represents an HTTP echo request
type EchoRequest struct {
	Message  string            `json:"message"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// EchoResponse represents an HTTP echo response
type EchoResponse struct {
	Message   string            `json:"message"`
	Metadata  map[string]string `json:"metadata"`
	Timestamp int64             `json:"timestamp"`
}

// EchoHandler handles HTTP echo requests
func EchoHandler(w http.ResponseWriter, r *http.Request) {
	log.Printf("HTTP %s request to %s", r.Method, r.URL.Path)

	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	// Handle preflight requests
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req EchoRequest

	// Parse JSON if content type is application/json
	if r.Header.Get("Content-Type") == "application/json" && len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
	} else {
		// For non-JSON requests, use the body as message
		req.Message = string(body)
	}

	// If no message provided, use a default
	if req.Message == "" {
		req.Message = fmt.Sprintf("HTTP %s request to %s", r.Method, r.URL.Path)
	}

	// Create response
	response := EchoResponse{
		Message:   fmt.Sprintf("Protocol: HTTP | Echo: %s", req.Message),
		Metadata:  req.Metadata,
		Timestamp: time.Now().Unix(),
	}

	// Add server metadata
	if response.Metadata == nil {
		response.Metadata = make(map[string]string)
	}
	response.Metadata["server"] = "http-echo-server"
	response.Metadata["protocol"] = "HTTP"
	response.Metadata["method"] = r.Method
	response.Metadata["path"] = r.URL.Path
	response.Metadata["user-agent"] = r.Header.Get("User-Agent")
	response.Metadata["content-type"] = r.Header.Get("Content-Type")

	// Set response headers
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Send response
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}

// HealthHandler provides a health check endpoint
func HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"server": "http-echo-server",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// StartHTTPServer starts the HTTP server
func StartHTTPServer(port string) error {
	mux := http.NewServeMux()

	// Register handlers
	mux.HandleFunc("/echo", EchoHandler)
	mux.HandleFunc("/health", HealthHandler)
	mux.HandleFunc("/", EchoHandler) // Catch-all for any path

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("HTTP server listening on port %s", port)
	return server.ListenAndServe()
}
