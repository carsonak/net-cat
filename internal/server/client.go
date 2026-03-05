package server

import (
	"bufio"
	"log"
	"net"
	"strings"
)

type Client struct {
	name   string    // name of the client.
	room   *ChatRoom // the room the client is participating in.
	conn   net.Conn
	Reader *bufio.Reader
	Writer *bufio.Writer

	Receive chan string // messages from the ChatRoom are received here.
}

func NewClient(conn net.Conn, room *ChatRoom, reader *bufio.Reader, writer *bufio.Writer) *Client {
	return &Client{
		room:   room,
		conn:   conn,
		Writer: writer,
		Reader: reader,

		Receive: make(chan string, MaxBufferedMessages),
	}
}

// ReadMessages reads messages from the client connection and forwards them to
// the ChatRoom broadcast channel.
// This method should be run as a goroutine.
func (c *Client) ReadMessages(s *Server) {
	defer c.drop(s)

	for {
		msg, err := c.Reader.ReadString('\n')
		if err != nil {
			// stop on any read error (including EOF)
			return
		}

		// strip trailing newline(s)
		msg = strings.TrimRight(msg, "\r\n")

		// forward to chat room broadcast if room is available
		if c.room != nil {
			c.room.Broadcast <- Message{sender: c, message: msg}
		}
	}
}

// WriteMessages reads messages from the client's receive channel and forwards
// them to the client's connection.
// This method should be run as a goroutine.
func (c *Client) WriteMessages(s *Server) {
	defer c.drop(s)

	for {
		msg, ok := <-c.Receive
		if !ok {
			// receive channel closed; stop the writer goroutine
			return
		}

		_, err := c.Writer.WriteString(msg + "\n")
		if err != nil {
			log.Println("Failed to write to client connection:", err)
			return
		}

		if err := c.Writer.Flush(); err != nil {
			log.Println("Failed to write to client connection:", err)
			return
		}
	}
}

// drop unregisters client from the chat room and closes the connection.
func (c *Client) drop(s *Server) {
	// mark s as used to avoid unused parameter if not needed elsewhere
	_ = s

	// best-effort: close the client's receive channel (chat room may also close it);
	// recover from panic in case it's already closed.
	func() {
		defer func() { _ = recover() }()
		close(c.Receive)
	}()

	// close the underlying connection if present
	if c.conn != nil {
		(c.conn).Close()
	}
}

// safely reduce the connection count of the server.
