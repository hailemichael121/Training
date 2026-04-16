package api

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"

	"asterix-call-training-lab/asterisk"
	"asterix-call-training-lab/callmanager"
	"asterix-call-training-lab/config"
)

func Start(cfg config.Config, astClient *asterisk.AsteriskClient, cm *callmanager.Manager) error {
	server := &Server{
		config:      cfg,
		callManager: cm,
	}

	r := mux.NewRouter()

	// CRITICAL: CORS middleware MUST be first
	r.Use(corsMiddleware)

	// Add a simple test endpoint to verify CORS
	r.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ping":"pong"}`))
	}).Methods(http.MethodGet, http.MethodOptions)

	// All routes
	r.HandleFunc("/health", server.HealthHandler).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/calls", server.ListCallsHandler).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/calls", server.CreateCallHandler).Methods(http.MethodPost, http.MethodOptions)
	r.HandleFunc("/calls/{id}", server.GetCallHandler).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/calls/{id}/answer", server.AnswerHandler).Methods(http.MethodPost, http.MethodOptions)
	r.HandleFunc("/calls/{id}/dtmf", server.SendDTMFHandler).Methods(http.MethodPost, http.MethodOptions)
	r.HandleFunc("/calls/{id}/hangup", server.HangupHandler).Methods(http.MethodPost, http.MethodOptions)
	r.HandleFunc("/system/info", server.SystemInfoHandler).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/system/state", server.SystemStateHandler).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/events/stream", server.EventsStreamHandler).Methods(http.MethodGet, http.MethodOptions)
	r.HandleFunc("/calls/originate", server.CreateRealCallHandler).Methods(http.MethodPost, http.MethodOptions)
	// Log all registered routes for debugging
	log.Println("📋 Registered routes:")
	r.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		path, _ := route.GetPathTemplate()
		methods, _ := route.GetMethods()
		log.Printf("   %s %s", methods, path)
		return nil
	})

	log.Printf("🚀 HTTP server starting on port %s", cfg.Port)
	log.Println("═══════════════════════════════════════════════════════")
	log.Println("✅ SYSTEM READY - Waiting for calls...")
	log.Println("═══════════════════════════════════════════════════════")

	return http.ListenAndServe(":"+cfg.Port, r)
}
