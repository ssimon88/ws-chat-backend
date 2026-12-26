// Package database
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/ssimon88/ws-chat-backend/pkg/logger"
	"golang.org/x/sync/errgroup"
)

type server struct {
	url string

	idletime int
	lifetime int
	max      int
	idle     int

	timeout int

	eg     *errgroup.Group
	notify chan error

	parentCtx context.Context
	log       logger.Interface
	DB        *sql.DB
}

const (
	defaultURL          = "postgresql://postgres:@localhost:5432/ws_chat?sslmode=disable"
	defaultIdleTime     = 60  // second
	defaultLifetime     = 300 // second
	defaultMaxOpenConns = 100
	defaultMaxIdleConns = 100
	defaultTimeout      = 2 // second
)

func New(parentCtx context.Context, log logger.Interface, opts ...option) (*server, error) {
	s := server{
		url: defaultURL,

		idletime: defaultIdleTime,
		lifetime: defaultLifetime,
		max:      defaultMaxOpenConns,
		idle:     defaultMaxIdleConns,

		timeout: defaultTimeout,

		notify: make(chan error, 1),

		parentCtx: parentCtx,
		log:       log,
	}

	for _, opt := range opts {
		opt(&s)
	}

	var err error

	s.DB, err = sql.Open("pgx", s.url)
	if err != nil {
		return nil, fmt.Errorf("database - New - Open: %w", err)
	}

	s.DB.SetConnMaxIdleTime(time.Duration(s.idletime) * time.Second)
	s.DB.SetConnMaxLifetime(time.Duration(s.lifetime) * time.Second)
	s.DB.SetMaxOpenConns(s.max)
	s.DB.SetMaxIdleConns(s.idle)

	s.eg, _ = errgroup.WithContext(context.Background())

	return &s, nil
}

func (s *server) Connect() {
	s.eg.Go(func() error {
		for {
			s.log.Info("database - Connect - PingContext: trying to connect")
			pingCtx, cancel := context.WithCancel(context.Background())

			err := s.DB.PingContext(pingCtx)
			cancel()

			if err == nil {
				s.log.Info("database - Connect - PingContext: success to connect")
				return nil
			}

			time.Sleep(time.Duration(s.timeout) * time.Second)

			select {
			case <-s.parentCtx.Done():
				s.log.Info("database - Connect - PingContext: stop trying connect")
				s.notify <- err
				close(s.notify)
				return err
			case <-pingCtx.Done():
			}

		}
	})
}

func (s *server) Disconnect() error {
	var discconectErrors []error

	if err := s.DB.Close(); err != nil {
		discconectErrors = append(discconectErrors, err)
	}

	if err := s.eg.Wait(); err != nil {
		discconectErrors = append(discconectErrors, err)
	}

	return errors.Join(discconectErrors...)
}

func (s *server) Notify() <-chan error {
	return s.notify
}
