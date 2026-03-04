package server

import (
	"bufio"
	"os"
)

type Logger struct {
	file   *os.File      // Open file backing the writer.
	writer *bufio.Writer // Buffered file writer for performance.

	Logs chan string // All logs to be recorded are sent in via this channel.
}

// NewLogger opens the given file for writing, initialises a buffered writer and
// a buffered channel for receiving logs.
func NewLogger(filename string) (*Logger, error) {
	// Open filename for writing only, appending to it if it exist, creating it if it doesn't.
	file, err := os.OpenFile(filename, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}

	return &Logger{
		file:   file,
		writer: bufio.NewWriter(file),
		Logs:   make(chan string, MaxBufferedMessages),
	}, nil
}

// Run reads logs on the Logs channel and writes them to the file.
// This method should be run as a goroutine.
func (l *Logger) Run() {
	panic("Not Implemented")

	// defer l.Close()

	// In a loop:
	// 1. Read from the Logs channel
	// 2. Write to the file
}

func (l *Logger) Close() {
	// The Logs channel should be closed by the sender (i.e, the chat room).
	// https://go.dev/tour/concurrency/4
	l.writer.Flush()
	l.file.Close()
}
