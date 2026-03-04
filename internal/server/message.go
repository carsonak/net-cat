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

	// [2020-01-20 15:48:41][client.name]:[client.message]
}

func (m *Message) LogFormat() string {
	panic("Not Implemented")

	// [roomName][2020-01-20 15:48:41][client.name]:[client.message]
}
