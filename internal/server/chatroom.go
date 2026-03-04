package server

type empty struct{}

type ChatRoom struct {
	name     string
	chatters map[*Client]empty
	history  []string

	logger     chan Message
	Register   chan *Client
	unregister chan *Client
	broadcast  chan Message
}

func NewChatRoom(maxConnections int) *ChatRoom {
	return &ChatRoom{
		Register:   make(chan *Client, maxConnections),
		unregister: make(chan *Client, maxConnections),
		broadcast:  make(chan Message, 1024),
		logger:     make(chan Message, 1024),
	}
}

func (cr *ChatRoom) Run() {
	select {
	case newClient := <-cr.Register:
		_ = newClient
		// add client to cr.chatters

		// fmt.Fprintln(conn, WelcomeMessage)
		// fmt.Fprint(conn, NamePrompt)
		// 	name, err := newClient.reader.ReadString('\n') // reads the users name
		// if err != nil {
		// 	return nil, err
		// }

		// newClient.name = strings.TrimSpace(name)                           // maps the tcp connection to the users name
		// newClient.room.broadcast <- fmt.Sprintf("%s Has joined our chat!\n", name) // broadcasts to all users that a new user has joined the chat

		// send history to newClient.Receive
		// broadcast
	case toRemove := <-cr.unregister:
		_ = toRemove
		// delete from chatters
		// close toRemove.Receive
		// broadcast
	case newMessage := <-cr.broadcast:
		_ = newMessage
		// append to history
		// broadcast to everyone except sender
	}
}
