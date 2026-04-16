package asterisk

import (
	"log"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

func (c *AsteriskClient) listenEvents() {
	log.Println("👂 WebSocket listener started - waiting for calls...")

	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	// Keepalive goroutine
	go func() {
		for range heartbeat.C {
			c.mu.RLock()
			conn := c.wsConn
			c.mu.RUnlock()

			if conn != nil {
				if err := conn.WriteControl(websocket.PingMessage, []byte{}, time.Now().Add(5*time.Second)); err != nil {
					log.Printf("⚠️ Failed to send ping: %v", err)
				}
			}
		}
	}()

	for {
		var event map[string]interface{}
		if err := c.wsConn.ReadJSON(&event); err != nil {
			log.Printf("⚠️ WebSocket read error: %v", err)
			log.Println("🔄 Attempting to reconnect in 5 seconds...")

			time.Sleep(5 * time.Second)
			if err := c.connectWebSocket(); err != nil {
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

			// 1. EXTRACT BASE ID (Deduplication)
			// Local channels look like 1234.56 and 1234.57.
			// We treat the integer part as the base to avoid double-processing the pair.
			parts := strings.Split(channelID, ".")
			baseID := parts[0]
			if strings.Contains(baseID, ";") {
				baseID = strings.Split(baseID, ";")[0]
			}

			c.mu.Lock()
			if _, exists := c.processedChannels[baseID]; exists {
				c.mu.Unlock()
				log.Printf("⏭️ SKIPPING duplicate leg for base ID: %s (Channel: %s)", baseID, channelID)
				continue
			}
			c.processedChannels[baseID] = true
			c.mu.Unlock()

			// 2. EXTRACT CALLER/CALLEE INFO
			dialplan, _ := channel["dialplan"].(map[string]interface{})
			to, _ := dialplan["exten"].(string)

			callerIDData, _ := channel["caller_id"].(map[string]interface{})
			from := ""
			if callerIDData != nil {
				from, _ = callerIDData["number"].(string)
			}

			// If ARI hasn't populated caller ID yet, check arguments (common in Originate)
			args, _ := event["args"].([]interface{})
			if (from == "" || from == "unknown") && len(parts) > 0 {
				// Sometimes the 'from' is passed in the Stasis app arguments
				if len(args) > 0 {
					from, _ = args[0].(string)
				}
			}

			if from == "" || from == "<unknown>" {
				from = "unknown"
			}

			log.Printf("📞 INCOMING CALL | Channel: %s | From: %s | To: %s", channelID, from, to)
			go c.callbacks.OnIncomingCall(channelID, from, to)

		case "ChannelCallerId":
			// Handle cases where the ID updates after the call starts
			channel := event["channel"].(map[string]interface{})
			channelID := channel["id"].(string)
			callerIDData, _ := channel["caller_id"].(map[string]interface{})
			newFrom, _ := callerIDData["number"].(string)

			log.Printf("👤 CALLER ID UPDATE | Channel: %s | New From: %s", channelID, newFrom)
			// You might want to add an 'OnUpdateCallerID' callback to your Manager if needed

		case "ChannelDtmfReceived":
			channel := event["channel"].(map[string]interface{})
			channelID := channel["id"].(string)
			digit := event["digit"].(string)

			log.Printf("🔢 DTMF RECEIVED | Channel: %s | Digit: %s", channelID, digit)
			c.callbacks.OnDTMF(channelID, digit)

		case "ChannelDestroyed":
			channel := event["channel"].(map[string]interface{})
			channelID := channel["id"].(string)

			// Cleanup the processed map so the next call can use similar sequence numbers
			parts := strings.Split(channelID, ".")
			baseID := parts[0]

			c.mu.Lock()
			delete(c.processedChannels, baseID)
			c.mu.Unlock()

			log.Printf("📴 Channel destroyed: %s", channelID)

		case "PlaybackStarted":
			log.Printf("🔊 Playback started on channel")
		case "PlaybackFinished":
			log.Printf("🔇 Playback finished")

		default:
			// Filter out noisy events
			ignored := map[string]bool{
				"DeviceStateChanged": true,
				"ChannelVarset":      true,
				"ChannelUpdate":      true,
				"Link":               true,
				"Unlink":             true,
			}
			if !ignored[eventType] && eventType != "" {
				log.Printf("📡 Event: %s", eventType)
			}
		}
	}
}
