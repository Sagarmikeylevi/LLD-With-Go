package httpserver

import "time"

type Server struct {
	host     string
	port     int
	timeout  time.Duration
	maxConns int
	readOnly bool
}

func NewServer(host string, opts ...Option) (*Server, error) {
	server := &Server{
		host:     host,
		port:     8000,
		timeout:  15 * time.Second,
		maxConns: 10,
		readOnly: false,
	}

	for _, opt := range opts {
		err := opt(server)
		if err != nil {
			return nil, err
		}
	}

	return server, nil
}

func (s Server) Port() int {
	return s.port
}

func (s Server) Timeout() time.Duration {
	return s.timeout
}

func (s Server) MaxConns() int {
	return s.maxConns
}

func (s Server) IsReadOnly() bool {
	return s.readOnly
}
