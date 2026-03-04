package server

import (
	"net"
)

type Client struct {
	name string
	room *ChatRoom
	conn *net.Conn

	Receive chan string
}

func NewClient(conn net.Conn, room *ChatRoom) *Client {
	return &Client{
		room:    room,
		conn:    &conn,
		Receive: make(chan string, 1<<16),
	}
}

func (c *Client) ReadMessages(s *Server) {
	panic("Not Implemented")

	// defer clean up
	// send client to chat room unregister
	// close the connection

	// Read messages from connection
	// reader := bufio.NewReader(c.conn)

	// Send messages to chat broadcast channel
}

func (c *Client) WriteMessages() {
	panic("Not Implemented")
	// Read messages from chat room broadcast channel
	// Write messages to connection
}
