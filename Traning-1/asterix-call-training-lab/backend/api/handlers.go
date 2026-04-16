package api

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/mux"

	"asterix-call-training-lab/callmanager"
	"asterix-call-training-lab/config"
)

type Server struct {
	config      config.Config
	callManager *callmanager.Manager
}

func NewServer(cfg config.Config, cm *callmanager.Manager) *Server {
	return &Server{config: cfg, callManager: cm}
}

func (s *Server) HealthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":   "healthy",
		"asterisk": "connected",
	})
}

func (s *Server) ListCallsHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"calls": s.callManager.ListCalls(),
	})
}

// SystemStateHandler - THIS WAS MISSING
func (s *Server) SystemStateHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"health": s.callManager.Health(),
		"calls":  s.callManager.ListCalls(),
	})
}

func (s *Server) SystemInfoHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"service": "telecom-engine",
		"version": "1.0.0",
		"asterisk": map[string]string{
			"url":   s.config.AsteriskURL,
			"app":   s.config.AsteriskApp,
			"state": "connected",
		},
		"health": s.callManager.Health(),
		"calls":  s.callManager.ListCalls(),
	})
}

func (s *Server) GetCallHandler(w http.ResponseWriter, r *http.Request) {
	callID := mux.Vars(r)["id"]
	call, ok := s.callManager.GetCall(callID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "call not found"})
		return
	}
	writeJSON(w, http.StatusOK, call)
}

func (s *Server) CreateCallHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid request body"})
		return
	}
	if req.From == "" {
		req.From = "mobile-ui"
	}
	if req.To == "" {
		req.To = "300"
	}

	call := s.callManager.StartSimulatedCall(req.From, req.To)
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"message": fmt.Sprintf("call %s created", call.ID),
		"call":    call,
	})
}

func (s *Server) SendDTMFHandler(w http.ResponseWriter, r *http.Request) {
	callID := mux.Vars(r)["id"]
	var req struct {
		Digit string `json:"digit"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Digit == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "digit is required"})
		return
	}
	if err := s.callManager.SendDTMF(callID, req.Digit); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "digit sent"})
}

func (s *Server) AnswerHandler(w http.ResponseWriter, r *http.Request) {
	callID := mux.Vars(r)["id"]
	if err := s.callManager.AnswerCall(callID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "call answered"})
}

func (s *Server) HangupHandler(w http.ResponseWriter, r *http.Request) {
	callID := mux.Vars(r)["id"]
	if err := s.callManager.HangupCall(callID); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "call hung up"})
}

func (s *Server) EventsStreamHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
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
			payload, _ := json.Marshal(event)
			fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// CreateRealCallHandler originates a real outbound call through Asterisk
func (s *Server) CreateRealCallHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		From string `json:"from"`
		To   string `json:"to"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "invalid request"})
		return
	}

	if req.From == "" {
		req.From = "web-ui"
	}
	if req.To == "" {
		req.To = "300"
	}

	callID, err := s.callManager.OriginateCall(req.From, req.To)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": err.Error()})
		return
	}

	writeJSON(w, http.StatusAccepted, map[string]interface{}{
		"message": "real call initiated",
		"call_id": callID,
	})
}
