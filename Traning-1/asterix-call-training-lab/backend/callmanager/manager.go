package callmanager

import (
	"fmt"
	"log"
	"sort"
	"strings"
	"sync"
	"time"

	"asterix-call-training-lab/asterisk"
)

// Manager tracks live calls and publishes lifecycle updates for the frontend.
type Manager struct {
	asterisk    *asterisk.AsteriskClient
	calls       map[string]*ActiveCall
	callsByChan map[string]string
	subscribers map[chan CallEvent]struct{}
	mu          sync.RWMutex
}

func NewManager(asteriskClient *asterisk.AsteriskClient) *Manager {
	return &Manager{
		asterisk:    asteriskClient,
		calls:       make(map[string]*ActiveCall),
		callsByChan: make(map[string]string),
		subscribers: make(map[chan CallEvent]struct{}),
	}
}

func (m *Manager) SetAsteriskClient(client *asterisk.AsteriskClient) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.asterisk = client
}

func (m *Manager) OnIncomingCall(channelID, from, to string) {
	// Check if call already exists
	m.mu.RLock()
	_, exists := m.callsByChan[channelID]
	m.mu.RUnlock()

	if exists {
		log.Printf("Call already exists for channel %s", channelID)
		return
	}
	call := m.createCall(channelID, from, to, "asterisk")
	m.transitionCall(call.ID, "ringing", "incoming_call", "Incoming call received from Asterisk", map[string]interface{}{"channel_id": channelID})
}

func (m *Manager) OnDTMF(channelID, digit string) {
	m.mu.RLock()
	callID, ok := m.callsByChan[channelID]
	m.mu.RUnlock()
	if !ok {
		return
	}
	_ = m.SendDTMF(callID, digit)
}

func (m *Manager) StartSimulatedCall(from, to string) *ActiveCall {
	call := m.createCall(fmt.Sprintf("sim-%d", time.Now().UnixNano()), from, to, "simulation")
	m.transitionCall(call.ID, "ringing", "call_created", "Simulated incoming call created from the frontend", nil)
	return m.cloneCall(call)
}

func (m *Manager) AnswerCall(callID string) error {
	m.mu.Lock()
	call, ok := m.calls[callID]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("call not found")
	}

	// Skip if already answered
	if call.FlowStarted {
		m.mu.Unlock()
		return nil
	}
	if call.Closed {
		m.mu.Unlock()
		return fmt.Errorf("call already closed")
	}

	// Don't mark FlowStarted yet - we need to check if this is the right channel
	m.mu.Unlock()

	// Get the client
	client := m.getAsteriskClient()
	if client == nil {
		return fmt.Errorf("asterisk client not available")
	}

	// Check if this channel is actually in Stasis by trying a simple operation
	// If it fails with "Channel not in Stasis application", try to find the right channel
	if err := client.Answer(call.ChannelID); err != nil {
		// If it fails because not in Stasis, we need to find the paired channel
		if strings.Contains(err.Error(), "not in Stasis") {
			// Try to find the other half of the Local channel pair
			parts := strings.Split(call.ChannelID, ".")
			baseID := parts[0]

			// Look for the channel with ;2 or the other half
			m.mu.RLock()
			var correctChannelID string
			for chID, _ := range m.callsByChan {
				if strings.HasPrefix(chID, baseID) && chID != call.ChannelID {
					correctChannelID = chID
					break
				}
			}
			m.mu.RUnlock()

			if correctChannelID != "" {
				log.Printf("🔄 Found correct channel: %s (was using %s)", correctChannelID, call.ChannelID)
				// Update the call with the correct channel ID
				m.mu.Lock()
				call.ChannelID = correctChannelID
				m.callsByChan[correctChannelID] = call.ID
				delete(m.callsByChan, call.ChannelID)
				m.mu.Unlock()

				// Now answer the correct channel
				if err := client.Answer(correctChannelID); err != nil {
					m.transitionCall(call.ID, "error", "answer_failed", fmt.Sprintf("Failed to answer channel: %v", err), nil)
					return err
				}
			} else {
				m.transitionCall(call.ID, "error", "answer_failed", fmt.Sprintf("Failed to answer channel: %v", err), nil)
				return err
			}
		} else {
			m.transitionCall(call.ID, "error", "answer_failed", fmt.Sprintf("Failed to answer channel: %v", err), nil)
			return err
		}
	}

	m.mu.Lock()
	call.FlowStarted = true
	m.mu.Unlock()

	m.startFlow(call.ID)
	return nil
}

func (m *Manager) startFlow(callID string) {
	m.transitionCall(callID, "answered", "answer", "Call answered and media channel opened", nil)

	go func() {
		m.transitionCall(callID, "prompting", "play_prompt", "Welcome prompt is playing on the handset", map[string]interface{}{"media": "sound:hello-world"})
		if call := m.getCallPointer(callID); call != nil {
			if client := m.getAsteriskClient(); client != nil && call.Mode == "asterisk" {
				if err := client.Play(call.ChannelID, "sound:en/hello-world"); err != nil {
					m.transitionCall(callID, "error", "play_failed", fmt.Sprintf("Failed to play welcome message: %v", err), nil)
				}
			}
		}

		time.Sleep(2200 * time.Millisecond)
		m.transitionCall(callID, "waiting_input", "await_dtmf", "Waiting for DTMF input. Press 1, 2, or 9 on the phone.", map[string]interface{}{"timeout_seconds": 12})

		call := m.getCallPointer(callID)
		if call == nil {
			return
		}

		select {
		case digit := <-call.DTMFChan:
			m.handleDigit(callID, digit)
		case <-time.After(12 * time.Second):
			m.transitionCall(callID, "timeout", "dtmf_timeout", "No input received before timeout", nil)
			m.finishCall(callID, "ended", "hangup", "Call ended after timeout")
		case <-call.Done:
			return
		}
	}()
}

func (m *Manager) handleDigit(callID, digit string) {
	message := "Digit received and route selected"
	route := "invalid"
	state := "processing"

	switch digit {
	case "1":
		route = "sales"
		message = "Digit 1 routed the call to sales"
	case "2":
		route = "support"
		message = "Digit 2 routed the call to support"
	case "9":
		route = "operator"
		message = "Digit 9 escalated the call to an operator"
	default:
		state = "invalid_input"
		message = fmt.Sprintf("Digit %s is not mapped in the demo IVR", digit)
	}

	m.transitionCall(callID, state, "dtmf_received", message, map[string]interface{}{"route": route, "digit": digit})
	time.Sleep(1400 * time.Millisecond)
	m.finishCall(callID, "ended", "hangup", "Call completed and the line was released")
}

func (m *Manager) SendDTMF(callID, digit string) error {
	m.mu.RLock()
	call, ok := m.calls[callID]
	m.mu.RUnlock()
	if !ok {
		return fmt.Errorf("call not found")
	}

	select {
	case <-call.Done:
		return fmt.Errorf("call already closed")
	default:
	}

	m.appendEvent(call, call.State, "digit_pressed", fmt.Sprintf("Digit %s sent from handset", digit), digit, nil)

	select {
	case call.DTMFChan <- digit:
		return nil
	default:
		return fmt.Errorf("dtmf buffer full")
	}
}

func (m *Manager) HangupCall(callID string) error {
	call := m.getCallPointer(callID)
	if call == nil {
		return fmt.Errorf("call not found")
	}
	m.finishCall(callID, "ended", "hangup", "Handset hangup requested from the frontend")
	return nil
}

func (m *Manager) finishCall(callID, state, eventType, message string) {
	call := m.getCallPointer(callID)
	if call == nil {
		return
	}

	if client := m.getAsteriskClient(); client != nil && call.Mode == "asterisk" {
		if err := client.Hangup(call.ChannelID); err != nil {
			log.Printf("failed to hang up %s: %v", callID, err)
		}
	}

	m.transitionCall(callID, state, eventType, message, nil)
	m.closeCall(callID)
}

func (m *Manager) GetCall(callID string) (*ActiveCall, bool) {
	m.mu.RLock()
	call, ok := m.calls[callID]
	m.mu.RUnlock()
	if !ok {
		return nil, false
	}
	return m.cloneCall(call), true
}

func (m *Manager) ListCalls() []*ActiveCall {
	m.mu.RLock()
	calls := make([]*ActiveCall, 0, len(m.calls))
	for _, call := range m.calls {
		calls = append(calls, m.cloneCall(call))
	}
	m.mu.RUnlock()

	sort.Slice(calls, func(i, j int) bool {
		return calls[i].CreatedAt.After(calls[j].CreatedAt)
	})
	return calls
}

func (m *Manager) Health() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return map[string]interface{}{
		"active_calls": len(m.calls),
		"subscribers":  len(m.subscribers),
	}
}

func (m *Manager) Subscribe() (<-chan CallEvent, func()) {
	ch := make(chan CallEvent, 32)
	m.mu.Lock()
	m.subscribers[ch] = struct{}{}
	m.mu.Unlock()

	cancel := func() {
		m.mu.Lock()
		if _, ok := m.subscribers[ch]; ok {
			delete(m.subscribers, ch)
			close(ch)
		}
		m.mu.Unlock()
	}
	return ch, cancel
}

func (m *Manager) createCall(channelID, from, to, mode string) *ActiveCall {
	now := time.Now()
	call := &ActiveCall{
		ID:        fmt.Sprintf("call-%d", now.UnixNano()),
		ChannelID: channelID,
		From:      from,
		To:        to,
		State:     "created",
		CreatedAt: now,
		UpdatedAt: now,
		Mode:      mode,
		Events:    []CallEvent{},
		DTMFChan:  make(chan string, 8),
		Done:      make(chan struct{}),
	}

	m.mu.Lock()
	m.calls[call.ID] = call
	m.callsByChan[channelID] = call.ID
	m.mu.Unlock()
	return call
}

func (m *Manager) transitionCall(callID, state, eventType, message string, payload map[string]interface{}) {
	call := m.getCallPointer(callID)
	if call == nil {
		return
	}
	call.State = state
	call.UpdatedAt = time.Now()
	m.appendEvent(call, state, eventType, message, "", payload)
}

func (m *Manager) appendEvent(call *ActiveCall, state, eventType, message, digit string, payload map[string]interface{}) {
	event := CallEvent{
		ID:         fmt.Sprintf("evt-%d", time.Now().UnixNano()),
		CallID:     call.ID,
		Type:       eventType,
		Message:    message,
		Digit:      digit,
		OccurredAt: time.Now(),
		Payload:    payload,
	}

	m.mu.Lock()
	call.State = state
	call.UpdatedAt = event.OccurredAt
	if digit != "" {
		call.LastDigit = digit
	}
	call.Events = append(call.Events, event)
	subscribers := make([]chan CallEvent, 0, len(m.subscribers))
	for ch := range m.subscribers {
		subscribers = append(subscribers, ch)
	}
	m.mu.Unlock()

	for _, ch := range subscribers {
		select {
		case ch <- event:
		default:
		}
	}
}

func (m *Manager) closeCall(callID string) {
	m.mu.Lock()
	call, ok := m.calls[callID]
	if !ok {
		m.mu.Unlock()
		return
	}
	if !call.Closed {
		call.Closed = true
		close(call.Done)
	}
	delete(m.callsByChan, call.ChannelID)
	m.mu.Unlock()

	go func() {
		time.Sleep(20 * time.Second)
		m.mu.Lock()
		defer m.mu.Unlock()
		if existing, ok := m.calls[callID]; ok && existing.Closed {
			delete(m.calls, callID)
		}
	}()
}

func (m *Manager) getCallPointer(callID string) *ActiveCall {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.calls[callID]
}

func (m *Manager) getAsteriskClient() *asterisk.AsteriskClient {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.asterisk
}

func (m *Manager) cloneCall(call *ActiveCall) *ActiveCall {
	if call == nil {
		return nil
	}
	copyCall := *call
	copyCall.Events = append([]CallEvent(nil), call.Events...)
	copyCall.DTMFChan = nil
	copyCall.Done = nil
	return &copyCall
}

// OriginateCall creates a real outbound call through Asterisk
func (m *Manager) OriginateCall(from, to string) (string, error) {
	client := m.getAsteriskClient()
	if client == nil {
		return "", fmt.Errorf("asterisk client not available")
	}

	// DON'T create call record here - wait for StasisStart
	channelID, err := client.Originate(
		to,
		from,
		"stasis-context",
		"telecom-engine",
		"",
	)
	if err != nil {
		return "", err
	}

	// Return a temporary ID - the actual call will be created in OnIncomingCall
	return fmt.Sprintf("pending-%s", channelID), nil
}
