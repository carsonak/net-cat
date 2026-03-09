package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"strings"

	"net-cat/internal/server"
)

func ParseArgs(input []string) (server.Config, error) {
	config := server.Config{}

	nonOptions := []string{}

	for _, in := range input {
		if !strings.HasPrefix(in, "--") {
			nonOptions = append(nonOptions, in)
		} else if strings.HasPrefix(in, "--logfile=") {
			config.LogFile = strings.Split(in, "=")[1]
		} else if strings.HasPrefix(in, "--help") || strings.HasPrefix(in, "-h") {
			return server.Config{}, errors.New("help")
		}
	}

	if len(nonOptions) > 1 {
		return server.Config{}, errors.New("[USAGE]: ./TCPChat $port")
	}

	if len(nonOptions) == 1 {
		config.Port = nonOptions[0]
	} else {
		config.Port = server.PortDefault
	}
	return config, nil
}

func PrintHelp() {
	fmt.Println("[USAGE]: ./TCPChat $port")
	os.Exit(1)
}

func main() {

	// program flags
	args := os.Args[1:]

	configs, err := ParseArgs(args)
	if err != nil {
		PrintHelp()
	}

	s, err := server.NewServer(configs)
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
	defer s.Stop()

	s.Run() // Blocks until Server.Stop() is called externally.
}
