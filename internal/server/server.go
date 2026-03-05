package server

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"strings"
	"sync"
)

// Server contains all the context needed for a TCP-Chat program.
type Server struct {
	net.Listener
	configs   Config
	logger    *Logger
	chatRooms map[string]*ChatRoom

	// connsCount tracks active connections. It is guarded by connsMu rather
	// than sync/atomic so we stay within the allowed package list.
	connsMu    sync.Mutex
	connsCount int32

	// BONUS

	// roomsMu guards chatRooms so acceptLoop/handleConnection can look up
	// rooms without racing with terminate().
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

// NewServer creates and returns an initialised Server. It binds the TCP port
// but starts NO goroutines — call Run() to begin accepting connections.
//
// WaitGroup usage — Add(1) is called BEFORE each go statement so the counter
// is correct even if Stop() is called before the goroutine is scheduled:
//
//	s.loggerWg.Add(1)
//	go func() {
//	    defer s.loggerWg.Done()  // decrement when the goroutine exits
//	    s.logger.Run()
//	}()
func NewServer(configs Config) (*Server, error) {
	if len(configs.Port) < 1 {
		configs.Port = PortDefault
	}

	// MaxConnections == 0 → use the built-in default.
	// MaxConnections  < 0 → unlimited (no cap).
	if configs.MaxConnections == 0 {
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

	generalChatRoom := NewChatRoom("general", configs.MaxConnections, logger)
	server := &Server{
		Listener:  listener,
		configs:   configs,
		logger:    logger,
		chatRooms: map[string]*ChatRoom{"general": generalChatRoom},
		done:      make(chan struct{}),
	}

	log.Println("Listening on the port :" + configs.Port)
	return server, nil
}

// Run starts all background goroutines and then blocks until Stop() is called.
// Call this from main() (or from a test via `go s.Run()`) after NewServer.
//
// WaitGroup pattern used for every goroutine:
//
//	wg.Add(1)            // increment the counter BEFORE launching
//	go func() {
//	    defer wg.Done() // decrement when the goroutine exits
//	    ...
//	}()
//
// Stop() later calls wg.Wait() which blocks until Done() has been called the
// same number of times as Add(), i.e. until every goroutine has returned.
func (s *Server) Run() {
	// ── Logger goroutine ──────────────────────────────────────────────────────
	s.loggerWg.Add(1)
	go func() {
		defer s.loggerWg.Done() // unblocks loggerWg.Wait() in Stop()
		s.logger.Run()
	}()

	// ── ChatRoom goroutine(s) ─────────────────────────────────────────────────
	s.roomsMu.Lock()
	for _, room := range s.chatRooms {
		s.roomsWg.Add(1)
		r := room // capture loop variable: each iteration must get its own copy
		go func() {
			defer s.roomsWg.Done() // unblocks roomsWg.Wait() in Stop()
			r.Run(s)
		}()
	}
	s.roomsMu.Unlock()

	// ── Accept loop ───────────────────────────────────────────────────────────
	go s.acceptLoop()

	// Block until Stop() closes the done channel.
	<-s.done
}

// acceptLoop runs in a background goroutine (started by NewServer) and
// continuously accepts TCP connections until Stop() closes the done channel.
func (s *Server) acceptLoop() {
	for {
		conn, err := s.Accept()
		if err != nil {
			// s.Accept() returns an error when the Listener is closed by
			// Stop(). Check done to distinguish a clean shutdown from a real
			// network error.
			select {
			case <-s.done:
				return // clean shutdown — stop the loop
			default:
				log.Println("Accept error:", err)
				continue
			}
		}

		// Enforce the connection cap. Negative MaxConnections means unlimited.
		s.connsMu.Lock()
		count := s.connsCount
		s.connsMu.Unlock()

		if s.configs.MaxConnections > 0 && count >= s.configs.MaxConnections {
			fmt.Fprintln(conn, "Max connections reached. Try again later.")
			conn.Close()
			continue
		}

		s.connsMu.Lock()
		s.connsCount++
		s.connsMu.Unlock()

		go s.handleConnection(conn)
	}
}

// handleConnection performs the per-client handshake in a goroutine and wires
// up the client's I/O pumps.
//
// ⏫ Extracting this keeps acceptLoop's hot path short and easy to read.
//
// Steps:
//  1. Lock roomsMu, look up "general" from chatRooms, unlock.
//  2. fmt.Fprintf(conn, "%s\n%s", WelcomeMessage, NamePrompt)
//  3. bufio.NewReader(conn) — pass this reader to NewClient so the handshake
//     bytes already consumed from the TCP stream are not lost.
//  4. Read one line (ReadString('\n')), TrimSpace it as the client name.
//     On error or empty name: conn.Close(), connsCount.Add(-1), return.
//  5. NewClient(conn, room, reader), set client.name.
//  6. log.Println the new connection.
//  7. go client.WriteMessages() — start writer before registering so history
//     push arrives on an open channel.
//  8. room.Register <- client
//  9. client.ReadMessages(s) — blocks; calls drop() on exit.
func (s *Server) handleConnection(conn net.Conn) {
	// 1. Find the room to join. Lock while reading the map so we don't race
	//    with terminate() which deletes entries under the same lock.
	s.roomsMu.Lock()
	room := s.chatRooms["general"]
	s.roomsMu.Unlock()

	// 2. Send the welcome banner and the name prompt over the raw connection.
	fmt.Fprintf(conn, "%s\n%s", WelcomeMessage, NamePrompt)

	// 3. Wrap the connection in a buffered reader.
	//    IMPORTANT: pass this same reader to NewClient. If we called
	//    bufio.NewReader again inside the client, the bytes that the reader
	//    already pulled from the OS buffer would be lost.
	reader := bufio.NewReader(conn)

	// 4. Read the client's chosen name (terminated by '\n').
	rawName, err := reader.ReadString('\n')
	if err != nil || strings.TrimSpace(rawName) == "" {
		// Client disconnected or sent an empty name — release the slot.
		conn.Close()
		s.connsMu.Lock()
		s.connsCount--
		s.connsMu.Unlock()
		return
	}

	// 5. Build the client.
	client := NewClient(conn, room, reader)
	client.name = strings.TrimSpace(rawName)

	log.Println("New client connected:", conn.RemoteAddr(), "as", client.name)

	// 6. Start the write pump BEFORE registering so that when the ChatRoom
	//    immediately sends history entries to client.Receive, there is already
	//    a goroutine draining it. Without this ordering the Register send
	//    could deadlock if Receive fills up.
	go client.WriteMessages()

	// 7. Hand the client to the room's event loop.
	room.Register <- client

	// 8. ReadMessages blocks here until the client disconnects; it calls
	//    drop() internally which unregisters the client and closes the conn.
	client.ReadMessages(s)
}

// Stop shuts the server down cleanly in a guaranteed order so no goroutine
// reads from or writes to a channel after the channel has been closed.
func (s *Server) Stop() {
	// ── Step 1: broadcast the shutdown signal ────────────────────────────
	// close(s.done) unblocks anyone selecting on that channel.
	// The select makes Stop() safe to call more than once (closing an already-
	// closed channel would panic without the guard).
	select {
	case <-s.done:
		return // already stopped
	default:
		close(s.done)
	}

	// ── Step 2: stop accepting new connections ────────────────────────────
	// Closing the Listener causes acceptLoop's Accept() call to return an
	// error; acceptLoop then checks <-s.done and returns cleanly.
	s.Listener.Close()

	// ── Step 3: signal every chat room to exit its event loop ────────────
	// Each room's done channel is closed here. Run() in the room checks that
	// channel and returns, which triggers its deferred terminate() call.
	s.roomsMu.Lock()
	for _, room := range s.chatRooms {
		select {
		case <-room.done:
			// already closed (e.g. the room shut itself down)
		default:
			close(room.done)
		}
	}
	s.roomsMu.Unlock()

	// ── Step 4: wait for all chat room goroutines to finish ───────────────
	// WHY this must happen before step 5:
	// Each room's event loop can send to s.logger.Logs (in the Broadcast
	// case). If we closed logger.Logs now, a room still running could send
	// to a closed channel and panic. roomsWg.Wait() guarantees that every
	// room goroutine has returned — meaning no more sends to logger.Logs.
	s.roomsWg.Wait()

	// ── Step 5: close the logger channel ─────────────────────────────────
	// Safe now: no room goroutine is alive to send to this channel.
	// Closing it causes logger.Run()'s range loop to exit.
	close(s.logger.Logs)

	// ── Step 6: wait for the logger goroutine to flush ───────────────────
	// The logger buffers writes; we must wait for it to call writer.Flush()
	// and file.Close() before Stop() returns — otherwise the process might
	// exit with unflushed log entries.
	s.loggerWg.Wait()
}
