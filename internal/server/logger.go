package server

import (
	"bufio"
	"errors"
	"fmt"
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
		var err error
		// Open filename for writing only, appending to it if it exist, creating it if it doesn't.
		file, err = os.OpenFile(filename, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
		if err != nil {
			return nil, fmt.Errorf("NewLogger() error: %v", err)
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
func (l *Logger) Run() error {
	defer l.Stop()

	//  Range over the Logs channel
	// 		Println any string that arrives to the buffered writer.

	logMessage := <- l.Logs
	logBytes := []byte(logMessage)
	_, err := l.writer.Write(logBytes)
	if err != nil {
		return errors.New("logger.Run() failed to write log message to log file")
	}
	// When the Logs channel is closed (by Server.Stop), the range loop ends
	// and the deferred Close() fires.
	return nil
}

// Stop flushes any buffered data and closes the backing file.
// It is called by Run via defer — do NOT call it directly while Run is still
// alive or you risk a double-close.
func (l *Logger) Stop() {
	// The Logs channel should be closed by the sender (i.e, the chat room).
	// https://go.dev/tour/concurrency/4
	l.writer.Flush()
	if l.file != nil {
		l.file.Close()
	}
}
