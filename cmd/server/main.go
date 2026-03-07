package main

import (
	"flag"
	"log"

	"net-cat/internal/server"
)

func GetServerConfig(port string, logfile string) server.Config {
	configurations := server.Config{}
	if len(port) != 0 {
		configurations.Port = port
	} else {
		configurations.Port = server.PortDefault
	}
	if len(logfile) != 0 {
		configurations.LogFile = logfile
	} else {
		configurations.LogFile = server.LogfileDefault
	}

	return configurations
}

func main() {

	// program flags
	port := flag.String("port", "", "the port the server should listen on");
	logfile := flag.String("logfile", "", "the path to log file the program should write logs to")
	flag.Parse();

	configs := GetServerConfig(*port, *logfile)

	s, err := server.NewServer(configs)
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
	defer s.Stop()

	s.Run() // Blocks until Server.Stop() is called externally.
}
