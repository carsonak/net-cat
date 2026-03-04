package server

type Server struct { /* unexported fields */
}

func New(port string, cfg Config) (*Server, error)

func (s *Server) Addr() string

func (s *Server) Stop()
