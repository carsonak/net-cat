// main_test.go contains tests for bonus and extended features that go beyond
// the core net-cat project requirements.  The core-spec tests live in
// main_base_test.go and must not be modified.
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
// B1. Configurable Connection Limits (bonus)
//
// The spec mandates a hard limit of 10.  These tests verify the ability
// to configure a custom limit and to disable the cap entirely — features
// added on top of the base requirement.
// ─────────────────────────────────────────────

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

	// (limit+1)-th client must be rejected.
	extra, err := net.DialTimeout("tcp", listenAddr(s), testTimeout)
	if err != nil {
		return // connection refused == rejected, test passes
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
	// MaxConnections < 0 means unlimited.  We connect more clients than the
	// default cap (10) to prove the limit is not applied.
	const numClients = 12
	s := startTestServer(t, server.Config{MaxConnections: -1})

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
// B2. In-Chat Name-Change Command (bonus)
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
		// {"rename to multi-word name", fmt.Sprintf("%cname Renamed Two", server.CommandPrefix), "Renamed Two"},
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
// B3. Thread-Safe Logging to File (bonus)
// ─────────────────────────────────────────────

// messageREBonus is a local copy of the timestamp regex used to validate log
// entries.  messageRE is defined in main_base_test.go and is accessible here
// because both files belong to package main, but a package-level var cannot be
// referenced across _test.go files in all toolchain versions, so we keep our
// own compiled copy.
var messageREBonus = regexp.MustCompile(`^\[\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2}\]\[.+\]:`)

func TestConcurrentLoggingNonCorrupt(t *testing.T) {
	logFile := t.TempDir() + "/chat.log"
	s := startTestServer(t, server.Config{LogFile: logFile})

	const numSenders = 5
	const msgsPerSender = 10

	// Connect all clients first.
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

	// Give the server a moment to settle join notifications.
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

	// Allow the server to flush logs, then stop it so the file is finalised.
	time.Sleep(200 * time.Millisecond)
	s.Stop()

	data, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatalf("could not read log file %s: %v", logFile, err)
	}

	content := string(data)
	totalExpected := numSenders * msgsPerSender

	// Count complete log entries; each must match the timestamp format.
	lines := strings.Split(strings.TrimSpace(content), "\n")
	var validLines, msgLines int
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if messageREBonus.MatchString(line) {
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

	// Ensure no garbled lines (a garbled line contains two timestamp markers).
	doubleStamp := regexp.MustCompile(`\[\d{4}-\d{2}-\d{2}.*\[\d{4}-\d{2}-\d{2}`)
	for _, line := range lines {
		if doubleStamp.MatchString(line) {
			t.Errorf("garbled line detected (two timestamps on one line): %q", line)
		}
	}
}
