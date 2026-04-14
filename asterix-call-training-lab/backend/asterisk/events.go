package asterisk

import (
	"log"
	"time"

	"github.com/gorilla/websocket"
)

func (c *AsteriskClient) listenEvents() {
	log.Println("👂 WebSocket listener started - waiting for calls...")

	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	go func() {
		for range heartbeat.C {
			c.mu.RLock()
			conn := c.wsConn
			c.mu.RUnlock()

			if conn != nil {
				conn.WriteControl(websocket.PingMessage, []byte{}, time.Now().Add(5*time.Second))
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

			caller, _ := channel["caller"].(map[string]interface{})
			from, _ := caller["number"].(string)

			dialplan, _ := channel["dialplan"].(map[string]interface{})
			to, _ := dialplan["exten"].(string)

			log.Printf("📞 INCOMING CALL | Channel: %s | From: %s | To: %s", channelID, from, to)
			// ✅ This is correct - OnIncomingCall with capital O
			go c.callbacks.OnIncomingCall(channelID, from, to)

		case "ChannelDtmfReceived":
			channel := event["channel"].(map[string]interface{})
			channelID := channel["id"].(string)
			digit := event["digit"].(string)

			log.Printf("🔢 DTMF RECEIVED | Channel: %s | Digit: %s", channelID, digit)
			// ✅ This is correct - OnDTMF with capital O
			c.callbacks.OnDTMF(channelID, digit)

		case "ChannelDestroyed":
			channel := event["channel"].(map[string]interface{})
			channelID := channel["id"].(string)
			log.Printf("📴 Channel destroyed: %s", channelID)

		default:
			if eventType != "" && eventType != "DeviceStateChanged" {
				log.Printf("📡 Event: %s", eventType)
			}
		}
	}
}
