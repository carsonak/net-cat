package server

import "fmt"
import "time"

type Message struct {
	sender    *Client
	message   string
	timeStamp time.Time
	roomName  string
}

func (m *Message) ChatFormat() string {
	// panic("Not Implemented")

	// [2020-01-20 15:48:41][client.name]:[client.message]
	formattedTimeStamp := m.timeStamp.Format("2006-01-02 15:04:05");
	formattedChat := fmt.Sprintf("[%s] [%s] : [%s]", formattedTimeStamp, m.sender.name, m.message);
	return formattedChat
}

func (m *Message) LogFormat() string {
	// [roomName][2020-01-20 15:48:41][client.name]:[client.message]

	var formatedTimeStamp = m.timeStamp.Format("2006-01-02 15:04:05");
	formattedLog := fmt.Sprintf("[%s] : [%s] : [%s] : [%s]", m.roomName, formatedTimeStamp, m.sender.name, m.message)
	return formattedLog
}
