package server

import "time"

type Message struct {
	sender    *Client
	message   string
	timeStamp time.Time
	roomName  string
}

func (m *Message) ChatFormat() string {
	panic("Not Implemented")
}

func (m *Message) LogFormat() string {
	panic("Not Implemented")
}
