// Package httpserver
package httpserver

import (
	"context"
	"errors"
	"net"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/ssimon88/ws-chat-backend/pkg/logger"
	"golang.org/x/sync/errgroup"
)

type server struct {
	App *fiber.App

	name    string
	host    string
	port    string
	address string
	timeout int

	log    logger.Interface
	notify chan error
	eg     *errgroup.Group
}

const (
	defaultName = "ws_chat"
	defaultHost = "127.0.0.1"
	defaultPort = "8888"

	defaultTimeout = 15 // second
)

func New(log logger.Interface, opts ...option) *server {
	s := &server{
		name:    defaultName,
		host:    defaultHost,
		port:    defaultPort,
		timeout: defaultTimeout,

		log:    log,
		notify: make(chan error, 1),
	}

	for _, opt := range opts {
		opt(s)
	}

	s.address = net.JoinHostPort(s.host, s.port)

	s.App = fiber.New(fiber.Config{
		AppName: s.name,
	})

	s.eg, _ = errgroup.WithContext(context.Background())
	s.eg.SetLimit(1)

	return s
}

func (s *server) Start() {
	s.eg.Go(func() error {
		if err := s.App.Listen(s.address, fiber.ListenConfig{
			DisableStartupMessage: true,
		}); err != nil {
			s.notify <- err
			close(s.notify)
			return err
		}

		return nil
	})

	s.log.Info("httpserver - Start - http server is running %s", s.address)
}

func (s *server) Shutdown() error {
	var shutdownErrors []error

	if err := s.App.ShutdownWithTimeout(time.Duration(s.timeout) * time.Second); err != nil {
		shutdownErrors = append(shutdownErrors, err)
	}

	if err := s.eg.Wait(); err != nil {
		shutdownErrors = append(shutdownErrors, err)
	}

	return errors.Join(shutdownErrors...)
}

func (s *server) Notify() <-chan error {
	return s.notify
}
