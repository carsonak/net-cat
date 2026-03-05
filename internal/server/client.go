package server

import (
	"bufio"
	"net"
)

// Client represents one connected TCP participant.
type Client struct {
	name   string    // Display name chosen by the client during handshake.
	room   *ChatRoom // The room this client is currently participating in.
	conn   net.Conn
	reader *bufio.Reader

	// Receive is written to by the ChatRoom and drained by WriteMessages.
	// The channel is buffered so the ChatRoom's event loop is not blocked on a
	// slow connection.
	// Since the ChatRoom is the sole sender on this channel, it should be the
	// one to close the channel.  https://go.dev/tour/concurrency/4
	Receive chan string
}

// NewClient allocates a Client for an already-connected socket.
func NewClient(conn net.Conn, room *ChatRoom, reader *bufio.Reader) *Client {
	return &Client{
		room:   room,
		conn:   conn,
		reader: reader,

		Receive: make(chan string, MaxBufferedMessages),
	}
}

// ReadMessages is the inbound half of a client's I/O pair.
// It runs in its own goroutine and owns the connection's read side.
func (c *Client) ReadMessages(s *Server) {
	panic("Not Implemented")

	//  defer c.drop(s)

	// Loop indefinitely:
	//  1. Read a line from c.reader.
	//  	• If the read returned an error break out of the loop.
	//		• Don't broadcast empty messages, including lines with only white-spaces.

	// BONUS
	//  2. Check if the first rune of text equals CommandPrefix.
	//     • If yes — strip the prefix, pass the remainder to handleCommand,
	//     then continue (commands are not broadcast as messages).

	// Otherwise, create a new Message and send it to c.room.Broadcast.
}

// BONUS
// handleCommand interprets an in-chat command (the CommandPrefix rune has
// already been stripped by ReadMessages).
//
// Commands:
// "name <newname>", lets a client change their display name at runtime.
// "join <roomName>", lets a client switch to a different room on the server.
// "chatters", lists all the chatters in the current ChatRoom.
// "rooms", lists all the ChatRooms available in the server.
//
//	Unknown commands are broadcasted as normal messages.
func (c *Client) handleCommand(cmd string) {
	panic("Not Implemented")
}

// WriteMessages is the outbound half of a client's I/O pair.
// It runs in its own goroutine and owns the connection's write side.
func (c *Client) WriteMessages() {
	panic("Not Implemented")

	// Range over the c.Receive channel.
	// Write each string to c.conn.
	// The loop breaks when the channel is closed by the ChatRoom.
}

// drop is called by ReadMessages when the it returns.
// It performs a three-step tear-down in the correct order.
func (c *Client) drop(s *Server) {
	panic("Not Implemented")

	//  1. Send c to c.room.Unregister so the ChatRoom event loop removes the
	//     client from its chatters map and closes c.Receive.
	//     https://go.dev/tour/concurrency/4
	//  2. Close c.conn to release the OS file descriptor.
	//  3. Decrement s.connsCount under s.connsMu so the slot becomes available:
	//        s.connsMu.Lock()
	//        s.connsCount--
	//        s.connsMu.Unlock()
}
