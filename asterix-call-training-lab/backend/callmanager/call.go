package callmanager

import "time"

// ActiveCall represents a single active telephone call.
// It tracks the call's state, identifiers, and provides a channel for DTMF input.
type ActiveCall struct {
	ID        string    `json:"id"`         // Unique identifier for this call
	ChannelID string    `json:"channel_id"` // Asterisk channel identifier
	From      string    `json:"from"`       // Caller's phone number
	To        string    `json:"to"`         // Called number (extension)
	State     string    `json:"state"`      // Current state (ringing, answered, etc.)
	CreatedAt time.Time `json:"created_at"` // When the call was created

	// DTMFChan is used to send DTMF digits from the event listener to the IVR flow.
	DTMFChan chan string `json:"-"`
}
