package server

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"sync/atomic"
)

type Server struct {
	net.Listener
	configs    Config
	logger     *Logger
	chatRooms  *map[string]*ChatRoom
	connsCount atomic.Int32
}

// NewServer initialises the Listener, the global logger and the general chat room for the server.
func NewServer(configs Config) (*Server, error) {
	if len(configs.Port) < 1 {
		configs.Port = PortDefault
	}

	// New tcp listener on localhost:<port>
	listener, err := net.Listen("tcp", ":"+configs.Port)
	if err != nil {
		return nil, err
	}

	logger, err := NewLogger(configs.LogFile)
	if err != nil {
		return nil, err
	}

	// go logger.Run() // start the logs channel listener.

	general := NewChatRoom("general", configs.MaxConnections, logger)
	server := Server{
		Listener:  listener,
		configs:   configs,
		logger:    logger,
		chatRooms: &map[string]*ChatRoom{general.name: general},
	}

	go general.Run(&server) // start the chat room channels listener.

	log.Println("Listening on the port :" + configs.Port)

	return &server, nil
}

// Run accepts and initialises new Client connections.
// This method should be run as a goroutine.
func (s *Server) Run() {
	for {
		conn, err := s.Accept()
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}

		clientReader := bufio.NewReader(conn)
		clientWriter := bufio.NewWriter(conn)

		if s.configs.MaxConnections > 0 && s.connsCount.Load() >= s.configs.MaxConnections {
			fmt.Fprintln(clientWriter, "Max connections reached. Try again later.")
			clientWriter.Flush()
			conn.Close()
			continue
		}

		s.connsCount.Add(1)
		client := NewClient(conn, (*s.chatRooms)["general"], clientReader, clientWriter)

		// start the broadcast writer before registering client
		go client.WriteMessages(s)

		client.room.Register <- client
		go client.ReadMessages(s) // start the connection reader

		log.Println("New client connected:", conn.RemoteAddr())
	}
}

func (s *Server) Stop() {
	panic("Not implemented")

	// Safely terminate all rooms
	// Close the logger
	// Close the listener
}
