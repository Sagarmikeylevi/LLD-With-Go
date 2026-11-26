package httpserver

import (
	"fmt"
	"time"
)

type Option func(*Server) error

func WithPort(port int) Option {
	return func(s *Server) error {
		if port < 1 || port > 65535 {
			return fmt.Errorf("invalid port: %d", port)
		}

		s.port = port
		return nil
	}
}

func WithTimeout(timeout time.Duration) Option {
	return func(s *Server) error {
		if timeout <= 0 {
			return fmt.Errorf("timeout must be greater than 0")
		}

		s.timeout = timeout
		return nil
	}
}

func WithMaxConns(connCount int) Option {
	return func(s *Server) error {
		if connCount <= 0 {
			return fmt.Errorf("invalid connection count: %d", connCount)
		}

		s.maxConns = connCount
		return nil
	}
}

func WithReadOnly() Option {
	return func(s *Server) error {
		s.readOnly = true
		return nil
	}
}
