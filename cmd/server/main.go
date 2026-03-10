package main

import (
	"fmt"
	"log"
	"os"

	"net-cat/internal/server"
	"net-cat/internal/utils"
)

func PrintHelp() {
	fmt.Println("[USAGE]: ./TCPChat $port")
	os.Exit(1)
}

func main() {
	// program flags
	args := os.Args[1:]

	configs, err := utils.ParseArgs(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	s, err := server.NewServer(configs)
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
	defer s.Stop()

	s.Run() // Blocks until Server.Stop() is called externally.
}
