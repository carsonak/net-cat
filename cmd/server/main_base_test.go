package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"net-cat/internal/server"
)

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

// TestConcurrentClients connects many clients at once.
// Run with -race to detect data races.
func TestConcurrentClients(t *testing.T) {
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
	s := startTestServer(t, server.Config{})

	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Alice")

	connB, rB := dialClient(t, listenAddr(s))
	joinChat(t, connB, rB, "Bob")

	// drain join notification
	readUntilConn(t, connA, rA, "joined", testTimeout)

	emptyCases := []string{"", "   ", "\t", "\n", "  \t  "}
	for _, empty := range emptyCases {
		sendLine(t, connB, empty)
	}

	// Give the server a moment to process
	time.Sleep(150 * time.Millisecond)

	// Alice's side should be quiet (no broadcast)
	_ = connA.SetDeadline(time.Now().Add(200 * time.Millisecond))
	buf := make([]byte, 512)
	n, _ := connA.Read(buf)
	_ = connA.SetDeadline(time.Time{})
	if n > 0 {
		t.Errorf("Alice received data from empty messages; got %q", string(buf[:n]))
	}
}

// ─────────────────────────────────────────────
// 4. Chat History & Notifications
// ─────────────────────────────────────────────

func TestChatHistoryDeliveredToNewClient(t *testing.T) {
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
	// History might be sent right after the name is accepted;
	// read more data before asserting.
	extra := readUntilConn(t, connC, rC, "second message", testTimeout)
	all := carolGreeting + extra

	if !strings.Contains(all, "first message") {
		t.Errorf("Carol did not receive 'first message' history; got:\n%s", all)
	}
	if !strings.Contains(all, "second message") {
		t.Errorf("Carol did not receive 'second message' history; got:\n%s", all)
	}
}

func TestJoinNotification(t *testing.T) {
	s := startTestServer(t, server.Config{})

	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Alice")

	// Bob joins
	connB, rB := dialClient(t, listenAddr(s))
	joinChat(t, connB, rB, "Bob")

	// Alice must receive a notification mentioning Bob's name.
	got := readUntilConn(t, connA, rA, "Bob", testTimeout)
	if !strings.Contains(got, "Bob") {
		t.Errorf("Alice did not receive join notification for Bob; got: %q", got)
	}
	_ = rB // suppress unused warning
}

func TestLeaveNotification(t *testing.T) {
	s := startTestServer(t, server.Config{})

	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Alice")

	connB, rB := dialClient(t, listenAddr(s))
	joinChat(t, connB, rB, "Bob")
	// drain join notification
	readUntilConn(t, connA, rA, "Bob", testTimeout)

	// Bob disconnects
	connB.Close()

	// Alice should receive a departure notification
	got := readUntilConn(t, connA, rA, "left", testTimeout)
	if !strings.Contains(strings.ToLower(got), "left") && !strings.Contains(got, "disconnected") {
		t.Errorf("Alice did not receive leave notification; got: %q", got)
	}
}

func TestRemainingClientsUnaffectedAfterDisconnect(t *testing.T) {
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
// 5. server.Configurable Connection Limits
// ─────────────────────────────────────────────

func TestDefaultConnectionLimit(t *testing.T) {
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

func TestConfigurableLimitEnforced(t *testing.T) {
	const limit = 3
	s := startTestServer(t, server.Config{MaxConnections: limit})

	var conns []net.Conn
	t.Cleanup(func() {
		for _, c := range conns {
			c.Close()
		}
	})

	for i := 0; i < limit; i++ {
		conn, r := dialClient(t, listenAddr(s))
		joinChat(t, conn, r, fmt.Sprintf("u%d", i))
		conns = append(conns, conn)
	}

	// (limit+1)-th client must be rejected
	extra, err := net.DialTimeout("tcp", listenAddr(s), testTimeout)
	if err != nil {
		return // refused == rejected, test passes
	}
	defer extra.Close()

	_ = extra.SetDeadline(time.Now().Add(testTimeout))
	buf := make([]byte, 256)
	n, readErr := extra.Read(buf)

	if readErr == nil && n > 0 {
		extra.SetDeadline(time.Now().Add(500 * time.Millisecond))
		io := make([]byte, 1)
		_, closeErr := extra.Read(io)
		if closeErr == nil {
			t.Errorf("client %d was accepted; server should reject after limit %d", limit+1, limit)
		}
	}
}

func TestUnlimitedConnections(t *testing.T) {
	// MaxClients == 0 means unlimited. We test with more connections than the
	// default cap (10) to prove the limit is not applied.
	const numClients = 12
	s := startTestServer(t, server.Config{MaxConnections: 0})

	var conns []net.Conn
	t.Cleanup(func() {
		for _, c := range conns {
			c.Close()
		}
	})

	for i := 0; i < numClients; i++ {
		conn, r := dialClient(t, listenAddr(s))
		got := readUntilConn(t, conn, r, server.NamePrompt, testTimeout)
		if !strings.Contains(got, server.NamePrompt) {
			t.Fatalf("client %d rejected (server prompt not received); unlimited mode broken", i)
		}
		sendLine(t, conn, fmt.Sprintf("guest%d", i))
		conns = append(conns, conn)
	}
}

// ─────────────────────────────────────────────
// 6. In-Chat Name-Change Command
// ─────────────────────────────────────────────

func TestNameChangeCommand(t *testing.T) {
	prefix := string(server.CommandPrefix) // e.g. "~"
	cmd := prefix + "name NewAlice"

	s := startTestServer(t, server.Config{})

	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Alice")

	connB, rB := dialClient(t, listenAddr(s))
	joinChat(t, connB, rB, "Bob")

	// drain join notification
	readUntilConn(t, connA, rA, "Bob", testTimeout)
	// drain Alice-joined notification at Bob (may already have been consumed)
	time.Sleep(50 * time.Millisecond)

	// Alice changes her name
	sendLine(t, connA, cmd)

	// Bob must receive a notification about the name change
	bobGot := readUntilConn(t, connB, rB, "NewAlice", testTimeout)
	if !strings.Contains(bobGot, "NewAlice") {
		t.Errorf("Bob did not see name-change notification; got: %q", bobGot)
	}

	// After renaming, Alice's subsequent messages should carry the new name
	sendLine(t, connA, "post-rename message")
	bobMsg := readUntilConn(t, connB, rB, "post-rename message", testTimeout)
	if !strings.Contains(bobMsg, "NewAlice") {
		t.Errorf("Message after rename does not carry new name 'NewAlice'; got: %q", bobMsg)
	}
}

// TestCommandPrefixConstant verifies that the hardcoded CommandPrefix constant
// is recognised by the server for the name-change command.  The prefix itself
// is intentionally not runtime-configurable; to change it, update the
// server.CommandPrefix constant and recompile.
func TestCommandPrefixConstant(t *testing.T) {
	cmds := []struct {
		name    string
		cmd     string
		newName string
	}{
		{"rename via constant prefix", fmt.Sprintf("%cname Renamed1", server.CommandPrefix), "Renamed1"},
		{"rename to multi-word name", fmt.Sprintf("%cname RenamedTwo", server.CommandPrefix), "RenamedTwo"},
	}

	for _, tc := range cmds {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			s := startTestServer(t, server.Config{})

			connA, rA := dialClient(t, listenAddr(s))
			joinChat(t, connA, rA, "Alpha")

			connB, rB := dialClient(t, listenAddr(s))
			joinChat(t, connB, rB, "Beta")

			readUntilConn(t, connA, rA, "Beta", testTimeout)
			time.Sleep(50 * time.Millisecond)

			sendLine(t, connA, tc.cmd)

			got := readUntilConn(t, connB, rB, tc.newName, testTimeout)
			if !strings.Contains(got, tc.newName) {
				t.Errorf("Beta did not see rename notification %q; got: %q", tc.newName, got)
			}
		})
	}
}

func TestNameChangeNotifiesOthers(t *testing.T) {
	prefix := string(server.CommandPrefix)
	s := startTestServer(t, server.Config{})

	connA, rA := dialClient(t, listenAddr(s))
	joinChat(t, connA, rA, "Foo")

	connB, rB := dialClient(t, listenAddr(s))
	joinChat(t, connB, rB, "Bar")

	connC, rC := dialClient(t, listenAddr(s))
	joinChat(t, connC, rC, "Baz")

	// drain join notifications
	readUntilConn(t, connA, rA, "Baz", testTimeout)
	readUntilConn(t, connB, rB, "Baz", testTimeout)

	// Foo changes name
	sendLine(t, connA, prefix+"name FooRenamed")

	// Both Bar and Baz must be notified
	barGot := readUntilConn(t, connB, rB, "FooRenamed", testTimeout)
	bazGot := readUntilConn(t, connC, rC, "FooRenamed", testTimeout)

	if !strings.Contains(barGot, "FooRenamed") {
		t.Errorf("Bar did not receive rename notification; got: %q", barGot)
	}
	if !strings.Contains(bazGot, "FooRenamed") {
		t.Errorf("Baz did not receive rename notification; got: %q", bazGot)
	}
}

// ─────────────────────────────────────────────
// 7. Thread-Safe Logging
// ─────────────────────────────────────────────

func TestConcurrentLoggingNonCorrupt(t *testing.T) {
	logFile := t.TempDir() + "/chat.log"
	s := startTestServer(t, server.Config{LogFile: logFile})

	const numSenders = 5
	const msgsPerSender = 10

	// Connect all clients first
	type client struct {
		conn net.Conn
		r    *bufio.Reader
	}
	clients := make([]client, numSenders)
	for i := range clients {
		conn, r := dialClient(t, listenAddr(s))
		joinChat(t, conn, r, fmt.Sprintf("sender%d", i))
		clients[i] = client{conn, r}
	}

	// Give the server a moment to settle join notifications
	time.Sleep(100 * time.Millisecond)

	var wg sync.WaitGroup
	for i, c := range clients {
		wg.Add(1)
		go func(id int, conn net.Conn) {
			defer wg.Done()
			for j := 0; j < msgsPerSender; j++ {
				sendLine(t, conn, fmt.Sprintf("msg%d-from-sender%d", j, id))
				time.Sleep(5 * time.Millisecond)
			}
		}(i, c.conn)
	}

	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(testTimeout * 2):
		t.Fatal("timed out waiting for concurrent senders")
	}

	// Allow the server to flush logs
	time.Sleep(200 * time.Millisecond)
	s.Stop()

	data, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("could not read log file %s: %v", logFile, err)
	}

	content := string(data)
	totalExpected := numSenders * msgsPerSender

	// Count complete log entries; each must match the timestamp format
	lines := strings.Split(strings.TrimSpace(content), "\n")
	var validLines, msgLines int
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if messageRE.MatchString(line) {
			validLines++
		}
		if strings.HasPrefix(line, "[") {
			msgLines++
		}
	}

	if validLines < totalExpected {
		t.Errorf("log corruption suspected: expected at least %d valid entries, found %d (total non-empty lines: %d)",
			totalExpected, validLines, msgLines)
	}

	// Ensure no obviously interleaved/garbled lines (a garbled line would
	// contain two timestamp markers "[YYYY" on the same line).
	doubleStamp := regexp.MustCompile(`\[\d{4}-\d{2}-\d{2}.*\[\d{4}-\d{2}-\d{2}`)
	for _, line := range lines {
		if doubleStamp.MatchString(line) {
			t.Errorf("garbled line detected (two timestamps on one line): %q", line)
		}
	}
}

// TestServerGracefulOnSuddenDisconnect verifies the server does not panic or
// crash when a client drops the connection without warning.
func TestServerGracefulOnSuddenDisconnect(t *testing.T) {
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
