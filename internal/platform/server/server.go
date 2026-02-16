package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
	"words-factory-example-svc/internal/platform/server/bootstrap"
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
	// Calling registerRouter to register all routes
	if err := s.registerRouter(); err != nil {
		s.setting.Logger.Error("failed to register routers", "error", err)

		return err
	}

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

func (s *Server) registerRouter() error {
	s.mux.Handle(fmt.Sprintf("GET %s", s.setting.Config.GetString("endpoints.action_endpoint")), bootstrap.NewRetrieveSpeech(s.setting.Config, s.setting.Logger))

	return nil
}
