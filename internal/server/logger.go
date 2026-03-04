package server

import (
	"bufio"
	"os"
)

type Logger struct {
	logs   chan string
	file   *os.File
	writer *bufio.Writer
}

func NewLogger(filename string) (*Logger, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}

	return &Logger{
		logs:   make(chan string, 1<<16),
		file:   file,
		writer: bufio.NewWriter(file),
	}, nil
}
