package server

const (
	MaxBufferedMessages = 1 << 8
	MaxClientsDefault   = 10
	MaxBufferedClients  = 8

	CommandPrefix  = '~'
	PortDefault    = "8989"
	LogfileDefault = "../../logs/log_1.txt"
	NamePrompt     = "[ENTER YOUR NAME]: "
	WelcomeMessage = "Hey you Welcome to TCP-Chat!\n" +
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
		"      `-'       `--'"
)
