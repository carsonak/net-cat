package main

import (
	"bufio"
	"fmt"
	"net"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"net-cat/internal/server"
)

// THESE TESTS ARE FOR THE ORIGINAL PROJECT REQUIREMENTS AND SHOULD NOT BE CHANGED.

// ─────────────────────────────────────────────
// Test helpers
// ─────────────────────────────────────────────

const testTimeout = 3 * time.Second

// listenAddr returns the server's listening address as a plain string,
// e.g. "[::]:8989".  server.Server embeds net.Listener whose Addr() returns
// net.Addr, so this thin wrapper avoids scattering .String() calls everywhere.
func listenAddr(s *server.Server) string {
	return s.Listener.Addr().String()
}

// startTestServer starts a Server on a random OS-chosen port and registers
// a cleanup hook that calls Stop() when the test finishes.
func startTestServer(t *testing.T, cfg server.Config) *server.Server {
	t.Helper()
	cfg.Port = "0" // let the OS pick a free port
	s, err := server.NewServer(cfg)
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	// Run() starts the logger, chat-room, and accept-loop goroutines and then
	// blocks. Launch it in the background so the test can proceed.
	go s.Run()

	t.Cleanup(func() { s.Stop() })
	return s
}

// dialClient connects to addr and returns the connection together with a
// line-buffered reader. The connection is closed automatically when the
// test ends.
func dialClient(t *testing.T, addr string) (net.Conn, *bufio.Reader) {
	t.Helper()
	conn, err := net.DialTimeout("tcp", addr, testTimeout)
	if err != nil {
		t.Fatalf("dial %s: %v", addr, err)
	}

	t.Cleanup(func() { conn.Close() })
	return conn, bufio.NewReader(conn)
}

// readUntil reads lines from r until one of them contains substr, or until
// the timeout elapses. It returns the full accumulated output.
// NOTE: prefer readUntilConn when you also have the underlying net.Conn so
// that per-iteration deadlines can be applied.
func readUntil(t *testing.T, r *bufio.Reader, substr string, timeout time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(timeout)
	var buf strings.Builder

	for time.Now().Before(deadline) {
		line, err := r.ReadString('\n')

		buf.WriteString(line)
		if strings.Contains(buf.String(), substr) {
			return buf.String()
		}

		if err != nil {
			break
		}
	}

	return buf.String()
}

// readUntilConn is like readUntil but also accepts the net.Conn to set
// per-read deadlines properly.
//
// Each iteration uses a short 200 ms deadline so a temporarily quiet
// connection doesn't block us for the full timeout.  The iteration deadline
// is always clamped to the overall deadline so it can never push reads
// beyond the intended limit.
func readUntilConn(t *testing.T, conn net.Conn, r *bufio.Reader, substr string, timeout time.Duration) string {
	t.Helper()
	deadline := time.Now().Add(timeout)
	defer conn.SetDeadline(time.Time{}) // clear deadline when done

	var buf strings.Builder

	for time.Now().Before(deadline) {
		// Clamp per-iteration deadline so it never exceeds the outer deadline.
		iterDeadline := time.Now().Add(200 * time.Millisecond)
		if iterDeadline.After(deadline) {
			iterDeadline = deadline
		}

		_ = conn.SetDeadline(iterDeadline)
		line, err := r.ReadString('\n')

		buf.WriteString(line)
		if strings.Contains(buf.String(), substr) {
			return buf.String()
		}

		if err != nil {
			break
		}
	}

	return buf.String()
}

// sendLine writes a newline-terminated message to conn.
func sendLine(t *testing.T, conn net.Conn, msg string) {
	t.Helper()
	_, err := fmt.Fprintln(conn, msg)
	if err != nil {
		t.Errorf("sendLine(%q): %v", msg, err)
	}
}

// joinChat performs the standard handshake: reads the logo+prompt, sends a
// name, and returns the accumulated greeting text.
func joinChat(t *testing.T, conn net.Conn, r *bufio.Reader, name string) string {
	t.Helper()
	greeting := readUntilConn(t, conn, r, server.NamePrompt, testTimeout)

	if !strings.Contains(greeting, server.NamePrompt) {
		t.Fatalf("did not receive name prompt; got: %q", greeting)
	}

	sendLine(t, conn, name)
	return greeting
}

// ─────────────────────────────────────────────
// 1. Port Handling
// ─────────────────────────────────────────────

func TestDefaultPort(t *testing.T) {
	// Attempt to bind on 8989; skip gracefully if the port is already taken.
	s, err := server.NewServer(server.Config{}) // Port "" → PortDefault
	if err != nil {
		t.Skipf("port 8989 unavailable (%v) - skipping default-port test", err)
	}
	defer s.Stop()

	if !strings.HasSuffix(listenAddr(s), ":"+server.PortDefault) {
		t.Errorf("expected server on port %s, got addr %s", server.PortDefault, listenAddr(s))
	}
}

func TestCustomPort(t *testing.T) {
	t.Parallel()
	s := startTestServer(t, server.Config{})
	addr := listenAddr(s)

	// addr looks like "[::]:NNNNN" or "0.0.0.0:NNNNN"
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatalf("SplitHostPort(%q): %v", addr, err)
	}

	if port == "" || port == "0" {
		t.Errorf("expected a real port number, got %q", port)
	}

	// Verify we can actually connect on that port.
	conn, err := net.DialTimeout("tcp", addr, testTimeout)
	if err != nil {
		t.Fatalf("cannot connect to server on %s: %v", addr, err)
	}

	conn.Close()
}

func TestParseArgs(t *testing.T) {
	const usageMsg = "[USAGE]: ./TCPChat $port"

	tests := []struct {
		name        string
		args        []string
		wantPort    string
		wantErrText string
	}{
		{"no args → default", []string{}, server.PortDefault, ""},
		{"one valid port", []string{"9090"}, "9090", ""},
		{"two args → usage error", []string{"9090", "extra"}, "", usageMsg},
		{"three args → usage error", []string{"a", "b", "c"}, "", usageMsg},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := ParseArgs(tc.args)

			if tc.wantErrText != "" {
				if err == nil {
					t.Fatalf("expected error %q, got nil", tc.wantErrText)
				}

				if err.Error() != tc.wantErrText {
					t.Fatalf("error text mismatch\n got:  %q\n want: %q", err.Error(), tc.wantErrText)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if cfg.Port != tc.wantPort {
				t.Errorf("cfg.Port: got %q, want %q", cfg.Port, tc.wantPort)
			}
		})
	}
}

// ─────────────────────────────────────────────
// 2. Connection Protocol
// ─────────────────────────────────────────────

func TestConnectionSendsLogoAndPrompt(t *testing.T) {
	t.Parallel()
	s := startTestServer(t, server.Config{})
	conn, r := dialClient(t, listenAddr(s))

	output := readUntilConn(t, conn, r, server.NamePrompt, testTimeout)

	if !strings.Contains(output, server.WelcomeMessage) {
		t.Errorf("Linux logo not found in greeting.\nGot:\n%s", output)
	}
	if !strings.Contains(output, server.NamePrompt) {
		t.Errorf("name prompt %q not found.\nGot:\n%s", server.NamePrompt, output)
	}
}

// TestEmptyNameRejection verifies that a client submitting only empty or
// whitespace-only names exhausts the server's retry allowance, causing the
// server to close the connection without ever admitting the client to the chat
// room or broadcasting a join notification to others.
func TestEmptyNameRejection(t *testing.T) {
	t.Parallel()
	s := startTestServer(t, server.Config{})

	// Alice joins first and will watch for any spurious join notifications.
	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Alice")

	// Client B attempts to join using only empty or whitespace-only names.
	connB, err := net.DialTimeout("tcp", listenAddr(s), testTimeout)
	if err != nil {
		t.Fatalf("dial B: %v", err)
	}
	defer connB.Close()
	rB := bufio.NewReader(connB)

	// Wait for the welcome message and name prompt.
	_ = readUntilConn(t, connB, rB, server.NamePrompt, testTimeout)

	// Exhaust all server retries with empty/whitespace-only submissions.
	// The server allows 3 attempts before closing the connection.
	for _, badName := range []string{"", "   ", "\t"} {
		sendLine(t, connB, badName)
		time.Sleep(30 * time.Millisecond)
	}

	// The server must signal rejection and close the connection.
	// "Retries exceeded" is the expected implementation message; an EOF or
	// connection-reset read error also constitutes valid rejection.
	got := readUntilConn(t, connB, rB, "exceeded", testTimeout)
	if !strings.Contains(got, "exceeded") {
		// Confirm the server at least closed the connection.
		_ = connB.SetDeadline(time.Now().Add(300 * time.Millisecond))
		buf := make([]byte, 1)
		_, readErr := connB.Read(buf)
		_ = connB.SetDeadline(time.Time{})
		if readErr == nil {
			t.Errorf("server did not reject empty-name client after retries; response: %q", got)
		}
	}

	// Give the server time to process the client closure.
	time.Sleep(100 * time.Millisecond)

	// Alice must NOT have received a join notification for the rejected client.
	_ = connA.SetDeadline(time.Now().Add(200 * time.Millisecond))
	notifBuf := make([]byte, 512)
	n, _ := connA.Read(notifBuf)
	_ = connA.SetDeadline(time.Time{})
	if n > 0 && strings.Contains(string(notifBuf[:n]), "joined") {
		t.Errorf("Alice received spurious join notification for rejected client; got: %q",
			string(notifBuf[:n]))
	}
}

// TestConcurrentClients connects many clients at once.
// Run with -race to detect data races.
func TestConcurrentClients(t *testing.T) {
	t.Parallel()
	const numClients = 5
	s := startTestServer(t, server.Config{MaxConnections: numClients})

	var wg sync.WaitGroup
	for i := 0; i < numClients; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			conn, r := dialClient(t, listenAddr(s))
			name := fmt.Sprintf("user%d", id)
			joinChat(t, conn, r, name)
			// send one message and disconnect
			sendLine(t, conn, "hello from "+name)
			time.Sleep(50 * time.Millisecond)
			conn.Close()
		}(i)
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(testTimeout):
		t.Error("timed out waiting for concurrent clients")
	}
}

// ─────────────────────────────────────────────
// 3. Messaging & Formatting
// ─────────────────────────────────────────────

// messageRE matches the required format: [YYYY-MM-DD HH:MM:SS][name]:text
var messageRE = regexp.MustCompile(`^\[\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\]\[.+\]:`)

func TestMessageFormat(t *testing.T) {
	t.Parallel()
	s := startTestServer(t, server.Config{})

	// Alice connects
	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Alice")

	// Bob connects
	connB, rB := dialClient(t, listenAddr(s))
	joinChat(t, connB, rB, "Bob")

	// drain join notification at Alice's side
	readUntilConn(t, connA, rA, "joined", testTimeout)

	// Bob sends a message
	sendLine(t, connB, "hello world")

	// Alice should receive it in the correct format
	got := readUntilConn(t, connA, rA, "hello world", testTimeout)
	for _, line := range strings.Split(strings.TrimSpace(got), "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "hello world") {
			if !messageRE.MatchString(line) {
				t.Errorf("message format wrong.\n got:  %q\n want: [YYYY-MM-DD HH:MM:SS][Bob]:hello world", line)
			}
			return
		}
	}
	t.Errorf("never received 'hello world' at Alice; full output: %q", got)
}

func TestBroadcastToOthersOnly(t *testing.T) {
	t.Parallel()
	s := startTestServer(t, server.Config{})

	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Alice")

	connB, rB := dialClient(t, listenAddr(s))
	joinChat(t, connB, rB, "Bob")

	connC, rC := dialClient(t, listenAddr(s))
	joinChat(t, connC, rC, "Carol")

	// drain join notifications
	readUntilConn(t, connA, rA, "Carol", testTimeout)
	readUntilConn(t, connB, rB, "Carol", testTimeout)

	token := "uniquepayload42"
	sendLine(t, connA, token)

	// Bob must receive it
	bobGot := readUntilConn(t, connB, rB, token, testTimeout)
	if !strings.Contains(bobGot, token) {
		t.Errorf("Bob did not receive Alice's message; got: %q", bobGot)
	}

	// Carol must receive it
	carolGot := readUntilConn(t, connC, rC, token, testTimeout)
	if !strings.Contains(carolGot, token) {
		t.Errorf("Carol did not receive Alice's message; got: %q", carolGot)
	}

	// Alice must NOT receive her own message; set a short deadline
	_ = connA.SetDeadline(time.Now().Add(200 * time.Millisecond))
	selfBuf := make([]byte, 512)
	n, _ := connA.Read(selfBuf)
	_ = connA.SetDeadline(time.Time{})
	if strings.Contains(string(selfBuf[:n]), token) {
		t.Errorf("Alice received her own message (should not broadcast to sender)")
	}
}

func TestEmptyMessageNotBroadcast(t *testing.T) {
	t.Parallel()
	s := startTestServer(t, server.Config{})

	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Alice")

	connB, rB := dialClient(t, listenAddr(s))
	joinChat(t, connB, rB, "Bob")

	// drain join notification at Alice's side before the empty-message probes
	readUntilConn(t, connA, rA, "joined", testTimeout)

	// Send empty/whitespace payloads as raw byte writes so the exact bytes that
	// reach the server are unambiguous (no extra \n from fmt.Fprintln).
	rawPayloads := [][]byte{
		[]byte("\n"),       // bare newline — empty line
		[]byte("   \n"),    // spaces only
		[]byte("\t\n"),     // tab only
		[]byte("  \t  \n"), // mixed whitespace
	}
	for _, payload := range rawPayloads {
		if _, err := connB.Write(payload); err != nil {
			t.Fatalf("Write(%q): %v", payload, err)
		}
	}
	// Also exercise the sendLine path (which appends its own \n).
	for _, empty := range []string{"", "   ", "\t", "  \t  "} {
		sendLine(t, connB, empty)
	}

	// Give the server time to process every write.
	time.Sleep(200 * time.Millisecond)

	// Alice's TCP socket must have received absolutely nothing from any of the
	// empty/whitespace messages — the spec says "Do not broadcast EMPTY messages".
	_ = connA.SetDeadline(time.Now().Add(200 * time.Millisecond))
	buf := make([]byte, 512)
	n, _ := connA.Read(buf)
	_ = connA.SetDeadline(time.Time{})
	if n > 0 {
		t.Errorf("Alice received data from empty/whitespace-only messages; got %q", string(buf[:n]))
	}
	_ = rB // used in joinChat above
}

// ─────────────────────────────────────────────
// 4. Chat History & Notifications
// ─────────────────────────────────────────────

func TestChatHistoryDeliveredToNewClient(t *testing.T) {
	t.Parallel()
	s := startTestServer(t, server.Config{})

	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Alice")

	connB, rB := dialClient(t, listenAddr(s))
	joinChat(t, connB, rB, "Bob")
	// drain join notification at Alice
	readUntilConn(t, connA, rA, "joined", testTimeout)

	// Bob sends two messages
	sendLine(t, connB, "first message")
	sendLine(t, connB, "second message")
	// wait for Alice to receive them (confirms server stored them)
	readUntilConn(t, connA, rA, "second message", testTimeout)

	// Carol joins later and should receive the history
	connC, rC := dialClient(t, listenAddr(s))
	carolGreeting := joinChat(t, connC, rC, "Carol")
	// History is delivered right after the name is accepted; read until the
	// last known message is visible.
	extra := readUntilConn(t, connC, rC, "second message", testTimeout)
	all := carolGreeting + extra

	if !strings.Contains(all, "first message") {
		t.Errorf("Carol did not receive 'first message' history; got:\n%s", all)
	}
	if !strings.Contains(all, "second message") {
		t.Errorf("Carol did not receive 'second message' history; got:\n%s", all)
	}

	// Every history line that contains a user message must be in the required
	// [YYYY-MM-DD HH:MM:SS][name]: format (spec: messages identified by time and name).
	for _, line := range strings.Split(strings.TrimSpace(extra), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.Contains(line, "first message") || strings.Contains(line, "second message") {
			if !messageRE.MatchString(line) {
				t.Errorf("history line does not match [YYYY-MM-DD HH:MM:SS][name]: format;\n got: %q", line)
			}
		}
	}

	// System messages (join/leave notifications) must NOT appear in history —
	// only user-authored messages are stored (spec: "all previous messages sent").
	if strings.Contains(extra, "has joined our chat") || strings.Contains(extra, "has left our chat") {
		t.Errorf("Carol received system notifications in history; only user messages should be replayed;\n got:\n%s", extra)
	}
	_ = rB // used in joinChat above
}

func TestJoinNotification(t *testing.T) {
	t.Parallel()
	s := startTestServer(t, server.Config{})

	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Alice")

	// Bob joins
	connB, rB := dialClient(t, listenAddr(s))
	joinChat(t, connB, rB, "Bob")

	// Alice must receive a notification containing Bob's name AND the exact
	// phrase "has joined our chat" — matching the project specification.
	got := readUntilConn(t, connA, rA, "joined", testTimeout)
	if !strings.Contains(got, "Bob") {
		t.Errorf("Join notification does not mention Bob; got: %q", got)
	}
	if !strings.Contains(got, "has joined our chat") {
		t.Errorf("Join notification missing expected phrase %q; got: %q",
			"has joined our chat", got)
	}
	_ = rB // used in joinChat above
}

func TestLeaveNotification(t *testing.T) {
	t.Parallel()
	s := startTestServer(t, server.Config{})

	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Alice")

	connB, rB := dialClient(t, listenAddr(s))
	joinChat(t, connB, rB, "Bob")
	// drain join notification before testing departure
	readUntilConn(t, connA, rA, "joined", testTimeout)

	// Bob disconnects
	connB.Close()

	// Alice must receive a departure notification containing Bob's name AND
	// the exact phrase "has left our chat" — matching the project specification.
	got := readUntilConn(t, connA, rA, "left", testTimeout)
	if !strings.Contains(got, "Bob") {
		t.Errorf("Leave notification does not mention Bob; got: %q", got)
	}
	if !strings.Contains(got, "has left our chat") {
		t.Errorf("Leave notification missing expected phrase %q; got: %q",
			"has left our chat", got)
	}
	_ = rB // used in joinChat above
}

func TestRemainingClientsUnaffectedAfterDisconnect(t *testing.T) {
	t.Parallel()
	s := startTestServer(t, server.Config{})

	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Alice")

	connB, rB := dialClient(t, listenAddr(s))
	joinChat(t, connB, rB, "Bob")

	connC, rC := dialClient(t, listenAddr(s))
	joinChat(t, connC, rC, "Carol")

	// drain notifications
	readUntilConn(t, connA, rA, "Carol", testTimeout)
	readUntilConn(t, connB, rB, "Carol", testTimeout)

	// Bob disconnects abruptly
	connB.Close()
	time.Sleep(100 * time.Millisecond)

	// Alice and Carol must still be able to exchange messages
	token := "stillalive99"
	sendLine(t, connA, token)

	carolGot := readUntilConn(t, connC, rC, token, testTimeout)
	if !strings.Contains(carolGot, token) {
		t.Errorf("Carol lost connection after Bob left; did not receive %q", token)
	}

	// Verify Alice's connection is also still alive
	_ = connA.SetDeadline(time.Now().Add(200 * time.Millisecond))
	buf := make([]byte, 1)
	_, err := connA.Read(buf) // should timeout, not EOF
	_ = connA.SetDeadline(time.Time{})
	if err != nil && strings.Contains(err.Error(), "EOF") {
		t.Error("Alice was disconnected after Bob left")
	}
}

// ─────────────────────────────────────────────
// 5. Connection Limit (default: 10)
// ─────────────────────────────────────────────

func TestDefaultConnectionLimit(t *testing.T) {
	t.Parallel()
	const defaultMax = 10
	s := startTestServer(t, server.Config{}) // default limit applies

	var conns []net.Conn
	t.Cleanup(func() {
		for _, c := range conns {
			c.Close()
		}
	})

	// Fill up to the limit
	for i := 0; i < defaultMax; i++ {
		conn, r := dialClient(t, listenAddr(s))
		joinChat(t, conn, r, fmt.Sprintf("user%d", i))
		conns = append(conns, conn)
	}

	// The 11th connection should be rejected (closed immediately or
	// receive a "server is full" style message).
	extra, err := net.DialTimeout("tcp", listenAddr(s), testTimeout)
	if err != nil {
		// Connection refused - that is acceptable rejection.
		return
	}
	defer extra.Close()

	_ = extra.SetDeadline(time.Now().Add(testTimeout))
	buf := make([]byte, 256)
	n, readErr := extra.Read(buf)
	_ = extra.SetDeadline(time.Time{})

	// Either the connection got an EOF (closed by server) or a rejection message
	if readErr == nil && n > 0 {
		// If something was sent, it must indicate rejection
		msg := strings.ToLower(string(buf[:n]))
		if !strings.Contains(msg, "full") && !strings.Contains(msg, "max") &&
			!strings.Contains(msg, "limit") && !strings.Contains(msg, "reject") {
			// Try reading until EOF to confirm server closed it
			extra.SetDeadline(time.Now().Add(500 * time.Millisecond))
			io := make([]byte, 1)
			_, closeErr := extra.Read(io)
			if closeErr == nil {
				t.Error("11th connection was accepted without a rejection; server should enforce limit of 10")
			}
		}
	}
	// If readErr != nil (EOF / connection reset) the server correctly closed it.
}

// TestServerGracefulOnSuddenDisconnect verifies the server does not panic or
// crash when a client drops the connection without warning.
func TestServerGracefulOnSuddenDisconnect(t *testing.T) {
	t.Parallel()
	s := startTestServer(t, server.Config{})

	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Alice")

	// Bob connects and immediately kills the TCP connection
	connB, err := net.DialTimeout("tcp", listenAddr(s), testTimeout)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	connB.Close() // abrupt close before completing handshake

	time.Sleep(100 * time.Millisecond)

	// Alice must still be connected and reachable
	connC, rC := dialClient(t, listenAddr(s))
	joinChat(t, connC, rC, "Carol")
	token := "serveralive"
	sendLine(t, connC, token)

	got := readUntilConn(t, connA, rA, token, testTimeout)
	if !strings.Contains(got, token) {
		t.Errorf("server appears to have crashed after abrupt disconnect; Alice got: %q", got)
	}
}
