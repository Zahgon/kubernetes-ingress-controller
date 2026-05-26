package logging

import (
	"io"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// logr does not use semantic log types. Logs are either informational or error messages with arbitrary verbosity,
// though errors print regardless of the verbosity (though ensuring this is left up to the implementation--logr
// interfaces only set the level; they do not filter lines). Only levels above the base info level have meaning.
// The error and warn levels here are effectively just placeholders.

const (
	// ErrorLevel is the logr verbosity level for errors.
	ErrorLevel = 0

	// WarnLevel is the logr verbosity level for warnings.
	WarnLevel = 0

	// InfoLevel is the logr verbosity level for info logs.
	InfoLevel = 0

	// DebugLevel is the logr verbosity level for debug logs.
	DebugLevel = 1

	// TraceLevel is the logr verbosity level for trace logs.
	TraceLevel = 2
)

// similar to the above, these are squashed for levels info and higher. assumptions by other libraries don't easily
// allow differentiation between info and warn.

var zapLevels = map[string]zapcore.Level{
	"error": zap.ErrorLevel,
	"info":  zap.InfoLevel,
	"debug": zap.DebugLevel,
	// zap has no stock trace level, but does accept it for filtering if you define your own
	"trace": zapcore.Level(-2),
}

func makeLogger(level string, formatter string, output io.Writer) (*zap.Logger, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// note that zapr flips the sign of Info V-levels, so V(2) results in lvl=-2 here

func getZapLevel(level string) (zapcore.Level, error) {
	_ = "STUB: not implemented"
	return *new(zapcore.Level), nil
}

func GetZapEncoding(typ string) (zapcore.Encoder, error) {
	_ = "STUB: not implemented"
	return *new(zapcore.Encoder), nil
}
