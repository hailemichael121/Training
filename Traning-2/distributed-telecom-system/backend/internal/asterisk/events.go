package asterisk

import (
	"log"
	"strings"
	"sync"
	"time"
)

func (c *Client) listenEvents() {
	log.Println("👂 Listening for Asterisk events...")

	processed := make(map[string]bool)
	var mu sync.Mutex

	for {
		var event map[string]interface{}
		if err := c.wsConn.ReadJSON(&event); err != nil {
			log.Printf("⚠️ WebSocket error: %v", err)
			time.Sleep(5 * time.Second)
			if err := c.connectWebSocket(); err != nil {
				log.Printf("❌ Reconnect failed: %v", err)
				continue
			}
		}

		eventType, _ := event["type"].(string)

		switch eventType {
		case "StasisStart":
			channel := event["channel"].(map[string]interface{})
			channelID := channel["id"].(string)

			// Deduplicate local channel pairs
			parts := strings.Split(channelID, ".")
			baseID := parts[0]

			mu.Lock()
			if processed[baseID] {
				mu.Unlock()
				continue
			}
			processed[baseID] = true
			mu.Unlock()

			// Extract caller/callee info
			dialplan, _ := channel["dialplan"].(map[string]interface{})
			to, _ := dialplan["exten"].(string)

			callerIDData, _ := channel["caller_id"].(map[string]interface{})
			from := "unknown"
			if callerIDData != nil {
				from, _ = callerIDData["number"].(string)
			}

			// Check Stasis arguments for caller info
			if args, ok := event["args"].([]interface{}); ok && len(args) >= 2 {
				if args[0] != nil {
					from = args[0].(string)
				}
			}

			log.Printf("📞 INCOMING: %s -> %s (Channel: %s)", from, to, channelID)
			go c.handler.OnIncomingCall(channelID, from, to)

		case "ChannelDtmfReceived":
			channel := event["channel"].(map[string]interface{})
			channelID := channel["id"].(string)
			digit, _ := event["digit"].(string)

			log.Printf("🔢 DTMF: %s on channel %s", digit, channelID)
			go c.handler.OnDTMF(channelID, digit)

		case "StasisEnd":
			channel := event["channel"].(map[string]interface{})
			channelID := channel["id"].(string)

			log.Printf("📴 Stasis ended: %s", channelID)
			go c.handler.OnCallHungup(channelID)

			// Cleanup
			parts := strings.Split(channelID, ".")
			mu.Lock()
			delete(processed, parts[0])
			mu.Unlock()

		case "ChannelDestroyed":
			channel := event["channel"].(map[string]interface{})
			channelID := channel["id"].(string)
			log.Printf("💀 Channel destroyed: %s", channelID)

		default:
			// Filter noise
			ignored := map[string]bool{
				"DeviceStateChanged":    true,
				"ChannelVarset":         true,
				"ChannelUpdate":         true,
				"ApplicationMoveFailed": true,
			}
			if !ignored[eventType] && eventType != "" {
				log.Printf("📡 Event: %s", eventType)
			}
		}
	}
}
