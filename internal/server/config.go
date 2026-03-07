package server

// Config is passed to NewServer to control runtime behaviour.
type Config struct {
	Port string // The port the server listens on. "" = PortDefault ("8989")

	// BONUS: Handle varying max connections.

	// MaxConnections controls how many simultaneous clients the server accepts.
	//   0 - use default (MaxClientsDefault = 10)
	// > 0 - enforce that exact limit
	// < 0 - unlimited ; for load-testing.
	MaxConnections int32

	// BONUS: Save logs to an actual file.

	// LogFile is the path to the file where all chat messages are persisted.
	// When empty, logging is discarded (no file I/O).
	LogFile string
}
