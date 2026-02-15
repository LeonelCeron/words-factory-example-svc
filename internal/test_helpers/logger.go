package test_helpers

import (
	"log/slog"
	"os"
	"path/filepath"
	"sync"
)

var (
	logger *slog.Logger
	once   sync.Once
)

func NewTestLogger() *slog.Logger {
	once.Do(func() {
		// Set up slog logger with JSON handler
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			AddSource: true,
			Level:     slog.LevelInfo,
			ReplaceAttr: func(gs []string, a slog.Attr) slog.Attr {
				if a.Key == slog.SourceKey {
					s := a.Value.Any().(*slog.Source)
					s.File = filepath.Base(s.File)
					s.Function = filepath.Base(s.Function)

					return slog.Any(a.Key, s)
				}

				return a
			},
		}))
	})

	return logger
}
