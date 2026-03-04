package server

import (
	"fmt"
	"log"
	"net"
	"strings"
)

type Server struct {
	net.Listener
	configs        Config
	logger         *Logger
	chatRooms      *map[string]*ChatRoom
	maxConnections int
}

func NewServer(configs Config) (*Server, error) {
	if len(configs.Port) < 1 {
		configs.Port = PortDefault
	}

	listener, err := net.Listen("tcp", ":"+configs.Port)
	if err != nil {
		return nil, err
	}

	logger, err := NewLogger(configs.LogFile)
	if err != nil {
		return nil, err
	}

	general := NewChatRoom(configs.MaxConnections)

	return &Server{
		Listener:       listener,
		configs:        configs,
		logger:         logger,
		chatRooms:      &map[string]*ChatRoom{"general": &general},
		maxConnections: configs.MaxConnections,
	}, nil
}

func (s *Server) Run() error {
	for {
		conn, err := s.Accept()
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}

		client := NewClient(conn, (*s.chatRooms)["general"])

		client.room.Register <- client

		log.Println("New client connected:", conn.RemoteAddr())
		go client.ReadMessages(s)
		go client.WriteMessages()
	}
}

func (s *Server) HandleConnection(conn net.Conn) {
	defer s.Drop(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			log.Println("Error reading from connection:", err)
			s.printToAll(conn, fmt.Sprintf("%s has left the chat.\n", name))
			return
		}

		message = strings.TrimSpace(message)

		if message == "" {
			continue
		}

		s.printToAll(conn, fmt.Sprintf("%s: %s\n", name, message))
	}
}

func (s *Server) printToAll(sender net.Conn, message string) {
	for _, conn := range s.All() {
		if conn == sender {
			continue
		}

		log.SetOutput(conn)
		log.Print(message)
	}
}
