package server

type Config struct {
	Port           string // The port the server listens on. "" = DefaultPort
	MaxConnections int32  // Number of client connections the server accepts. 0 = unlimited
	LogFile        string // File to store logs in. "" = no file logging
}
