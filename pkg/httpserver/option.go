package httpserver

type option func(s *server)

func WithName(name string) option {
	return func(s *server) {
		s.name = name
	}
}

func WithHost(host string) option {
	return func(s *server) {
		s.host = host
	}
}

func WithPort(port string) option {
	return func(s *server) {
		s.port = port
	}
}

func WithShutdownTimeout(second int) option {
	return func(s *server) {
		s.timeout = second
	}
}
