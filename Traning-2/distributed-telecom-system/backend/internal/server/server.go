package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"telecom-system/backend/internal/asterisk"
	"telecom-system/backend/internal/callmanager"
	"telecom-system/backend/internal/config"

	"github.com/gorilla/mux"
)

type Server struct {
	config      config.Config
	callManager *callmanager.Manager
	asterisk    *asterisk.Client
	http        *http.Server
}

func New(cfg config.Config, cm *callmanager.Manager, ast *asterisk.Client) *Server {
	return &Server{
		config:      cfg,
		callManager: cm,
		asterisk:    ast,
	}
}

func (s *Server) Start() error {
	r := mux.NewRouter()

	// Middleware
	r.Use(corsMiddleware)
	r.Use(loggingMiddleware)

	// Health endpoints
	r.HandleFunc("/health", s.healthHandler).Methods("GET", "OPTIONS")
	r.HandleFunc("/system/info", s.systemInfoHandler).Methods("GET", "OPTIONS")
	r.HandleFunc("/system/stats", s.statsHandler).Methods("GET", "OPTIONS")

	// Call endpoints
	r.HandleFunc("/calls", s.listCallsHandler).Methods("GET", "OPTIONS")
	r.HandleFunc("/calls", s.createCallHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/calls/{id}", s.getCallHandler).Methods("GET", "OPTIONS")
	r.HandleFunc("/calls/{id}/answer", s.answerHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/calls/{id}/dtmf", s.dtmfHandler).Methods("POST", "OPTIONS")
	r.HandleFunc("/calls/{id}/hangup", s.hangupHandler).Methods("POST", "OPTIONS")

	// Events
	r.HandleFunc("/events/stream", s.eventsHandler).Methods("GET", "OPTIONS")

	s.http = &http.Server{
		Addr:         ":" + s.config.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("🚀 HTTP server listening on port %s", s.config.Port)
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return s.http.Shutdown(ctx)
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"asterisk":  "connected",
	})
}

func (s *Server) systemInfoHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"service": "distributed-telecom-system",
		"version": "2.0.0",
		"asterisk": map[string]string{
			"url": s.config.AsteriskURL,
			"app": s.config.AsteriskApp,
		},
	})
}

func (s *Server) statsHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.callManager.GetStats())
}

func (s *Server) listCallsHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"calls": s.callManager.ListCalls(),
		"count": len(s.callManager.ListCalls()),
	})
}

func (s *Server) createCallHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		From string `json:"from"`
		To   string `json:"to"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	if req.From == "" {
		req.From = "web-client"
	}
	if req.To == "" {
		req.To = "300"
	}

	call, err := s.callManager.CreateCall(req.From, req.To)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "Call created",
		"call":    call,
	})
}

func (s *Server) getCallHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	call, ok := s.callManager.GetCall(id)
	if !ok {
		writeError(w, http.StatusNotFound, "Call not found")
		return
	}
	writeJSON(w, http.StatusOK, call)
}

func (s *Server) answerHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if err := s.callManager.AnswerCall(id); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Call answered"})
}

func (s *Server) dtmfHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var req struct {
		Digit string `json:"digit"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Digit == "" {
		writeError(w, http.StatusBadRequest, "Digit is required")
		return
	}

	if err := s.callManager.SendDTMF(id, req.Digit); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "DTMF sent"})
}

func (s *Server) hangupHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if err := s.callManager.HangupCall(id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "Call hung up"})
}

func (s *Server) eventsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "Streaming not supported")
		return
	}

	events, cancel := s.callManager.Subscribe()
	defer cancel()

	fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	for {
		select {
		case <-r.Context().Done():
			return
		case event, ok := <-events:
			if !ok {
				return
			}
			data, _ := json.Marshal(event)
			fmt.Fprintf(w, "data: %s\n\n", data)
			flusher.Flush()
		}
	}
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("→ %s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
