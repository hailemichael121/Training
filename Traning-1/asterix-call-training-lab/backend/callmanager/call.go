package callmanager

import "time"

// CallEvent captures a user-visible transition or action in a call lifecycle.
type CallEvent struct {
	ID         string                 `json:"id"`
	CallID     string                 `json:"call_id"`
	Type       string                 `json:"type"`
	Message    string                 `json:"message"`
	Digit      string                 `json:"digit,omitempty"`
	OccurredAt time.Time              `json:"occurred_at"`
	Payload    map[string]interface{} `json:"payload,omitempty"`
}

// ActiveCall represents a single active telephone call.
type ActiveCall struct {
	ID          string        `json:"id"`
	ChannelID   string        `json:"channel_id"`
	From        string        `json:"from"`
	To          string        `json:"to"`
	State       string        `json:"state"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	Mode        string        `json:"mode"`
	LastDigit   string        `json:"last_digit,omitempty"`
	Events      []CallEvent   `json:"events"`
	DTMFChan    chan string   `json:"-"`
	Done        chan struct{} `json:"-"`
	Closed      bool          `json:"-"`
	FlowStarted bool          `json:"-"`
}
