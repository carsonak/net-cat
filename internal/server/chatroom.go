package server

type empty struct{}

type ChatRoom struct {
	name     string            // name of the current ChatRoom.
	chatters map[*Client]empty // map of clients in the ChatRoom for fast lookup times.
	history  []string          // list of past messages sent to the ChatRoom.
	logger   *Logger

	Register   chan *Client // the server sends clients who want to join the room here.
	Unregister chan *Client // clients to be removed from the chatroom are sent here.
	Broadcast  chan Message // all clients send their messages to this channel.
}

func NewChatRoom(name string, maxConnections int32, logger *Logger) *ChatRoom {
	return &ChatRoom{
		name:   name,
		logger: logger,

		Register:   make(chan *Client, maxConnections),
		Unregister: make(chan *Client, maxConnections),
		Broadcast:  make(chan Message, MaxBufferedMessages),
	}
}

// Run listens to the register, unregister and broadcast channels of the
func (cr *ChatRoom) Run(s *Server) {
	defer cr.terminate(s)

	select {
	case newClient := <-cr.Register:
		_ = newClient
		// send new client the welcome message and prompt for name
		// update newClient with their name
		// add client to the list of chatters
		// send history to the clients receive channel
		// broadcast client has joined
	case toRemove := <-cr.Unregister:
		_ = toRemove
		// drop client from the chat room
		// broadcast client has left the chat room
	case newMessage := <-cr.Broadcast:
		_ = newMessage
		// append message to history
		// send message to logs channel
		// broadcast message to everyone else except sender
	}
}

// DropClient
func (cr *ChatRoom) dropClient(client *Client) {
	panic("Not Implemented")

	// delete client from chatters list
	// close close the client's receive channel
	// https://go.dev/tour/concurrency/4
}

func (cr *ChatRoom) stop(s *Server) {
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
