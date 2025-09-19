package salesforce

import "fmt"

// Event is an interface for messages coming from the SSE stream.
// This allows us to pass either chat messages or errors over the same channel.
type Event interface {
	IsError() bool
	Message() string
}

// ChatMessage represents a standard text message from a non-user participant.
type ChatMessage struct {
	Text string
}

func (m ChatMessage) IsError() bool   { return false }
func (m ChatMessage) Message() string { return m.Text }

// ErrorMessage represents an error that occurred in the SSE stream.
type ErrorMessage struct {
	Err error
}

func (m ErrorMessage) IsError() bool   { return true }
func (m ErrorMessage) Message() string { return m.Err.Error() }

// Ensure the types implement the interface.
var _ Event = (*ChatMessage)(nil)
var _ Event = (*ErrorMessage)(nil)

// NewErrorEvent is a convenience function for creating error events.
func NewErrorEvent(text string, args ...interface{}) Event {
	return ErrorMessage{Err: fmt.Errorf(text, args...)}
}
