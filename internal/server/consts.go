package server

const (
	// MaxBufferedMessages is the buffer size of a message channel.
	MaxBufferedMessages = 1 << 8
	// MaxClientsDefault is the maximum number of clients connected to the
	// server at a time.
	MaxClientsDefault = 10
	// MaxBufferedClients is the buffer size of a client channel.
	MaxBufferedClients = 32

	CommandPrefix  = '~'
	PortDefault    = "8989"
	LogfileDefault = "../../logs/log_1.txt"
	NamePrompt     = "[ENTER YOUR NAME]: "
	WelcomeMessage = "Welcome to TCP-Chat!\n" +
		"         _nnnn_\n" +
		"        dGGGGMMb\n" +
		"       @p~qp~~qMb\n" +
		"       M|@||@) M|\n" +
		"       @,----.JM|\n" +
		"      JS^\\__/  qKL\n" +
		"     dZP        qKRb\n" +
		"    dZP          qKKb\n" +
		"   fZP            SMMb\n" +
		"   HZM            MMMM\n" +
		"   FqM            MMMM\n" +
		" __| \".        |\\dS\"qML\n" +
		" |    `.       | `' \\Zq\n" +
		"_)      \\.___.,|     .'\n" +
		"\\____   )MMMMMP|   .'\n" +
		"     `-'       `--'"
)
