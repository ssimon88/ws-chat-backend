// Package logger
package logger

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
)

type Interface interface {
	Debug(message string, args ...any)
	Info(message string, args ...any)
	Warn(message string, args ...any)
	Error(message string, args ...any)
	Fatal(message string, args ...any)
}

type logger struct {
	log *zerolog.Logger
}

func New(level string) Interface {
	output := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	output.FormatLevel = func(i interface{}) string {
		return strings.ToUpper(fmt.Sprintf("| %-6s|", i))
	}

	var l zerolog.Level
	switch level {
	case "debug":
		l = zerolog.DebugLevel
	case "info":
		l = zerolog.InfoLevel
	case "warn":
		l = zerolog.WarnLevel
	case "error":
		l = zerolog.ErrorLevel
	case "fatal":
		l = zerolog.FatalLevel
	default:
		l = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(l)

	log := zerolog.New(output).With().Timestamp().Logger()
	return &logger{log: &log}
}

func (l *logger) Debug(message string, args ...any) { l.msg(zerolog.DebugLevel, message, args...) }

func (l *logger) Info(message string, args ...any) { l.msg(zerolog.InfoLevel, message, args...) }

func (l *logger) Warn(message string, args ...any) { l.msg(zerolog.WarnLevel, message, args...) }

func (l *logger) Error(message string, args ...any) { l.msg(zerolog.ErrorLevel, message, args...) }

func (l *logger) Fatal(message string, args ...any) { l.msg(zerolog.FatalLevel, message, args...) }

func (l *logger) msg(level zerolog.Level, message string, args ...any) {
	if len(args) == 0 {
		l.log.WithLevel(level).Msg(message)
	} else {
		l.log.WithLevel(level).Msgf(message, args...)
	}
}
