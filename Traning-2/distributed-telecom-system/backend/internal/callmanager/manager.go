package callmanager

import (
	"fmt"
	"log"
	"sort"
	"sync"
	"time"
)

type CallState string

const (
	StateCreated    CallState = "created"
	StateRinging    CallState = "ringing"
	StateAnswered   CallState = "answered"
	StatePromoting  CallState = "prompting"
	StateWaiting    CallState = "waiting_input"
	StateProcessing CallState = "processing"
	StateEnded      CallState = "ended"
	StateError      CallState = "error"
)

type Call struct {
	ID        string    `json:"id"`
	ChannelID string    `json:"channel_id"`
	From      string    `json:"from"`
	To        string    `json:"to"`
	State     CallState `json:"state"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	LastDigit string    `json:"last_digit,omitempty"`
	Events    []Event   `json:"events"`
	dtmfChan  chan string
	done      chan struct{}
	mu        sync.RWMutex
}

type Event struct {
	ID         string                 `json:"id"`
	CallID     string                 `json:"call_id"`
	Type       string                 `json:"type"`
	Message    string                 `json:"message"`
	Digit      string                 `json:"digit,omitempty"`
	OccurredAt time.Time              `json:"occurred_at"`
	Payload    map[string]interface{} `json:"payload,omitempty"`
}

type Manager struct {
	calls       map[string]*Call
	callsByChan map[string]string
	subscribers map[chan Event]struct{}
	asterisk    AsteriskClient
	mu          sync.RWMutex
}

type AsteriskClient interface {
	Answer(channelID string) error
	Play(channelID, media string) error
	Hangup(channelID string) error
	SendDTMF(channelID, digit string) error
}

func NewManager() *Manager {
	return &Manager{
		calls:       make(map[string]*Call),
		callsByChan: make(map[string]string),
		subscribers: make(map[chan Event]struct{}),
	}
}

func (m *Manager) SetAsteriskClient(client AsteriskClient) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.asterisk = client
}

func (m *Manager) OnIncomingCall(channelID, from, to string) {
	m.mu.RLock()
	_, exists := m.callsByChan[channelID]
	m.mu.RUnlock()

	if exists {
		return
	}

	call := m.createCall(channelID, from, to)
	m.transition(call, StateRinging, "incoming", "Incoming call received", nil)

	// Auto-answer for demo purposes
	go func() {
		time.Sleep(1 * time.Second)
		if err := m.AnswerCall(call.ID); err != nil {
			log.Printf("Auto-answer failed: %v", err)
		}
	}()
}

func (m *Manager) OnDTMF(channelID, digit string) {
	m.mu.RLock()
	callID, ok := m.callsByChan[channelID]
	m.mu.RUnlock()

	if !ok {
		return
	}

	m.SendDTMF(callID, digit)
}

func (m *Manager) OnCallHungup(channelID string) {
	m.mu.RLock()
	callID, ok := m.callsByChan[channelID]
	m.mu.RUnlock()

	if ok {
		m.endCall(callID, "remote_hangup", "Remote party hung up")
	}
}

func (m *Manager) AnswerCall(callID string) error {
	call := m.getCall(callID)
	if call == nil {
		return fmt.Errorf("call not found")
	}

	if call.State != StateRinging && call.State != StateCreated {
		return fmt.Errorf("call cannot be answered (state: %s)", call.State)
	}

	if m.asterisk != nil {
		if err := m.asterisk.Answer(call.ChannelID); err != nil {
			return fmt.Errorf("failed to answer: %w", err)
		}
	}

	m.transition(call, StateAnswered, "answer", "Call answered", nil)
	m.startIVRFlow(call)

	return nil
}

func (m *Manager) startIVRFlow(call *Call) {
	go func() {
		m.transition(call, StatePromoting, "play_welcome", "Playing welcome message", nil)

		if m.asterisk != nil {
			if err := m.asterisk.Play(call.ChannelID, "sound:en/welcome-to-telecom"); err != nil {
				log.Printf("Failed to play: %v", err)
				m.transition(call, StateError, "play_failed", "Failed to play audio", nil)
				return
			}
		}

		time.Sleep(2 * time.Second)

		m.transition(call, StateWaiting, "await_input", "Waiting for DTMF input", map[string]interface{}{
			"timeout": 10,
			"options": "1,2,3,9,0",
		})

		select {
		case digit := <-call.dtmfChan:
			m.handleDTMF(call, digit)
		case <-time.After(10 * time.Second):
			m.transition(call, StateEnded, "timeout", "No input received, ending call", nil)
			m.endCall(call.ID, "timeout", "Call ended due to inactivity")
		case <-call.done:
			return
		}
	}()
}

func (m *Manager) handleDTMF(call *Call, digit string) {
	m.transition(call, StateProcessing, "dtmf_received", fmt.Sprintf("Digit %s received", digit), map[string]interface{}{
		"digit": digit,
	})

	call.mu.Lock()
	call.LastDigit = digit
	call.mu.Unlock()

	var message, route string

	switch digit {
	case "1":
		route = "account"
		message = "Navigating to account services"
		m.transition(call, StateProcessing, "route_selected", message, map[string]interface{}{"route": route})

	case "2":
		route = "support"
		message = "Connecting to support"
		m.transition(call, StateProcessing, "route_selected", message, nil)

	case "3":
		route = "sales"
		message = "Connecting to sales"
		m.transition(call, StateProcessing, "route_selected", message, nil)

	case "9":
		route = "agent"
		message = "Transferring to agent"
		m.transition(call, StateProcessing, "transfer", message, nil)

	case "0":
		route = "repeat"
		message = "Repeating menu"
		m.transition(call, StateProcessing, "repeat", message, nil)
		m.startIVRFlow(call)
		return

	default:
		message = "Invalid option selected"
		m.transition(call, StateProcessing, "invalid", message, nil)
		time.Sleep(1 * time.Second)
		m.startIVRFlow(call)
		return
	}

	time.Sleep(2 * time.Second)
	m.endCall(call.ID, "completed", "Call completed successfully")
}

func (m *Manager) SendDTMF(callID, digit string) error {
	call := m.getCall(callID)
	if call == nil {
		return fmt.Errorf("call not found")
	}

	select {
	case call.dtmfChan <- digit:
		return nil
	case <-call.done:
		return fmt.Errorf("call already ended")
	default:
		return fmt.Errorf("DTMF buffer full")
	}
}

func (m *Manager) HangupCall(callID string) error {
	call := m.getCall(callID)
	if call == nil {
		return fmt.Errorf("call not found")
	}

	if m.asterisk != nil {
		if err := m.asterisk.Hangup(call.ChannelID); err != nil {
			log.Printf("Failed to hangup: %v", err)
		}
	}

	m.endCall(callID, "user_hangup", "User hung up")
	return nil
}

func (m *Manager) CreateCall(from, to string) (*Call, error) {
	call := m.createCall("sim-"+time.Now().Format("20060102150405"), from, to)
	m.transition(call, StateRinging, "call_created", "Call initiated", nil)
	return call, nil
}

func (m *Manager) GetCall(id string) (*Call, bool) {
	call := m.getCall(id)
	if call == nil {
		return nil, false
	}
	return m.copyCall(call), true
}

func (m *Manager) ListCalls() []*Call {
	m.mu.RLock()
	defer m.mu.RUnlock()

	calls := make([]*Call, 0, len(m.calls))
	for _, call := range m.calls {
		calls = append(calls, m.copyCall(call))
	}

	sort.Slice(calls, func(i, j int) bool {
		return calls[i].CreatedAt.After(calls[j].CreatedAt)
	})

	return calls
}

func (m *Manager) GetStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	active := 0
	for _, call := range m.calls {
		if call.State != StateEnded {
			active++
		}
	}

	return map[string]interface{}{
		"active_calls": active,
		"total_calls":  len(m.calls),
		"subscribers":  len(m.subscribers),
	}
}

func (m *Manager) Subscribe() (<-chan Event, func()) {
	ch := make(chan Event, 32)
	m.mu.Lock()
	m.subscribers[ch] = struct{}{}
	m.mu.Unlock()

	return ch, func() {
		m.mu.Lock()
		delete(m.subscribers, ch)
		close(ch)
		m.mu.Unlock()
	}
}

func (m *Manager) createCall(channelID, from, to string) *Call {
	now := time.Now()
	call := &Call{
		ID:        fmt.Sprintf("call-%d", now.UnixNano()),
		ChannelID: channelID,
		From:      from,
		To:        to,
		State:     StateCreated,
		CreatedAt: now,
		UpdatedAt: now,
		Events:    []Event{},
		dtmfChan:  make(chan string, 10),
		done:      make(chan struct{}),
	}

	m.mu.Lock()
	m.calls[call.ID] = call
	m.callsByChan[channelID] = call.ID
	m.mu.Unlock()

	return call
}

func (m *Manager) transition(call *Call, state CallState, eventType, message string, payload map[string]interface{}) {
	call.mu.Lock()
	call.State = state
	call.UpdatedAt = time.Now()
	call.mu.Unlock()

	m.appendEvent(call, eventType, message, "", payload)
}

func (m *Manager) appendEvent(call *Call, eventType, message, digit string, payload map[string]interface{}) {
	event := Event{
		ID:         fmt.Sprintf("evt-%d", time.Now().UnixNano()),
		CallID:     call.ID,
		Type:       eventType,
		Message:    message,
		Digit:      digit,
		OccurredAt: time.Now(),
		Payload:    payload,
	}

	call.mu.Lock()
	call.Events = append(call.Events, event)
	call.mu.Unlock()

	m.mu.RLock()
	subscribers := make([]chan Event, 0, len(m.subscribers))
	for ch := range m.subscribers {
		subscribers = append(subscribers, ch)
	}
	m.mu.RUnlock()

	for _, ch := range subscribers {
		select {
		case ch <- event:
		default:
		}
	}
}

func (m *Manager) endCall(callID, reason, message string) {
	call := m.getCall(callID)
	if call == nil {
		return
	}

	m.transition(call, StateEnded, reason, message, nil)

	call.mu.Lock()
	if !call.IsEnded() {
		close(call.done)
	}
	call.mu.Unlock()

	m.mu.Lock()
	delete(m.callsByChan, call.ChannelID)
	m.mu.Unlock()

	// Schedule cleanup
	go func() {
		time.Sleep(30 * time.Second)
		m.mu.Lock()
		delete(m.calls, callID)
		m.mu.Unlock()
	}()
}

func (m *Manager) getCall(id string) *Call {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.calls[id]
}

func (m *Manager) copyCall(call *Call) *Call {
	if call == nil {
		return nil
	}

	call.mu.RLock()
	defer call.mu.RUnlock()

	copy := &Call{
		ID:        call.ID,
		ChannelID: call.ChannelID,
		From:      call.From,
		To:        call.To,
		State:     call.State,
		CreatedAt: call.CreatedAt,
		UpdatedAt: call.UpdatedAt,
		LastDigit: call.LastDigit,
		Events:    make([]Event, len(call.Events)),
	}
	copyEvents(copy.Events, call.Events)
	return copy
}

func (call *Call) IsEnded() bool {
	select {
	case <-call.done:
		return true
	default:
		return false
	}
}

func copyEvents(dst, src []Event) {
	for i, e := range src {
		dst[i] = e
	}
}
