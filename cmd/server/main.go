package main

import (
	"fmt"
	"log"
	"os"

	"net-cat/internal/server"
	"net-cat/internal/utils"
)

<<<<<<< HEAD
<<<<<<< HEAD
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

=======
>>>>>>> bcf2384 (Refactor: Added better error handling and the max-connections option to ParseArgs)
func PrintHelp() {
	fmt.Println("[USAGE]: ./TCPChat $port")
	os.Exit(1)
=======
func printHelp() {
	helpMessage := `Usage: %s [OPTIONS] [PORT]

Run TCP-Chat server that facilitates sending of messages between clients and "chat rooms".
PORT is the TCP port to listen on, if PORT is omitted, defaults to %s.

Options:
  -h, --help                      Show this help message and exit
      --logfile FILE              Write chat logs to FILE
      --max-connections N         Set max concurrent clients (default: %d, negative numbers means unlimited)

Examples:
  %s
  %s 2525
  %s --logfile chat.log --max-connections 32 2525
`

	fmt.Fprintf(os.Stderr, helpMessage, os.Args[0], server.PortDefault, server.MaxClientsDefault, os.Args[0], os.Args[0], os.Args[0])
>>>>>>> a102ce8 (Refactor: Changed PrintHelp to print more verbose help message)
}

func main() {
	args := os.Args[1:]
	configs, err := utils.ParseArgs(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		if configs.PrintHelp {
			printHelp()
		}

		os.Exit(1)
	}

	if configs.PrintHelp {
		printHelp()
		return
	}

	s, err := server.NewServer(configs)
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
	defer s.Stop()

	s.Run() // Blocks until Server.Stop() is called externally.
}
