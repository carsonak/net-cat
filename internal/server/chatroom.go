package server

import "strings"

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
	// this room. New clients receive it in full on join so they see the
	// back-log.
	history []string
	// done is used to ask the event loop to exit gracefully.
	// Using a channel (rather than a boolean + mutex) means the Run() method
	// can select on it alongside Register/Unregister/Broadcast without polling.
	done chan empty

	Register   chan *Client // Server sends a new *Client here.
	Unregister chan *Client // Client.drop() sends itself here before closing.
	Broadcast  chan Message // Client sends outgoing messages here.
}

// NewChatRoom allocates a ChatRoom with all channels initialised.
func NewChatRoom(name string, chanBufferSize int32, logger *Logger) *ChatRoom {
	if chanBufferSize < MaxBufferedClients {
		chanBufferSize = MaxBufferedClients
	}

	return &ChatRoom{
		name:     name,
		logger:   logger,
		chatters: make(map[*Client]empty),

		done:       make(chan empty),
		Register:   make(chan *Client, chanBufferSize),
		Unregister: make(chan *Client, chanBufferSize),
		Broadcast:  make(chan Message, MaxBufferedMessages),
	}
}

func (cr *ChatRoom) Name() string { return cr.name }

func (cr *ChatRoom) SetName(newName string) { cr.name = strings.TrimSpace(newName) }

// Run handles adding new users to the ChatRoom and broadcasting messages.
func (cr *ChatRoom) Run(s *Server) {
	panic("Not Implemented")

	// defer cr.terminate(s)

	// Loop indefinitely:
	// 	select on the 4 channels:
	// 	case <-cr.done:
	// 		if this unblocks then the ChatRoom must close immediately, break the
	//		loop.
	// 	case newClient := <-cr.Register:
	//  	1. Insert newClient into chatters.
	//  	2. Send every entry in history to newClient.Receive so they see the
	// 			backlog.
	//  	3. Send a "<name> has joined our chat..." notification to every chatter
	// 			except newClient.
	//	case toRemove := <-cr.Unregister:
	//  	1. Call dropClient(toRemove) if toRemove is in chatters.
	//  	2. Send a "<name> has left our chat..." notification to all remaining
	// 			chatters.
	// 	case msg := <-cr.Broadcast:
	//  	1. get the formatted message from msg.ChatFormat()
	//  	2. Append the formatted string to history.
	//  	3. If cr.logger != nil, send msg.LogFormat() to cr.logger.Logs.
	//  	4. Send the formatted string to every chatter except msg.Sender.
}

// dropClient removes a client from the chatters map and closes its Receive
// channel in one step.
func (cr *ChatRoom) dropClient(c *Client) {
	panic("Not Implemented")

	// Closing Receive is the signal that causes WriteMessages to return.
	// https://go.dev/tour/concurrency/4
}

// terminate runs after the event loop exits and ensures no goroutines are
// left blocked on a Receive channel.
func (cr *ChatRoom) terminate(s *Server) {
	panic("Not Implemented")

	//  1. Range over cr.chatters and close each chatter's Receive channel so
	//     their WriteMessages goroutines can exit cleanly.
	//  2. Set cr.chatters = nil (avoids stale references).
	//  3. Safely delete this room from s.chatRooms. Use mutexes.
}
