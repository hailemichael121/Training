package callmanager

import (
	"fmt"
	"log"
	"sync"
	"time"

	"asterix-call-training-lab/asterisk"
)

// Manager tracks and manages all active telephone calls and executes IVR (Interactive Voice Response) flows.
// - Maps are used for O(1) lookup of calls by ID
// - Mutexes (sync.RWMutex) protect shared data from concurrent access
// - Goroutines allow multiple calls to be processed simultaneously
// It implements the asterisk.CallHandler interface to receive events.
type Manager struct {
	asterisk *asterisk.AsteriskClient // Reference to the Asterisk client for call control
	calls    map[string]*ActiveCall   // Map of call ID -> ActiveCall
	mu       sync.RWMutex             // Read-write mutex for thread-safe access
}

// NewManager creates a new call manager instance.
func NewManager(asteriskClient *asterisk.AsteriskClient) *Manager {
	return &Manager{
		asterisk: asteriskClient,
		calls:    make(map[string]*ActiveCall),
	}
}

// OnIncomingCall is called by the Asterisk client when a new call arrives.
// It creates an ActiveCall record, answers the call, and starts the IVR flow.
func (m *Manager) OnIncomingCall(channelID, from, to string) {
	// Create a new call record
	call := &ActiveCall{
		ID:        fmt.Sprintf("call-%d", time.Now().UnixNano()),
		ChannelID: channelID,
		From:      from,
		To:        to,
		State:     "ringing",
		CreatedAt: time.Now(),
		DTMFChan:  make(chan string, 10), // Buffered channel for DTMF digits
	}

	// Store the call in our map (thread-safe)
	m.mu.Lock()
	m.calls[call.ID] = call
	m.mu.Unlock()

	log.Printf("✅ Call created: ID=%s | Channel=%s", call.ID, channelID)

	// Answer the call via Asterisk ARI
	if err := m.asterisk.Answer(channelID); err != nil {
		log.Printf("❌ Failed to answer: %v", err)
		return
	}

	call.State = "answered"
	log.Printf("✅ Call answered: ID=%s", call.ID)

	// Execute the IVR flow in a new goroutine
	// This allows multiple calls to be processed concurrently
	go m.executeIVR(call)
}

// OnDTMF is called when a DTMF digit is received from Asterisk.
// It routes the digit to the appropriate call's DTMF channel.
func (m *Manager) OnDTMF(channelID, digit string) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Find the call associated with this channel
	for _, call := range m.calls {
		if call.ChannelID == channelID {
			// Send the digit to the call's DTMF channel
			// The select with default prevents blocking if the channel is full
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

// executeIVR runs the Interactive Voice Response flow for a call.
// This is where you define what happens during the call: playing prompts,
// waiting for input, routing based on digits, etc.
func (m *Manager) executeIVR(call *ActiveCall) {
	log.Printf("🎯 Starting IVR flow for call %s", call.ID)

	// Step 1: Play welcome message
	log.Printf("   Playing welcome message...")
	m.asterisk.Play(call.ChannelID, "sound:hello-world")
	time.Sleep(3 * time.Second)

	// Step 2: Play prompt asking for input
	log.Printf("   Playing prompt...")
	m.asterisk.Play(call.ChannelID, "sound:demo-congrats")
	time.Sleep(2 * time.Second)

	// Step 3: Wait for caller to press a key
	log.Printf("   Waiting for DTMF input (5 seconds)...")
	call.State = "waiting_input"

	// select statement waits for multiple channel operations
	select {
	case digit := <-call.DTMFChan:
		log.Printf("✅ Received digit: %s", digit)
		call.State = "processing"
		// Here you would normally route based on the digit pressed

	case <-time.After(5 * time.Second):
		log.Printf("⏰ DTMF timeout")
		call.State = "timeout"
	}

	// Step 4: End the call
	log.Printf("   Ending call...")
	m.asterisk.Hangup(call.ChannelID)
	call.State = "ended"

	// Clean up - remove call from our map
	m.mu.Lock()
	delete(m.calls, call.ID)
	m.mu.Unlock()

	log.Printf("✅ Call %s completed and cleaned up", call.ID)
}

// GetStats returns statistics about all active calls.
// This is used by the HTTP API to show current call status.
func (m *Manager) GetStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	activeCalls := make([]map[string]interface{}, 0, len(m.calls))
	for _, call := range m.calls {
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
		"total_calls": len(m.calls),
		"calls":       activeCalls,
	}
}
