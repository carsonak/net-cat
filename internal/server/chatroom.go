package server

import (
	"fmt"
	"log"
	"strings"
)

type empty struct{} // for memory optimazation

type ChatRoom struct {
	name     string            // name of the current ChatRoom.
	chatters map[*Client]empty // map of clients in the ChatRoom for fast lookup times.
	history  []string          // list of past messages sent to the ChatRoom.
	logger   *Logger

	Register   chan *Client // the server sends clients who want to join the room here.
	Unregister chan *Client // clients to be removed from the chatroom are sent here.
	Broadcast  chan Message // all clients send their messages to this channel.
}

func NewChatRoom(name string, maxConnections int32, logger *Logger) *ChatRoom {
	if maxConnections < MaxClientsDefault {
		maxConnections = MaxClientsDefault
	}

	return &ChatRoom{
		name:     name,
		logger:   logger,
		chatters: make(map[*Client]empty),

		Register:   make(chan *Client, maxConnections),
		Unregister: make(chan *Client, maxConnections),
		Broadcast:  make(chan Message, MaxBufferedMessages),
	}
}

// Run listens to the register, unregister and broadcast channels continously
func (cr *ChatRoom) Run(s *Server) {
	defer cr.terminate(s)

	for {
		select {

		case newClient := <-cr.Register:
			// send new client the welcome message and prompt for name
			newClient.Receive <- WelcomeMessage
			newClient.Receive <- NamePrompt
			// update newClient with their name
			name, err := newClient.Reader.ReadString('\n')
			if err != nil {
				log.Println("Failed to read from client connection:", err)
				newClient.conn.Close()
				continue
			}

			newClient.name = strings.TrimSpace(name)
			// add client to the list of chatters
			cr.chatters[newClient] = empty{}

			// send history to the clients receive channel
			for _, msg := range cr.history {
				newClient.Receive <- msg
			}

			// broadcast client has joined
			joinMsg := fmt.Sprintf("%s has joined the chat", newClient.name)
			cr.Broadcast <- Message{sender: nil, message: joinMsg}

			// go func(c *Client) {
			// 	for msg := range c.Receive {
			// 		fmt.Fprintln(c.conn, msg)
			// 	}
			// }(newClient)

		case toRemove := <-cr.Unregister:
			// drop client from the chat room
			if _, ok := cr.chatters[toRemove]; ok {
				delete(cr.chatters, toRemove)
				close(toRemove.Receive)

				// broadcast client has left the chat room
				leaveMsg := fmt.Sprintf("%s has left the chat", toRemove.name)
				cr.Broadcast <- Message{sender: nil, message: leaveMsg}

			}
		case newMessage := <-cr.Broadcast:
			// ignore empty messsages
			if strings.TrimSpace(newMessage.message) == "" {
				continue
			}

			// append message to history
			entry := fmt.Sprintf("%s:%s", newMessage.sender.name, newMessage.message)
			if newMessage.sender != nil {
				cr.history = append(cr.history, entry)
			}

			// send message to logs channel
			if cr.logger != nil {
				// Logger.Logs is a channel; send the formatted entry to it.
				cr.logger.Logs <- entry
			}

			// broadcast message to everyone else except sender
			for client := range cr.chatters {
				if client != newMessage.sender {
					client.Receive <- fmt.Sprintf("%s:%s", newMessage.sender.name, newMessage.message)
				}
			}
		}
	}
}

// DropClient
func (cr *ChatRoom) dropClient(client *Client) {
	panic("Not Implemented")

	// delete client from chatters list
	// close close the client's receive channel
	// https://go.dev/tour/concurrency/4
}

func (cr *ChatRoom) terminate(s *Server) {
	panic("Not implemented")

	// Safely kick all chatroom members from the room.
	// Safely remove this room from the list of rooms in the server.
}
