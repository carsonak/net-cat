package server

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
)

// Server contains all the context needed for a TCP-Chat program.
type Server struct {
	net.Listener
	configs    Config
	logger     *Logger
	chatRooms  map[string]*ChatRoom // chatRooms tracks active chatRooms in the server.
	connsCount int32                // connsCount tracks active connections.
	connsMu    sync.Mutex
	// roomsMu guards chatRooms so acceptLoop/handleConnection can look up
	// rooms without racing with ChatRoom.terminate().
	roomsMu sync.Mutex
	// roomsWg lets Stop() wait until every ChatRoom.Run goroutine has exited
	// before it closes logger.Logs (eliminating the data race).
	roomsWg sync.WaitGroup
	// loggerWg tracks the single logger goroutine so Stop() can wait for it to
	// flush everything before returning.
	loggerWg sync.WaitGroup
	// done is closed by Stop() to broadcast the shutdown signal to acceptLoop,
	// Run(), and (via the rooms) every ChatRoom.Run goroutine.
	done chan struct{}
}

// ConnsCountAdd adds `delta` (can be negative), if possible to the Server.connsCount
// and returns its value. This method is safe to be called by multiple goroutines.
func (s *Server) ConnsCountAdd(delta int32) (int32, error) {
	s.connsMu.Lock()
	count := s.connsCount
	s.connsMu.Unlock()

	// BONUS
	// Handle unlimited connections; MaxConnections < 0.
	if delta > 0 && count >= s.configs.MaxConnections {
		return count, errors.New("max connections reached. Try again later")
	}

	if count < 0 {
		count = 0
	}

	if delta < 0 && count == 0 {
		return count, errors.New("cannot reduce connections below 0")
	}

	s.connsMu.Lock()
	count += delta
	s.connsCount = count
	s.connsMu.Unlock()

	return count, nil
}

// NewServer creates and returns an initialised Server.
func NewServer(configs Config) (*Server, error) {
	if len(configs.Port) < 1 {
		configs.Port = PortDefault
	}

	// BONUS
	// Handle unlimited connections; maxConnections < 0.
	if configs.MaxConnections <= 0 {
		configs.MaxConnections = MaxClientsDefault
	}

	listener, err := net.Listen("tcp", ":"+configs.Port)
	if err != nil {
		return nil, err
	}

	logger, err := NewLogger(configs.LogFile)
	if err != nil {
		listener.Close()
		return nil, err
	}

	generalChatRoom, err := NewChatRoom("general", configs.MaxConnections, logger)
	if err != nil {
		listener.Close()
		logger.Stop()
		return nil, err
	}

	return &Server{
		Listener:  listener,
		configs:   configs,
		logger:    logger,
		chatRooms: map[string]*ChatRoom{"general": generalChatRoom},
		done:      make(chan struct{}),
	}, nil
}

// Run starts all background goroutines and then listens for new connections.
func (s *Server) Run() {
	log.Println("Server started...")
	log.Println("Listening on:", s.Listener.Addr())

	// Start logger loop
	s.loggerWg.Add(1)
	go func() {
		defer s.loggerWg.Done();
		_ = s.logger.Run()
	}()

	// Start all chat room loops
	s.roomsMu.Lock()
	for _, room := range s.chatRooms {
		s.roomsWg.Add(1)
		go func() { defer s.roomsWg.Done(); room.Run(s) }()
	}
	s.roomsMu.Unlock()

	for {
		conn, err := s.Accept()
		if err != nil {
			select {
			case <-s.done:
				return // server has been stopped, listener has been closed, exit the loop.
			default:
				log.Println("Accept error:", err)
				continue
			}
		}

		if _, err := s.ConnsCountAdd(1); err != nil {
			go func() { fmt.Fprintln(conn, err); conn.Close() }()

			continue
		}

		go s.handleConnection(conn)
	}
}

// handleConnection performs the per-client handshake in a goroutine and wires
// up the client's I/O pumps.
func (s *Server) handleConnection(conn net.Conn) {
	_, writeErr := fmt.Fprintf(conn, "%s\n%s", WelcomeMessage, NamePrompt)
	if writeErr != nil {
		log.Println("Error writing to connection [", conn.RemoteAddr(), "]:", writeErr)
		conn.Close()
		s.ConnsCountAdd(-1)
		return
	}

	scanner := bufio.NewScanner(conn)
	retries := 3
	var name string

	for i := 0; len(name) < 1 && writeErr == nil && i < retries && scanner.Scan(); i++ {
		name = strings.TrimSpace(scanner.Text())
		if len(name) < 1 {
			_, writeErr = fmt.Fprintf(conn, "[NAME CANNOT BE EMPTY. RETRIES LEFT %d]: ", retries-i)
		}
	}

	if readErr := scanner.Err(); writeErr != nil || readErr != nil || len(name) < 1 {
		if writeErr != nil {
			log.Println("Error writing to connection [", conn.RemoteAddr(), "]:", writeErr)
		}

		if readErr != nil {
			log.Println("Error reading from connection [", conn.RemoteAddr(), "]:", readErr)
		}

		if len(name) < 1 {
			fmt.Fprintln(conn, "Retries exceeded, closing connection.")
		}

		conn.Close()
		s.ConnsCountAdd(-1)
		return

	}

	s.roomsMu.Lock() // Avoid racing with ChatRoom.terminate()
	generalRoom := s.chatRooms["general"]
	s.roomsMu.Unlock()
	client, _ := NewClient(conn, name, generalRoom, scanner)

	log.Println("New client connected:", client)
	// Start the write pump BEFORE registering so that when the ChatRoom
	// sends history entries to client.Receive, there is already
	// a goroutine draining it.
	// Without this ordering the Register send could deadlock if Receive fills up.
	go client.WriteMessages()

	generalRoom.Register <- client
	// ReadMessages blocks here until the client disconnects.
	client.ReadMessages(s)
}

// Stop shuts the server down cleanly in a guaranteed order so no goroutine
// reads from or writes to a channel after the channel has been closed.
func (s *Server) Stop() {
	select {
	case <-s.done: // Check if the server is already stopped.
		return // A closed channel returns immediately.
	default:
		close(s.done)
	}

	s.Listener.Close()
	s.roomsMu.Lock()
	for _, room := range s.chatRooms {
		select {
		case <-room.done:
			// room has already been terminated.
		default:
			close(room.done) // signal room to terminate.
		}
	}

	clear(s.chatRooms)
	s.roomsMu.Unlock()

	// Wait for all chat rooms before closing the logger channel.
	s.roomsWg.Wait()
	close(s.logger.Logs)
	// Wait for logger to flush its buffer.
	s.loggerWg.Wait()
	log.Println("Server shutdown. Bye!")
}
