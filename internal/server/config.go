package server

// Config is passed to NewServer to control runtime behaviour.
// The zero value of Config starts a server with sensible defaults
// {port 8989, 10-connection cap, no log file}.
type Config struct {
	Port string // The port the server listens on. "" = PortDefault ("8989")

	// BONUS
	// MaxConnections controls how many simultaneous clients the server accepts.
	//   0 - use default (MaxClientsDefault = 10)
	// > 0 - enforce that exact limit
	// < 0 - unlimited (no cap is applied); for load-testing.
	MaxConnections int32
	// BONUS
	// LogFile is the path to the file where all chat messages are persisted.
	// When empty, logging is discarded (no file I/O).
	LogFile string
}
