package server

import (
	"time"
)

// Message represents a single event in a chat room — either a real user
// message or a server system notification (join, leave, name change, etc.).
type Message struct {
	message   string    // raw text content
	timeStamp time.Time // wall-clock time when the message was created
	roomName  string    // name of the room the message sender belongs to

	Sender *Client // nil for system notifications
}

// ChatFormat returns the string delivered to each connected client.
//
// Format for user messages:
// `[YYYY-MM-DD HH:MM:SS][sender.name]: text`
//
// System notifications (sender == nil) have the `sender.name` part replaced
// with the text "System", for example:
// `[2006-01-02 15:04:05][System]: Alice has joined our chat...`
func (m *Message) ChatFormat() string {
	panic("Not Implemented")
}

// LogFormat returns the string written to the server log file.
//
// User message format:		`[YYYY-MM-DD HH:MM:SS][name][roomName]: text`
// System notifications:	`[YYYY-MM-DD HH:MM:SS][System][roomName]: text`
func (m *Message) LogFormat() string {
	panic("Not Implemented")
}
