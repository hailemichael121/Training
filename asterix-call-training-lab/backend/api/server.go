// Package api provides the HTTP server that exposes the REST API.
// - The server ties together all components (Asterisk client, call manager)
// - Router (gorilla/mux) maps URL paths to handler functions
// - The server runs in the main goroutine, blocking until shutdown
package api

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"

	"asterix-call-training-lab/asterisk"
	"asterix-call-training-lab/callmanager"
	"asterix-call-training-lab/config"
)

// Start initializes and starts the HTTP server.
// It connects to Asterisk, sets up routes, and begins listening.
func Start(cfg config.Config, astClient *asterisk.AsteriskClient, cm *callmanager.Manager) error {
	// Create the server with all dependencies
	server := &Server{
		config:      cfg,
		callManager: cm,
	}

	// Set up router with routes
	r := mux.NewRouter()
	r.Use(corsMiddleware)

	// Register route handlers
	r.HandleFunc("/health", server.HealthHandler).Methods(http.MethodGet)
	r.HandleFunc("/calls", server.ListCallsHandler).Methods(http.MethodGet)
	r.HandleFunc("/system/info", server.SystemInfoHandler).Methods(http.MethodGet)

	log.Printf("🚀 HTTP server starting on port %s", cfg.Port)
	log.Println("═══════════════════════════════════════════════════════")
	log.Println("✅ SYSTEM READY - Waiting for calls...")
	log.Println("═══════════════════════════════════════════════════════")

	// Block forever, listening for requests
	return http.ListenAndServe(":"+cfg.Port, r)
}
