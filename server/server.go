package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	"net-cat/internal/server"
)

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
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	s, err := server.New(configs)
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
	defer s.Close()

	log.Println("Listening on the port :" + configs.Port)

	for {
		conn, err := s.Accept()
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}

		log.Println("New client connected:", conn.RemoteAddr())
		go s.HandleConnection(conn)
	}
}
