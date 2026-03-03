package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

func main() {
	port := "8989"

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
	name, err := reader.ReadString('\n') // reads the users name
	if err != nil {
		return
	}

	name = strings.TrimSpace(name)
	connections[conn] = name                                                      // maps the tcp connection to the users name
	printToAll(connections, conn, fmt.Sprintf("%s Has joined our chat!\n", name)) // broadcasts to all users that a new user has joined the chat

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			printToAll(connections, conn,
				fmt.Sprintf("%s has left the chat.\n", name))
			delete(connections, conn)
			return
		}

		message = strings.TrimSpace(message)

		if message == "" {
			continue
		}

		if message == "exit" {
			printToAll(connections, conn, fmt.Sprintf("%s has left the chat.\n", name))
			delete(connections, conn)
			return
		}

		printToAll(connections, conn, fmt.Sprintf("%s: %s\n", name, message))
	}
}

func printToAll(connections map[net.Conn]string, sender net.Conn, message string) {
	for conn := range connections {
		if conn == sender {
			continue
		}

		log.SetOutput(conn)
		log.Print(message)
	}
}
