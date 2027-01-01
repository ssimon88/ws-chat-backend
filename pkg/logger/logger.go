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
	Debug(message ...any)
	Info(message ...any)
	Warn(message ...any)
	Error(message ...any)
	Fatal(message ...any)
}

type logger struct {
	log *zerolog.Logger
}

func New(level string) Interface {
	output := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	output.FormatLevel = func(i any) string {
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

func (l *logger) Debug(messages ...any) { l.msg(zerolog.DebugLevel, messages...) }

func (l *logger) Info(messages ...any) { l.msg(zerolog.InfoLevel, messages...) }

func (l *logger) Warn(messages ...any) { l.msg(zerolog.WarnLevel, messages...) }

func (l *logger) Error(messages ...any) { l.msg(zerolog.ErrorLevel, messages...) }

func (l *logger) Fatal(messages ...any) { l.msg(zerolog.FatalLevel, messages...) }

func (l *logger) msg(level zerolog.Level, messages ...any) {
	if len(messages) == 1 {
		l.log.WithLevel(level).Msg(messages[0].(string))
	} else {
		l.log.WithLevel(level).Msgf(messages[0].(string), messages[1:])
	}
}
