package server

import (
	"net"
)

type Client struct {
	name string    // name of the client.
	room *ChatRoom // the room the client is participating in.
	conn *net.Conn

	Receive chan string // messages from the ChatRoom are received here.
}

func NewClient(conn net.Conn, room *ChatRoom) *Client {
	return &Client{
		room: room,
		conn: &conn,

		Receive: make(chan string, MaxBufferedMessages),
	}
}

// ReadMessages reads messages from the client connection and forwards them to
// the ChatRoom broadcast channel.
// This method should be run as a goroutine.
func (c *Client) ReadMessages(s *Server) {
	panic("Not Implemented")

	// defer c.drop()

	// use buffered reader for better performance

	// In a loop:
	// 1. Read messages from connection
	// 		Break on error to terminate connection
	// 2. Send messages to chat room broadcast channel
}

// WriteMessages reads messages from the client's receive channel and forwards
// them to the client's connection.
// This method should be run as a goroutine.
func (c *Client) WriteMessages() {
	panic("Not Implemented")

	// In a loop:
	// 1. Read messages from the client's receive channel
	// 2. Write messages to connection
}

// drop unregisters the client from the chat room and closes teh connection.
func (c *Client) drop(s *Server) {
	panic("Not Implemented")

	// Send client to chat room unregister channel

	// chat room should then close the receive channel
	// https://go.dev/tour/concurrency/4

	// close the client's connection

	// safely reduce the connection count of the server.
}
