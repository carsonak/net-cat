package server

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

// Client represents one connected TCP participant.
type Client struct {
	name    string    // Display name chosen by the client during handshake.
	room    *ChatRoom // The room this client is currently participating in.
	conn    net.Conn
	scanner *bufio.Scanner // Buffered message reader to reduce syscallserver.

	// Receive is written to by the ChatRoom and drained by WriteMessageserver.
	// As ChatRoom is the sole sender on this channel, it should be the one to
	// close the channel.  https://go.dev/tour/concurrency/4
	Receive chan string
}

// drop is called by ReadMessages when the it returns.
// It performs a three-step tear-down in the correct order.
func (c *Client) drop(server *Server) {
	// Chat room should close the Receive channel.
	// https://go.dev/tour/concurrency/4
	c.room.Unregister <- c

	address := c.conn.RemoteAddr()

	if err := c.conn.Close(); err != nil {
		log.Printf("Error while closing connection [%s->%v]: %v\n", address, c.name, err)
	}

	server.connsMu.Lock()
	server.connsCount--
	server.connsMu.Unlock()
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
//	Unknown commands should be broadcasted as normal messages to the ChatRoom.
func (c *Client) handleCommand(cmd string) {
	panic("Not Implemented")
}

// NewClient allocates a Client for an already-connected socket.
func NewClient(conn net.Conn, room *ChatRoom, scanner *bufio.Scanner) *Client {
	return &Client{
		room:    room,
		conn:    conn,
		scanner: scanner,

		// The channel is buffered so the ChatRoom's event loop is not blocked on a
		// slow connection.
		Receive: make(chan string, MaxBufferedMessages),
	}
}

// Name returns the client's name.
func (c *Client) Name() string { return c.name }

// SetName updates the client's name.
func (c *Client) SetName(newName string) { c.name = strings.TrimSpace(newName) }

func (c *Client) String() string { return fmt.Sprintf("[%s->%v]", c.name, c.conn.RemoteAddr) }

// ReadMessages is the inbound half of a client's I/O pair.
// It runs in its own goroutine and owns the connection's read side.
func (c *Client) ReadMessages(server *Server) {
	defer c.drop(server)

	for c.scanner.Scan() {
		text := strings.TrimSpace(c.scanner.Text())
		if len(text) < 1 {
			continue
		}

		// BONUS
		// Handle chat commands

		c.room.Broadcast <- *NewMessage(text, c, c.room.Name())
	}

	if err := c.scanner.Err(); err != io.EOF {
		log.Print("Error reading from connection", c, ":", err)
	}
}

// WriteMessages is the outbound half of a client's I/O pair.
// It runs in its own goroutine and owns the connection's write side.
func (c *Client) WriteMessages() {
	for message := range c.Receive {
		fmt.Fprintln(c.conn, message)
	}
}
