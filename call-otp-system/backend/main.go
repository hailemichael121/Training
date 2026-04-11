package main

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	_ "github.com/lib/pq"
)

// ============================================================================
// CONFIGURATION
// ============================================================================

type Config struct {
	Port             string
	DBHost           string
	DBPort           string
	DBName           string
	DBUser           string
	DBPassword       string
	AsteriskURL      string
	AsteriskUser     string
	AsteriskPassword string
	AsteriskApp      string
}

func loadConfig() Config {
	return Config{
		Port:             getEnv("PORT", "8080"),
		DBHost:           getEnv("DB_HOST", "localhost"),
		DBPort:           getEnv("DB_PORT", "5432"),
		DBName:           getEnv("DB_NAME", "call_otp_db"),
		DBUser:           getEnv("DB_USER", "postgres"),
		DBPassword:       getEnv("DB_PASSWORD", "1234567890"),
		AsteriskURL:      getEnv("ASTERISK_URL", "http://localhost:8089/ari"),
		AsteriskUser:     getEnv("ASTERISK_USER", "admin"),
		AsteriskPassword: getEnv("ASTERISK_PASSWORD", "asterisk123"),
		AsteriskApp:      getEnv("ASTERISK_APP", "telecom-engine"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

// ============================================================================
// ASTERISK ARI CLIENT
// ============================================================================

type AsteriskClient struct {
	config    Config
	http      *http.Client
	wsConn    *websocket.Conn
	callbacks CallHandler
	mu        sync.RWMutex
}

type CallHandler interface {
	OnIncomingCall(channelID, from, to string)
	OnDTMF(channelID, digit string)
}

func NewAsteriskClient(cfg Config, handler CallHandler) *AsteriskClient {
	return &AsteriskClient{
		config:    cfg,
		http:      &http.Client{Timeout: 10 * time.Second},
		callbacks: handler,
	}
}

func (a *AsteriskClient) Connect() error {
	log.Println("═══════════════════════════════════════════════════════")
	log.Println("🔌 INITIALIZING ASTERISK ARI CONNECTION")
	log.Println("═══════════════════════════════════════════════════════")
	log.Printf("📍 URL:      %s", a.config.AsteriskURL)
	log.Printf("👤 Username: %s", a.config.AsteriskUser)
	log.Printf("📱 App Name: %s", a.config.AsteriskApp)
	log.Println("───────────────────────────────────────────────────────")

	// Test HTTP connection
	log.Println("🔍 Testing ARI HTTP connection...")
	if err := a.testHTTPConnection(); err != nil {
		log.Printf("❌ HTTP connection failed: %v", err)
		return fmt.Errorf("ari http test failed: %w", err)
	}
	log.Println("✅ HTTP connection successful")

	// Connect WebSocket
	log.Println("🔍 Connecting to ARI WebSocket...")
	if err := a.connectWebSocket(); err != nil {
		log.Printf("❌ WebSocket connection failed: %v", err)
		return fmt.Errorf("ari websocket failed: %w", err)
	}
	log.Println("✅ WebSocket connected")

	log.Println("───────────────────────────────────────────────────────")
	log.Println("✅ ASTERISK ARI CONNECTION ESTABLISHED")
	log.Println("═══════════════════════════════════════════════════════")

	return nil
}

func (a *AsteriskClient) testHTTPConnection() error {
	req, err := http.NewRequest("GET", a.config.AsteriskURL+"/applications", nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(a.config.AsteriskUser, a.config.AsteriskPassword)

	resp, err := a.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}

	log.Printf("   Response: %s", resp.Status)
	return nil
}

func (a *AsteriskClient) connectWebSocket() error {
	wsURL := strings.Replace(a.config.AsteriskURL, "http", "ws", 1) + "/events"
	wsURL = fmt.Sprintf("%s?app=%s&subscribeAll=true", wsURL, a.config.AsteriskApp)

	header := http.Header{}
	auth := fmt.Sprintf("%s:%s", a.config.AsteriskUser, a.config.AsteriskPassword)
	header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(auth)))

	log.Printf("   WebSocket URL: %s", wsURL)

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, header)
	if err != nil {
		return err
	}

	a.mu.Lock()
	a.wsConn = conn
	a.mu.Unlock()

	go a.listenEvents()
	return nil
}

func (a *AsteriskClient) listenEvents() {
	log.Println("👂 WebSocket listener started - waiting for calls...")

	// Heartbeat to keep connection alive
	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	go func() {
		for range heartbeat.C {
			a.mu.RLock()
			conn := a.wsConn
			a.mu.RUnlock()

			if conn != nil {
				// Send ping to keep connection alive
				conn.WriteControl(websocket.PingMessage, []byte{}, time.Now().Add(5*time.Second))
			}
		}
	}()

	for {
		var event map[string]interface{}
		if err := a.wsConn.ReadJSON(&event); err != nil {
			log.Printf("⚠️ WebSocket read error: %v", err)
			log.Println("🔄 Attempting to reconnect in 5 seconds...")

			// Reconnect logic
			time.Sleep(5 * time.Second)
			if err := a.connectWebSocket(); err != nil {
				log.Printf("❌ Reconnection failed: %v", err)
				return
			}
			log.Println("✅ WebSocket reconnected")
			continue
		}

		eventType, _ := event["type"].(string)

		switch eventType {
		case "StasisStart":
			channel := event["channel"].(map[string]interface{})
			channelID := channel["id"].(string)

			caller, _ := channel["caller"].(map[string]interface{})
			from, _ := caller["number"].(string)

			dialplan, _ := channel["dialplan"].(map[string]interface{})
			to, _ := dialplan["exten"].(string)

			log.Printf("📞 INCOMING CALL | Channel: %s | From: %s | To: %s", channelID, from, to)
			go a.callbacks.OnIncomingCall(channelID, from, to)

		case "ChannelDtmfReceived":
			channel := event["channel"].(map[string]interface{})
			channelID := channel["id"].(string)
			digit := event["digit"].(string)

			log.Printf("🔢 DTMF RECEIVED | Channel: %s | Digit: %s", channelID, digit)
			a.callbacks.OnDTMF(channelID, digit)

		case "ChannelDestroyed":
			channel := event["channel"].(map[string]interface{})
			channelID := channel["id"].(string)
			log.Printf("📴 Channel destroyed: %s", channelID)

		default:
			// Log other events for debugging
			if eventType != "" && eventType != "DeviceStateChanged" {
				log.Printf("📡 Event: %s", eventType)
			}
		}
	}
}

func (a *AsteriskClient) Answer(channelID string) error {
	log.Printf("   📞 Answering channel %s", channelID)
	return a.doRequest("POST", "/channels/"+channelID+"/answer", nil)
}

func (a *AsteriskClient) Play(channelID, media string) error {
	log.Printf("   🔊 Playing %s on channel %s", media, channelID)
	body := map[string]string{"media": media}
	return a.doRequest("POST", "/channels/"+channelID+"/play", body)
}

func (a *AsteriskClient) Hangup(channelID string) error {
	log.Printf("   📴 Hanging up channel %s", channelID)
	return a.doRequest("DELETE", "/channels/"+channelID, nil)
}

func (a *AsteriskClient) doRequest(method, path string, body interface{}) error {
	var reqBody io.Reader
	if body != nil {
		jsonData, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, a.config.AsteriskURL+path, reqBody)
	if err != nil {
		return err
	}
	req.SetBasicAuth(a.config.AsteriskUser, a.config.AsteriskPassword)
	req.Header.Set("Content-Type", "application/json")

	resp, err := a.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// ============================================================================
// CALL MANAGER
// ============================================================================

type CallManager struct {
	asterisk *AsteriskClient
	calls    map[string]*ActiveCall
	mu       sync.RWMutex
}

type ActiveCall struct {
	ID        string
	ChannelID string
	From      string
	To        string
	State     string
	CreatedAt time.Time
	DTMFChan  chan string
}

func NewCallManager(asterisk *AsteriskClient) *CallManager {
	return &CallManager{
		asterisk: asterisk,
		calls:    make(map[string]*ActiveCall),
	}
}

func (cm *CallManager) OnIncomingCall(channelID, from, to string) {
	call := &ActiveCall{
		ID:        fmt.Sprintf("call-%d", time.Now().UnixNano()),
		ChannelID: channelID,
		From:      from,
		To:        to,
		State:     "ringing",
		CreatedAt: time.Now(),
		DTMFChan:  make(chan string, 10),
	}

	cm.mu.Lock()
	cm.calls[call.ID] = call
	cm.mu.Unlock()

	log.Printf("✅ Call created: ID=%s | Channel=%s", call.ID, channelID)

	// Answer the call
	if err := cm.asterisk.Answer(channelID); err != nil {
		log.Printf("❌ Failed to answer: %v", err)
		return
	}

	call.State = "answered"
	log.Printf("✅ Call answered: ID=%s", call.ID)

	// Execute simple IVR flow
	go cm.executeIVR(call)
}

func (cm *CallManager) OnDTMF(channelID, digit string) {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	for _, call := range cm.calls {
		if call.ChannelID == channelID {
			select {
			case call.DTMFChan <- digit:
				log.Printf("✅ DTMF delivered to call %s", call.ID)
			default:
				log.Printf("⚠️ DTMF buffer full for call %s", call.ID)
			}
			return
		}
	}
}

func (cm *CallManager) executeIVR(call *ActiveCall) {
	log.Printf("🎯 Starting IVR flow for call %s", call.ID)

	// Play welcome message
	log.Printf("   Playing welcome message...")
	cm.asterisk.Play(call.ChannelID, "sound:hello-world")
	time.Sleep(3 * time.Second)

	// Play prompt for DTMF
	log.Printf("   Playing prompt...")
	cm.asterisk.Play(call.ChannelID, "sound:demo-congrats")
	time.Sleep(2 * time.Second)

	// Wait for DTMF
	log.Printf("   Waiting for DTMF input (5 seconds)...")
	call.State = "waiting_input"

	select {
	case digit := <-call.DTMFChan:
		log.Printf("✅ Received digit: %s", digit)
		call.State = "processing"

	case <-time.After(5 * time.Second):
		log.Printf("⏰ DTMF timeout")
		call.State = "timeout"
	}

	// Hangup
	log.Printf("   Ending call...")
	cm.asterisk.Hangup(call.ChannelID)
	call.State = "ended"

	cm.mu.Lock()
	delete(cm.calls, call.ID)
	cm.mu.Unlock()

	log.Printf("✅ Call %s completed and cleaned up", call.ID)
}

func (cm *CallManager) GetStats() map[string]interface{} {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	activeCalls := make([]map[string]interface{}, 0)
	for _, call := range cm.calls {
		activeCalls = append(activeCalls, map[string]interface{}{
			"id":         call.ID,
			"channel_id": call.ChannelID,
			"from":       call.From,
			"to":         call.To,
			"state":      call.State,
			"created_at": call.CreatedAt,
		})
	}

	return map[string]interface{}{
		"total_calls": len(cm.calls),
		"calls":       activeCalls,
	}
}

// ============================================================================
// HTTP SERVER
// ============================================================================

type Server struct {
	config      Config
	db          *sql.DB
	asterisk    *AsteriskClient
	callManager *CallManager
}

func NewServer(cfg Config, db *sql.DB) *Server {
	return &Server{
		config: cfg,
		db:     db,
	}
}

func (s *Server) Start() error {
	// Initialize call manager first
	s.callManager = NewCallManager(nil)

	// Initialize Asterisk client with call manager as handler
	s.asterisk = NewAsteriskClient(s.config, s.callManager)

	// Update call manager with asterisk client
	s.callManager.asterisk = s.asterisk

	// Connect to Asterisk
	if err := s.asterisk.Connect(); err != nil {
		return fmt.Errorf("failed to connect to Asterisk: %w", err)
	}

	// Setup HTTP routes
	r := mux.NewRouter()
	r.Use(corsMiddleware)

	r.HandleFunc("/health", s.healthHandler)
	r.HandleFunc("/calls", s.listCallsHandler)
	r.HandleFunc("/system/info", s.systemInfoHandler)

	log.Printf("🚀 HTTP server starting on port %s", s.config.Port)
	log.Println("═══════════════════════════════════════════════════════")
	log.Println("✅ SYSTEM READY - Waiting for calls...")
	log.Println("═══════════════════════════════════════════════════════")

	return http.ListenAndServe(":"+s.config.Port, r)
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":   "healthy",
		"asterisk": "connected",
	})
}

func (s *Server) listCallsHandler(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(s.callManager.GetStats())
}

func (s *Server) systemInfoHandler(w http.ResponseWriter, r *http.Request) {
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

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// ============================================================================
// MAIN
// ============================================================================

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)

	log.Println("═══════════════════════════════════════════════════════")
	log.Println("🚀 TELECOM EXECUTION ENGINE STARTING")
	log.Println("═══════════════════════════════════════════════════════")

	cfg := loadConfig()

	log.Printf("📋 Configuration loaded:")
	log.Printf("   HTTP Port: %s", cfg.Port)
	log.Printf("   Asterisk: %s", cfg.AsteriskURL)
	log.Println("───────────────────────────────────────────────────────")

	// Connect to database (optional)
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Printf("⚠️ Database connection failed: %v (continuing without DB)", err)
	} else {
		defer db.Close()
		if err := db.Ping(); err != nil {
			log.Printf("⚠️ Database ping failed: %v (continuing without DB)", err)
		} else {
			log.Println("✅ Database connected")
		}
	}

	// Start server
	server := NewServer(cfg, db)
	if err := server.Start(); err != nil {
		log.Fatalf("❌ Server failed: %v", err)
	}
}
