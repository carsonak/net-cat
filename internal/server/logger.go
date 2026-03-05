package server

import (
	"bufio"
	"io"
	"os"
)

// Logger serialises all disk writes through a single goroutine (Run) so that
// concurrent senders never interleave partial lines in the log file.
type Logger struct {
	file   *os.File      // Backing file handle. nil means output is discarded.
	writer *bufio.Writer // Buffered writer layered on top of file for performance.

	// Logs is the inbound channel. Callers send formatted log strings here.
	// The channel is buffered (MaxBufferedMessages) so senders rarely block.
	// The OWNER of the Logger (the Server) is responsible for closing this
	// channel. https://go.dev/tour/concurrency/4
	Logs chan string
}

// NewLogger initialises a Logger that appends to filename.
func NewLogger(filename string) (*Logger, error) {
	var file *os.File
	writer := bufio.NewWriter(io.Discard)

	if len(filename) > 0 {
		file, err := os.OpenFile(filename, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
		if err != nil {
			return nil, err
		}

		writer = bufio.NewWriter(file)
	}

	return &Logger{
		file:   file,
		writer: writer,

		Logs: make(chan string, MaxBufferedMessages),
	}, nil
}

// Run is a writer goroutine for the Logger.
// It must be started with `go logger.Run()` after NewLogger returns.
func (l *Logger) Run() {
	panic("Not Implemented")

	//  defer l.Close()

	//  Range over the Logs channel
	// 		Println any string that arrives to the buffered writer.

	// When the Logs channel is closed (by Server.Stop), the range loop ends
	// and the deferred Close() fires.
}

// Close flushes any buffered data and closes the backing file.
// It is called by Run via defer — do NOT call it directly while Run is still
// alive or you risk a double-close.
func (l *Logger) Close() {
	// The Logs channel should be closed by the sender (i.e, the chat room).
	// https://go.dev/tour/concurrency/4
	l.writer.Flush()
	if l.file != nil {
		l.file.Close()
	}
}
