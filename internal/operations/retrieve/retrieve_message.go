package retrieve

import (
	"context"
	"fmt"
	"log/slog"
	"words-factory-example-svc/internal/platform/speech"
)

type MessageRetriever interface {
	Retrieve(ctx context.Context, speech SpeechRequest) (Message, error)
}

type Service struct {
	logger   *slog.Logger
	provider speech.Provider
}

func NewService(logger *slog.Logger, provider speech.Provider) *Service {
	return &Service{logger: logger, provider: provider}
}

func (s Service) Retrieve(ctx context.Context, speech SpeechRequest) (Message, error) {

	method, err := s.provider.Get(speech.Method)
	if err != nil {
		s.logger.ErrorContext(ctx, "Error getting method", "method", speech.Message, "err", err)
		return Message{}, err
	}

	res, err := method.Execute(ctx, speech.Message)
	if err != nil {
		s.logger.ErrorContext(ctx, "Error executing method", "method", speech.Message, "err", err)
		return Message{}, err
	}

	return Message{Message: fmt.Sprintf("The speech contains %d, %s", res, speech.Method)}, nil
}
