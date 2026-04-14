package api

import (
	"encoding/json"
	"net/http"

	"asterix-call-training-lab/callmanager"
	"asterix-call-training-lab/config"
)

// These handlers respond to HTTP requests from the frontend or other clients.
// Server holds the HTTP server state and dependencies.
type Server struct {
	config      config.Config
	callManager *callmanager.Manager
}

// NewServer creates a new HTTP server instance.
func NewServer(cfg config.Config, cm *callmanager.Manager) *Server {
	return &Server{
		config:      cfg,
		callManager: cm,
	}
}

// HealthHandler returns a simple health check response.
// GET /health
func (s *Server) HealthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":   "healthy",
		"asterisk": "connected",
	})
}

// ListCallsHandler returns all active calls.
// GET /calls
func (s *Server) ListCallsHandler(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.callManager.GetStats())
}

// SystemInfoHandler returns system information including configuration.
// GET /system/info
func (s *Server) SystemInfoHandler(w http.ResponseWriter, r *http.Request) {
	info := map[string]interface{}{
		"service": "telecom-engine",
		"version": "1.0.0",
		"asterisk": map[string]string{
			"url":   s.config.AsteriskURL,
			"app":   s.config.AsteriskApp,
			"state": "connected",
		},
		"calls": s.callManager.GetStats(),
	}
	json.NewEncoder(w).Encode(info)
}
