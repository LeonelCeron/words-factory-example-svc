package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type Server struct {
	setting *Setting
	mux     *http.ServeMux
}

func New(setting *Setting) Server {
	r := http.NewServeMux()

	return Server{
		setting: setting,
		mux:     r,
	}
}

func (s *Server) Run(ctx context.Context) error {
	port := s.setting.Config.GetString("app.server.port")
	readTimeout := s.setting.Config.GetDuration("app.server.readTimeout")
	writeTimeout := s.setting.Config.GetDuration("app.server.writeTimeout")
	idleTimeout := s.setting.Config.GetDuration("app.server.idleTimeout")
	serverAddress := fmt.Sprintf(":%s", port)

	server := &http.Server{
		Addr:         serverAddress,
		Handler:      s.mux,
		ReadTimeout:  readTimeout * time.Second,
		WriteTimeout: writeTimeout * time.Second,
		IdleTimeout:  idleTimeout * time.Second,
	}

	s.setting.Logger.InfoContext(ctx, "HTTP server listening", "serverAddress", serverAddress)
	// Starting HTTP server
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		s.setting.Logger.ErrorContext(ctx, "server error", "error", err)
	}

	s.setting.Logger.Info("Server stopped with gracefully")

	return nil
}
