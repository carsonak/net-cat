package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"

	"net-cat/internal/server"
)

func ParseArgs(args []string) (server.Config, error)

func main() {
	port := server.PortDefault

	if len(os.Args) == 2 {
		port = os.Args[1]
	} else if len(os.Args) > 2 {
		fmt.Println("[USAGE]: ./TCPChat $port")
		return
	}

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatal("Error starting server:", err)
	}
	defer listener.Close()
	fmt.Println("Listening on the port :" + port)

	connections := map[net.Conn]string{}

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Error accepting connection:", err)
			continue
		}

		fmt.Println("New client connected:", conn.RemoteAddr())
		go handleConnection(connections, conn)
	}
}

func handleConnection(connections map[net.Conn]string, conn net.Conn) {
	defer conn.Close()

	logo := "Hey you Welcome to TCP-Chat!\n" +
		"    _nnnn_\n" +
		"    dGGGGMMb\n" +
		"   @p~qp~~qMb\n" +
		"   M|@||@) M|\n" +
		"   @,----.JM|\n" +
		"  JS^\\__/  qKL\n" +
		" dZP        qKRb\n" +
		"dZP          qKKb\n" +
		"fZP            SMMb\n" +
		"HZM            MMMM\n" +
		"FqM            MMMM\n" +
		" | \".        |\\dS\"qML\n" +
		"|    `.        | `' \\Zq\n" +
		"_)      \\.___.,|     .'\n" +
		"\\____   )MMMMMP|   .'\n" +
		"      `-'       `--'\n"

	fmt.Fprintln(conn, logo)
	fmt.Fprint(conn, "Enter your name: ")

	reader := bufio.NewReader(conn)
	name, err := reader.ReadString('\n')
	if err != nil {
		return
	}

	name = strings.TrimSpace(name)
	connections[conn] = name
	printToAll(connections, conn, fmt.Sprintf("%s Has joined our chat!\n", name))

	for message, err := reader.ReadString('\n'); err == nil; message, err = reader.ReadString('\n') {
		if err != nil {
			log.Println("Error reading message:", err)
			return
		}

		message = strings.TrimSpace(message)
		if message == "exit" {
			printToAll(connections, conn, fmt.Sprintf("%s has left the chat.\n", name))
			break
		}

		printToAll(connections, conn, fmt.Sprintf("%s: %s\n", name, message))
	}
}

func printToAll(connections map[net.Conn]string, except net.Conn, message string) {
	for conn := range connections {
		if conn == except {
			continue
		}

		log.SetOutput(conn)
		log.Print(message)
	}
}
