package server

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
)

// Client represents one connected TCP participant.
type Client struct {
	name    string    // Display name, should not be empty.
	room    *ChatRoom // The room this client is currently participating in.
	conn    net.Conn
	scanner *bufio.Scanner // Buffered message reader to reduce syscalls.

	// Receive is written to by the ChatRoom and drained by WriteMessages.
	// As ChatRoom is the sole sender on this channel, it should be the one to
	// close the channel.  https://go.dev/tour/concurrency/4
	Receive chan string
}

// NewClient allocates a Client for an already-connected socket.
func NewClient(conn net.Conn, name string, room *ChatRoom, scanner *bufio.Scanner) (*Client, error) {
	name = strings.TrimSpace(name)
	if len(name) < 1 {
		return nil, errors.New("Name cannot be empty")
	}

	if room == nil {
		return nil, errors.New("room cannot be nil")
	}

	if scanner == nil {
		return nil, errors.New("scanner cannot be nil")
	}

	return &Client{
		name:    name,
		room:    room,
		conn:    conn,
		scanner: scanner,

		// The channel is buffered so the ChatRoom's event loop is not blocked on a
		// slow connection.
		Receive: make(chan string, MaxBufferedMessages),
	}, nil
}

// Name returns the Client's name.
func (c *Client) Name() string { return c.name }

// SetName updates the Client's name.
func (c *Client) SetName(newName string) error {
	newName = strings.TrimSpace(newName)
	if len(newName) < 1 {
		return errors.New("Name cannot be empty")
	}

	c.name = newName
	return nil
}

// String implements the Stringer interface for Client.
func (c *Client) String() string { return fmt.Sprintf("[%s->%v]", c.name, c.conn.RemoteAddr()) }

// ReadMessages is the inbound half of a Client's I/O pair.
// It runs in its own goroutine and owns the connection's read side.
func (c *Client) ReadMessages(server *Server) {
	defer c.drop(server)

	for c.scanner.Scan() {
		text := c.scanner.Text()
		if strings.HasPrefix(text, "~") {
			cmd := strings.TrimSpace(text[1:])

			c.handleCommand(cmd, server)
			continue
		}

		c.room.Broadcast <- NewMessage(text, c, c.room.Name())
	}

	if err := c.scanner.Err(); err != nil && err != io.EOF {
		log.Println("Error reading from connection", c, ":", err)
	}
}

// WriteMessages is the outbound half of a client's I/O pair.
// It runs in its own goroutine and owns the connection's write side.
func (c *Client) WriteMessages() {
	// BONUS: Implement a non-blocking channel that discards older messages in
	// the queue if the channel fills up during unstable connection.

	for message := range c.Receive {
		if _, err := fmt.Fprintln(c.conn, message); err != nil {
			log.Println("Error writing to connection", c, ":", err)
		}
	}
}

// drop is called by ReadMessages when the it returns.
// It performs a three-step tear-down in the correct order.
func (c *Client) drop(server *Server) {
	// Chat room should close the Receive channel.
	// https://go.dev/tour/concurrency/4
	c.room.Unregister <- c

	if err := c.conn.Close(); err != nil {
		log.Printf("Error while closing connection %v: %v\n", c, err)
	} else {
		log.Println("Client has disconnected:", c)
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
func (c *Client) handleCommand(cmd string, s *Server) {
	fields := strings.Fields(cmd)

	if len(fields) == 0 {
		return
	}

	switch fields[0] {
	case "name":
		if len(fields) < 2 {
			message := NewSystemMessage("Usage: ~name <newname>", c, c.room.Name())
			c.Receive <- message.ChatFormat()
			return
		}

		newName := strings.TrimSpace(strings.Join(fields[1:], " "))
		oldName := c.Name()

		if err := c.SetName(newName); err != nil {
			message := NewSystemMessage("Invalid name: "+err.Error(), c, c.room.Name())
			c.Receive <- message.ChatFormat()
			return
		}
		// Tell the client who changed their name.
		message := NewSystemMessage(fmt.Sprintf("You are now known as %q", newName), c, c.room.Name())
		c.Receive <- message.ChatFormat()
		// Announce	 to everyone else in the room (but not the client itself).
		c.room.Broadcast <- NewSystemMessage(fmt.Sprintf("%q is now known as %q", oldName, newName), c, c.room.Name())

	case "join":
		if len(fields) != 2 {
			message := NewSystemMessage("Usage: ~join <roomName>", c, c.room.Name())
			c.Receive <- message.ChatFormat()
			return
		}

		newRoomName := strings.TrimSpace(fields[1])

		// Try to find existing room on a server , otherwise create a new one.
		target := s.GetChatRoom(newRoomName)

		if target == nil {
			var err error

			target, err = s.CreateChatRoom(newRoomName)
			if err != nil {
				message := NewSystemMessage(fmt.Sprintf("Error creating room %s: %v", newRoomName, err), c, c.room.Name())
				c.Receive <- message.ChatFormat()
				return
			}
		}

		if c.room.Name() == target.Name() {
			message := NewSystemMessage(fmt.Sprintf("You are already in room %q", target.Name()), c, c.room.Name())
			c.Receive <- message.ChatFormat()
			return
		}

		// Unregister from the current room and join the target room
		if c.room != nil {
			c.room.Unregister <- c
		}

		target.Register <- c
		c.room = target

		// Tell the client they have joined the new room.
		message := NewSystemMessage(fmt.Sprintf("You have joined room %q", target.Name()), c, c.room.Name())
		c.Receive <- message.ChatFormat()
		// notify the current room (or the client) that the user requested a join.
		c.room.Broadcast <- NewSystemMessage(fmt.Sprintf("%q wants to join room %q", c.Name(), newRoomName), c, c.room.Name())
		return

	case "chatters":
		chattersMap := c.room.chatters

		if len(chattersMap) == 0 {
			message := NewSystemMessage(fmt.Sprintf("No one is here %s", c.room.Name()), c, c.room.Name())
			c.Receive <- message.ChatFormat()
			return
		}
		// Convert map[*Client]struct{} to []string of client names for joining.
		names := make([]string, 0, len(chattersMap))

		for cl := range chattersMap {
			names = append(names, cl.Name())
		}
		message := NewSystemMessage(fmt.Sprintf("Chatters in room %q: %q", c.room.Name(), names), c, c.room.Name())
		c.Receive <- message.ChatFormat()
	case "rooms":
		chatRoomSlice := s.ListChatRooms()

		// Currently we don't have server access here to list real rooms; notify the client that the user requested a room list.
		message := NewSystemMessage(fmt.Sprintf("Rooms Available %v", chatRoomSlice), c, c.room.Name())
		c.Receive <- message.ChatFormat()

	case "Help", "commands":
		message := NewSystemMessage("Commands: ~name <newName>, ~join <roomName>, ~chatters, ~rooms, ~help", c, c.room.Name())
		c.Receive <- message.ChatFormat()

	default:
		c.room.Broadcast <- NewMessage(cmd, c, c.room.Name())
	}
}
