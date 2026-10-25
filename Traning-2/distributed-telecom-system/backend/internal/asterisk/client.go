package asterisk

import (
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

	"telecom-system/backend/internal/config"

	"github.com/gorilla/websocket"
)

type CallHandler interface {
	OnIncomingCall(channelID, from, to string)
	OnDTMF(channelID, digit string)
	OnCallAnswered(channelID string)
	OnCallHungup(channelID string)
}

type Client struct {
	config     config.Config
	httpClient *http.Client
	wsConn     *websocket.Conn
	handler    CallHandler
	mu         sync.RWMutex
	connected  bool
}

func NewClient(cfg config.Config, handler CallHandler) *Client {
	return &Client{
		config:     cfg,
		httpClient: &http.Client{Timeout: 30 * time.Second},
		handler:    handler,
	}
}

func (c *Client) Connect() error {
	log.Println("🔌 Connecting to Asterisk ARI...")

	// Test HTTP connection
	if err := c.testHTTP(); err != nil {
		return fmt.Errorf("HTTP test failed: %w", err)
	}

	// Establish WebSocket
	if err := c.connectWebSocket(); err != nil {
		return fmt.Errorf("WebSocket failed: %w", err)
	}

	c.mu.Lock()
	c.connected = true
	c.mu.Unlock()

	log.Println("✅ Connected to Asterisk ARI")
	return nil
}

func (c *Client) Disconnect() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.wsConn != nil {
		c.wsConn.Close()
	}
	c.connected = false
	log.Println("🔌 Disconnected from Asterisk")
}

func (c *Client) testHTTP() error {
	req, _ := http.NewRequest("GET", c.config.AsteriskURL+"/applications", nil)
	req.SetBasicAuth(c.config.AsteriskUser, c.config.AsteriskPassword)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP status: %d", resp.StatusCode)
	}

	log.Printf("✅ ARI HTTP available at %s", c.config.AsteriskURL)
	return nil
}

func (c *Client) connectWebSocket() error {
	wsURL := strings.Replace(c.config.AsteriskURL, "http://", "ws://", 1)
	wsURL = strings.Replace(wsURL, "https://", "wss://", 1)
	wsURL = wsURL + "/events"
	wsURL = fmt.Sprintf("%s?app=%s&subscribeAll=true", wsURL, c.config.AsteriskApp)

	header := http.Header{}
	auth := fmt.Sprintf("%s:%s", c.config.AsteriskUser, c.config.AsteriskPassword)
	header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(auth)))

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, header)
	if err != nil {
		return err
	}

	c.wsConn = conn
	go c.listenEvents()

	return nil
}

func (c *Client) Answer(channelID string) error {
	log.Printf("📞 Answering channel: %s", channelID)
	return c.doRequest("POST", fmt.Sprintf("/channels/%s/answer", channelID), nil)
}

func (c *Client) Play(channelID, media string) error {
	log.Printf("🔊 Playing on %s: %s", channelID, media)
	body := map[string]string{"media": media}
	return c.doRequest("POST", fmt.Sprintf("/channels/%s/play", channelID), body)
}

func (c *Client) Hangup(channelID string) error {
	log.Printf("📴 Hanging up: %s", channelID)
	return c.doRequest("DELETE", fmt.Sprintf("/channels/%s", channelID), nil)
}

func (c *Client) SendDTMF(channelID, digit string) error {
	body := map[string]string{"dtmf": digit}
	return c.doRequest("POST", fmt.Sprintf("/channels/%s/DTMF", channelID), body)
}

func (c *Client) Originate(endpoint, extension, callerID string) (string, error) {
	body := map[string]interface{}{
		"endpoint":  endpoint,
		"extension": extension,
		"context":   "from-backend",
		"priority":  1,
		"callerId":  callerID,
		"timeout":   30,
		"app":       c.config.AsteriskApp,
	}

	var result struct {
		ID string `json:"id"`
	}

	if err := c.doRequestWithResponse("POST", "/channels", body, &result); err != nil {
		return "", err
	}

	log.Printf("📞 Originated call: %s (channel: %s)", endpoint, result.ID)
	return result.ID, nil
}

func (c *Client) doRequest(method, path string, body interface{}) error {
	return c.doRequestWithResponse(method, path, body, nil)
}

func (c *Client) doRequestWithResponse(method, path string, body interface{}, result interface{}) error {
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

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("ARI error %d: %s", resp.StatusCode, string(body))
	}

	if result != nil && resp.Body != nil {
		return json.NewDecoder(resp.Body).Decode(result)
	}

	return nil
}
