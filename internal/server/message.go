package server

import (
	"fmt"
	"time"
)

// Message represents a single message in a chat room. It could be either a
// real user message or a server system notification.
type Message struct {
	message   string    // the raw text message.
	timeStamp time.Time // wall-clock time when the message was created.
	roomName  string    // name of the room the message sender belongs to.

	Sender     string // The sender of the message; nil for System nottifications.
	FromSystem bool
}

func NewMessage(text string, sender string, roomName string) *Message {
	return &Message{
		message:   text,
		timeStamp: time.Now(),
		roomName:  roomName,
		Sender:    sender,
	}
}

func NewSystemMessage(text string, sender string, roomName string) *Message {
	return &Message{
		message:    text,
		timeStamp:  time.Now(),
		roomName:   roomName,
		Sender:     sender,
		FromSystem: true,
	}
}

// ChatFormat returns the message as a string formatted for the chat room.
//
// User message format: `[YYYY-MM-DD HH:MM:SS][sender.name]: text`
//
// As system messages don't have a Sender, the sender part is replaced with
// the string "System."
// System notifications: `[YYYY-MM-DD HH:MM:SS][System]: text`
func (m *Message) ChatFormat() string {
	return m.stringify(false)
}

// LogFormat returns the message as a string formatted for logging.
//
// User message format:		`[YYYY-MM-DD HH:MM:SS][sender.name][roomName]: text`
// System notifications:	`[YYYY-MM-DD HH:MM:SS][System][roomName]: text`
func (m *Message) LogFormat() string {
	return m.stringify(true)
}

// stringify returns message as a string.
func (m *Message) stringify(asLog bool) string {
	timeStr := m.timeStamp.Format("2006-01-02 15:04:05")
	sender := m.Sender

	if m.FromSystem {
		sender = "System"
	}

	if asLog {
		return fmt.Sprintf("[%s][%s][%s]: %s", timeStr, sender, m.roomName, m.message)
	}

	return fmt.Sprintf("[%s][%s]: %s", timeStr, sender, m.message)
}
