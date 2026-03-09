package server

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

// empty is a zero-size sentinel type. It can be used as a value where it
// doesn't matter what the value is.
type empty struct{}

// ChatRoom is a hub for conversations.
// One goroutine runs the method Run() and all state changes go through
type ChatRoom struct {
	name   string
	logger *Logger
	mu     sync.Mutex
	// chatters holds every client currently in this room.
	chatters map[*Client]empty
	// history is a flat slice of every ChatFormat()-ted message ever sent to
	// this room.
	history []string
	// done is used to ask the event loop to exit gracefully.
	// Using a channel (rather than a boolean + mutex) means the Run() method
	// can select on it alongside Register/Unregister/Broadcast without polling.
	done chan empty

	Register   chan *Client  // Server sends a new *Client here.
	Unregister chan *Client  // Clients to be dropped are sent here first.
	Broadcast  chan *Message // Clients send their outgoing messages here.
}

// NewChatRoom allocates a ChatRoom with all channels initialised.
func NewChatRoom(name string, chanBufferSize int32, logger *Logger) (*ChatRoom, error) {
	name = strings.TrimSpace(name)
	if len(name) < 1 {
		return nil, errors.New("name cannot be empty")
	}

	if logger == nil {
		return nil, errors.New("Logger cannot be nil")
	}

	if chanBufferSize < MaxBufferedClients {
		chanBufferSize = MaxBufferedClients
	}

	return &ChatRoom{
		name:     name,
		logger:   logger,
		chatters: make(map[*Client]empty),
		done:     make(chan empty),

		Register:   make(chan *Client, chanBufferSize),
		Unregister: make(chan *Client, chanBufferSize),
		Broadcast:  make(chan *Message, MaxBufferedMessages),
	}, nil
}

// Name returns the name of the ChatRoom.
func (cr *ChatRoom) Name() string { return cr.name }

// SetName updates the ChatRoom's name.
func (cr *ChatRoom) SetName(newName string) { cr.name = strings.TrimSpace(newName) }

// Run listens to the register, unregister and broadcast channels continuously.
func (cr *ChatRoom) Run(s *Server) {
	defer cr.stop(s)

	for {
		select {
		case <-cr.done:
			return // Room should close immediately, exit the loop.
		case newClient := <-cr.Register:
			cr.chatters[newClient] = empty{}
			for _, msg := range cr.history {
				newClient.Receive <- msg
			}

			// broadcast client has joined
			joinMsg := fmt.Sprintf("%s has joined our chat", newClient.Name())
			cr.Broadcast <- NewSystemMessage(joinMsg, newClient.Name(), cr.name)
		case toRemove := <-cr.Unregister:
			if _, exists := cr.chatters[toRemove]; !exists {
				continue
			}

			cr.dropClient(toRemove)
		case newMessage := <-cr.Broadcast:
			// ignore empty messsages
			if strings.TrimSpace(newMessage.message) == "" {
				continue
			}

			chatMessage := newMessage.ChatFormat()

			if !newMessage.IsNotification {
				cr.history = append(cr.history, chatMessage)
				cr.logger.Logs <- newMessage.LogFormat()
			}

			// broadcast message to everyone else except sender
			for client := range cr.chatters {
				if client.Name() != newMessage.Sender {
					client.Receive <- chatMessage
				}
			}
		}
	}
}

// dropClient removes a client from the chatters map and closes its Receive
// channel in one step.
func (cr *ChatRoom) dropClient(toDrop *Client) {
	delete(cr.chatters, toDrop)
	// Closing Receive is the signal that causes WriteMessages to return.
	// https://go.dev/tour/concurrency/4
	close(toDrop.Receive)
	leaveMsg := fmt.Sprintf("%s has left our chat", toDrop.name)
	cr.Broadcast <- NewSystemMessage(leaveMsg, toDrop.Name(), cr.name)
}

// stop runs after the event loop exits and ensures no goroutines are
// left blocked on a Receive channel.
func (cr *ChatRoom) stop(s *Server) {
	for client := range cr.chatters {
		close(client.Receive)
	}

	cr.chatters = nil
	s.roomsMu.Lock()
	delete(s.chatRooms, cr.name)
	s.roomsMu.Unlock()
}

func (r *ChatRoom) AnnounceExcept(except *Client, text string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for cl := range r.chatters {
		if cl == except {
			continue
		}
		// non-blocking send to avoid blocking the room loop if a client is slow
		select {
		case cl.Receive <- text:
		default:
			// drop if client's buffer is full
		}
	}
}
