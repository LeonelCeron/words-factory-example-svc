package server

import (
	"github.com/spf13/viper"
	"log/slog"
	"net/http"
)

type Setting struct {
	Config *viper.Viper
	Logger *slog.Logger
	Client *http.Client
}
