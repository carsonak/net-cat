package server

import (
	"errors"
	"fmt"
	"strings"
)

// empty is a zero-size sentinel type. It can be used as a value where it
// doesn't matter what the value is.
type empty struct{}

// ChatRoom is a hub for conversations.
// One goroutine runs the method Run() and all state changes go through
// its channels so no extra locking is needed for chatters or history.
type ChatRoom struct {
	name   string
	logger *Logger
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
	Unregister chan *Client  // Client.drop() sends itself here before closing.
	Broadcast  chan *Message // Client sends outgoing messages here.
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

func (cr *ChatRoom) Name() string { return cr.name }

func (cr *ChatRoom) SetName(newName string) { cr.name = strings.TrimSpace(newName) }

// Run listens to the register, unregister and broadcast channels continously
func (cr *ChatRoom) Run(s *Server) {
	defer cr.stop(s)

	for {
		select {
		case <- cr.done:
			return // Room should close immediately, break the loop.
		case newClient := <-cr.Register:
			// add client to the list of chatters
			cr.chatters[newClient] = empty{}
			// send history to the clients receive channel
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

			if !newMessage.FromSystem {
				// append message to history
				cr.history = append(cr.history, chatMessage)
				// send message to logs channel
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
	panic("Not Implemented")

	//  1. Range over cr.chatters and close each chatter's Receive channel so
	//     their WriteMessages goroutines can exit cleanly.
	//  2. Set cr.chatters = nil (avoids stale references).
	//  3. Safely delete this room from s.chatRooms. Use mutexes.
	s.roomsMu.Lock()
	defer s.roomsMu.Unlock()

	for client, _ := range cr.chatters {
		close(client.Receive)
	}

	cr.chatters = nil

	s.chatRooms[cr.name] = nil
}
