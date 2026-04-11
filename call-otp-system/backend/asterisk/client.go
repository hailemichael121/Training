package asterisk

import (
	"encoding/base64"
	"fmt"
	"log"
	"net/http"
	"sync"
	"telecom-engine/config"
	"time"

	"github.com/gorilla/websocket"
)

// CallHandler is an interface that defines callbacks for  events.
// Any type that implements these methods can receive call notifications.
// This is an example of the Observer pattern - the client notifies handlers of events.
type CallHandler interface {
	// onIncomingCall is called when a new SIP call arrives at Asterisk.
	// channelID is the unique identifier for the call channel in Asterisk.
	// from is the caller's phone number , to is the dialed number.
	onIncomingCall(channelID, from, to string)

	// onDTMF is called when a caller presses a key (DTMF tone) or when a DTMF digit is received during a call.

	OnDTMF(channelID, digit string)
}

// AsteriskClient manages the connection to Asterisk ARI.
// It handles both HTTP requests (for actions) and WebSocket (for real-time events).
type AsteriskClient struct {
	config    config.Config   // Application configuration
	http      *http.Client    // HTTP client for REST API calls
	wsConn    *websocket.Conn // WebSocket connection for real-time events
	callbacks CallHandler     // Handler for telephony events
	mu        sync.RWMutex    // Mutex for thread-safe WebSocket access
}

// newasteriskClient creates a new AsteriskClient instance  when an event occurs with the provided configuration and event Call handler.
// NewAsteriskClient creates a new Asterisk client instance.
// The handler parameter receives callbacks when telephony events occur.
func NewAsteriskClient(cfg config.Config, handler CallHandler) *AsteriskClient {
	return &AsteriskClient{
		config:    cfg,
		http:      &http.Client{Timeout: 10 * time.Second},
		callbacks: handler,
	}
}

// Connect establishes both HTTP and WebSocket connections to Asterisk ARI.
// It first tests the HTTP connection, then establishes the WebSocket.
func (c *AsteriskClient) Connect() error {
	log.Println("═══════════════════════════════════════════════════════")
	log.Println("🔌 INITIALIZING ASTERISK ARI CONNECTION")
	log.Println("═══════════════════════════════════════════════════════")
	log.Printf("📍 URL:      %s", a.config.AsteriskURL)
	log.Printf("👤 Username: %s", a.config.AsteriskUser)
	log.Printf("📱 App Name: %s", a.config.AsteriskApp)
	log.Println("───────────────────────────────────────────────────────")

	// Test HTTP connection first
	log.Println("🔍 Testing ARI HTTP connection...")
	if err := c.testHTTPConnection(); err != nil {
		log.Printf("❌ HTTP connection failed: %v", err)
		return fmt.Errorf("ARI HTTP connection failed: %w", err)
	}
	log.Println("✅ HTTP connection successful")
	log.Println("🔌 Establishing ARI WebSocket connection...")
	if err := c.connectWebSocket(); err != nil {
		log.Printf("❌ WebSocket connection failed: %v", err)
		return fmt.Errorf("ARI WebSocket connection failed: %w", err)
	}
	log.Println("✅ WebSocket connection established")
	log.Println("───────────────────────────────────────────────────────")
	log.Println("✅ ASTERISK ARI CONNECTION ESTABLISHED")
	log.Println("═══════════════════════════════════════════════════════")

	return nil
}

// test HTTP connection to ARI by making a simple GET request to the /asterisk/info endpoint.
func (c *AsteriskClient) testHTTPConnection() error {
	req, err := http.NewRequest("GET", c.config.AsteriskURL+"/applications", nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.config.AsteriskUser, c.config.AsteriskPassword)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	return nil
}

// connectWebSocket establishes a WebSocket connection for real-time events.
func (c *AsteriskClient) connectWebSocket() error {
	//convert http://  URL to ws:// URL for WebSocket connection
	wsURL := c.config.AsteriskURL
	wsURL = wsURL[:4] + "ws" + wsURL[4:] //remove http
	wsURL = "ws" + wsURL
	wsURL = wsURL + "/events"
	wsURL = fmt.Sprintf("%s?app=%s&subscribeAll=true",wsURL,c.config.AsteriskApp)

	//set up WebSocket dialer with basic auth
	header := http.Header{}
	auth :=  fmt.Sprintf("%s:%s", c.config.AsteriskUser, c.config.AsteriskPassword)
	header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(auth)))

	log.Printf("🔌 Connecting to WebSocket at %s", wsURL)

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, header)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.wsConn = conn
	c.mu.Unlock()

	// Start listening for events in a separate goroutine
	go c.listenForEvents()
	return nil
}

// Answer tells Asterisk to answer an incoming call on the specified channel.
// A channel represents a single call leg in Asterisk.
func (a *AsteriskClient) Answer(channelID string) error {
	log.Printf("   📞 Answering channel %s", channelID)
	return a.doRequest("POST", "/channels/"+channelID+"/answer", nil)
}
// Play tells Asterisk to play audio to the specified channel.
// The media parameter can be "sound:filename" or other supported formats.
func (a *AsteriskClient) Play(channelID, media string) error {
	log.Printf("   🎵 Playing media %s on channel %s", media, channelID)
		body := map[string]string{"media": media}
	return a.doRequest("POST", "/channels/"+channelID+"/play", body)
}

//hangup tells Asterisk to hang up the specified channel, ending the call.
func (a *AsteriskClient) Hangup(channelID string ) error {
	log.Printf("   📴 Hanging up channel %s", channelID)
	return a.doRequest("DELETE", "/channels/"+channelID, nil)
}

// doRequest is a helper method to make authenticated HTTP requests to ARI.
//handles json marshalling , authentication, and error checking for all API calls.
func (a *AsteriskClient) doRequest(method, path string, body interface{}) error {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = bytes.NewBuffer(jsonData)
	}
	
	req, err := http.NewRequest(method, a.config.AsteriskURL+path, reqBody)