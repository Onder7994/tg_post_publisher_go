package logger

import (
	"os"
	"time"

	"github.com/rs/zerolog"
)

type Logger = zerolog.Logger

func NewJSON(name string) *Logger {
	l := zerolog.New(os.Stdout).
		With().
		Timestamp().
		Caller().
		Str("logger", name).
		Logger()

	zerolog.TimeFieldFormat = time.RFC3339Nano
	return &l
}
