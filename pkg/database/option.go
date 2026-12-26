package database

type option func(s *server)

func WithURL(url string) option {
	return func(s *server) {
		s.url = url
	}
}

func WithIdleTime(second int) option {
	return func(s *server) {
		s.idletime = second
	}
}

func WithLifetime(second int) option {
	return func(s *server) {
		s.lifetime = second
	}
}

func WithMaxConns(max int) option {
	return func(s *server) {
		s.max = max
	}
}

func WithIdleConns(maxIdle int) option {
	return func(s *server) {
		s.idle = maxIdle
	}
}

func WithTimeout(second int) option {
	return func(s *server) {
		s.timeout = second
	}
}
