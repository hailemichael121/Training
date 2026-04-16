package asterisk

import (
	"asterix-call-training-lab/config"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// CallHandler interface defines callbacks for telephony events
type CallHandler interface {
	OnIncomingCall(channelID, from, to string)
	OnDTMF(channelID, digit string)
}

// AsteriskClient manages the connection to Asterisk ARI
type AsteriskClient struct {
	config            config.Config
	http              *http.Client
	wsConn            *websocket.Conn
	callbacks         CallHandler
	mu                sync.RWMutex
	processedChannels map[string]bool
}

func NewAsteriskClient(cfg config.Config, handler CallHandler) *AsteriskClient {
	return &AsteriskClient{
		config:            cfg,
		http:              &http.Client{Timeout: 10 * time.Second},
		callbacks:         handler,
		processedChannels: make(map[string]bool),
	}
}

func (c *AsteriskClient) Connect() error {
	log.Println("═══════════════════════════════════════════════════════")
	log.Println("🔌 INITIALIZING ASTERISK ARI CONNECTION")
	log.Println("═══════════════════════════════════════════════════════")
	log.Printf("📍 URL:      %s", c.config.AsteriskURL)
	log.Printf("👤 Username: %s", c.config.AsteriskUser)
	log.Printf("📱 App Name: %s", c.config.AsteriskApp)
	log.Println("───────────────────────────────────────────────────────")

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

	body, _ := io.ReadAll(resp.Body)
	log.Printf("   Response: %s", resp.Status)

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d: %s", resp.StatusCode, string(body))
	}
	return nil
}

func (c *AsteriskClient) connectWebSocket() error {
	// Example: http://localhost:8089/ari -> ws://localhost:8089/ari/events
	wsURL := strings.Replace(c.config.AsteriskURL, "http://", "ws://", 1)
	wsURL = strings.Replace(wsURL, "https://", "wss://", 1)
	wsURL = wsURL + "/events"
	wsURL = fmt.Sprintf("%s?app=%s&subscribeAll=true", wsURL, c.config.AsteriskApp)

	header := http.Header{}
	auth := fmt.Sprintf("%s:%s", c.config.AsteriskUser, c.config.AsteriskPassword)
	header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(auth)))

	log.Printf("   WebSocket URL: %s", wsURL)

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, header)
	if err != nil {
		return err
	}

	c.mu.Lock()
	c.wsConn = conn
	c.mu.Unlock()

	go c.listenEvents()
	return nil
}

func (c *AsteriskClient) Answer(channelID string) error {
	if c == nil {
		return fmt.Errorf("asterisk client is nil")
	}
	log.Printf("   📞 Answering channel %s", channelID)

	// First answer the channel
	if err := c.doRequest("POST", "/channels/"+channelID+"/answer", nil); err != nil {
		return err
	}

	// Then ensure RTP is set up by sending a dummy media operation
	// This forces Asterisk to establish media paths
	time.Sleep(100 * time.Millisecond)

	return nil
}

func (c *AsteriskClient) Play(channelID, media string) error {
	if c == nil {
		return fmt.Errorf("asterisk client is nil")
	}
	log.Printf("   🔊 Playing %s on channel %s", media, channelID)
	body := map[string]string{"media": media}
	return c.doRequest("POST", "/channels/"+channelID+"/play", body)
}

func (c *AsteriskClient) Hangup(channelID string) error {
	if c == nil {
		return fmt.Errorf("asterisk client is nil")
	}
	log.Printf("   📴 Hanging up channel %s", channelID)
	return c.doRequest("DELETE", "/channels/"+channelID, nil)
}

func (c *AsteriskClient) doRequest(method, path string, body interface{}) error {
	if c == nil {
		return fmt.Errorf("asterisk client is nil")
	}
	if c.http == nil {
		return fmt.Errorf("asterisk http client is nil")
	}

	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, c.config.AsteriskURL+path, reqBody)
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.config.AsteriskUser, c.config.AsteriskPassword)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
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

func (c *AsteriskClient) Originate(to, callerID, context, app, appArgs string) (string, error) {

	endpoint := fmt.Sprintf("Local/%s@%s", to, context)

	body := map[string]interface{}{
		"endpoint": endpoint,
		"app":      app,
		"callerId": callerID,
		"timeout":  30,
		"variables": map[string]string{
			"CALLERID(num)":  callerID,
			"CALLERID(name)": callerID,
		},
	}

	log.Printf("📞 Originating call: %s -> %s via Stasis app '%s'", callerID, to, app)
	log.Printf("   Endpoint: %s", endpoint)

	resp, err := c.doRequestWithResponse("POST", "/channels", body)
	if err != nil {
		log.Printf("❌ Originate failed: %v", err)
		return "", err
	}

	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", err
	}

	log.Printf("✅ Channel created: %s", result.ID)
	return result.ID, nil
}

func (c *AsteriskClient) originateAlternative(to, callerID string) (string, error) {
	// Alternative: Use the "channel originate" AMI-style via ARI
	body := map[string]interface{}{
		"endpoint":  fmt.Sprintf("PJSIP/%s", to),
		"extension": to,
		"context":   "stasis-context",
		"priority":  1,
		"callerId":  callerID,
		"timeout":   30,
	}

	resp, err := c.doRequestWithResponse("POST", "/channels", body)
	if err != nil {
		return "", err
	}

	var result struct {
		ID string `json:"id"`
	}
	json.Unmarshal(resp, &result)
	return result.ID, nil
}

// doRequestWithResponse is like doRequest but returns the response body
func (c *AsteriskClient) doRequestWithResponse(method, path string, body interface{}) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, c.config.AsteriskURL+path, reqBody)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(c.config.AsteriskUser, c.config.AsteriskPassword)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("status %d: %s", resp.StatusCode, string(respBody))
	}

	return respBody, nil
}
