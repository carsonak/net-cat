package server

import (
	"bufio"
	"fmt"
	"iter"
	"log"
	"net"
	"strings"
)

type empty struct{}

type Server struct {
	connections map[net.Conn]empty
	net.Listener
}

func New(configs Config) (*Server, error) {
	if len(configs.Port) < 1 {
		configs.Port = PortDefault
	}

	listener, err := net.Listen("tcp", ":"+configs.Port)
	if err != nil {
		return nil, err
	}

	return &Server{Listener: listener}, nil
}

func (s *Server) Accept() (net.Conn, error) {
	conn, err := s.Listener.Accept()

	if err == nil {
		s.connections[conn] = empty{}
	}

	return conn, err
}

func (s *Server) Drop(conn net.Conn) error {
	err := conn.Close()

	delete(s.connections, conn)
	return err
}

func (s *Server) Stop() error {
	for conn := range s.connections {
		conn.Close()
	}

	s.connections = map[net.Conn]empty{}
	return s.Listener.Close()
}

func (s *Server) All() iter.Seq2[int, net.Conn] {
	return func(yield func(int, net.Conn) bool) {
		i := 0
		for conn := range s.connections {
			if !yield(i, conn) {
				return
			}

			i++
		}
	}
}

func (s *Server) HandleConnection(conn net.Conn) {
	defer s.Drop(conn)
	fmt.Fprintln(conn, WelcomeMessage)
	fmt.Fprint(conn, NamePrompt)

	reader := bufio.NewReader(conn)
	name, err := reader.ReadString('\n') // reads the users name
	if err != nil {
		log.Println("Error reading from connection:", err)
		return
	}

	name = strings.TrimSpace(name)                                     // maps the tcp connection to the users name
	s.printToAll(conn, fmt.Sprintf("%s Has joined our chat!\n", name)) // broadcasts to all users that a new user has joined the chat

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
