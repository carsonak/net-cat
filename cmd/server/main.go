package main

import (
	"errors"
	"log"
	"os"

	"net-cat/internal/server"
)

// ParseArgs processes all command line options and arguments into a Config struct.
func ParseArgs(args []string) (server.Config, error) {
	if len(args) > 1 {
		return server.Config{}, errors.New("[USAGE]: ./TCPChat $port")
	}

	configs := server.Config{Port: server.PortDefault}

	if len(args) == 1 {
		configs.Port = args[0]
	}

	return configs, nil
}

func main() {
	configs, err := ParseArgs(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}

	s, err := server.NewServer(configs)
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
	defer s.Stop()

	s.Run() // Blocks until Server.Stop() is called externally.
}
