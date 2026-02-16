package bootstrap

import (
	"github.com/spf13/viper"
	"log/slog"
	"net/http"
	"words-factory-example-svc/internal/operations/retrieve"
	"words-factory-example-svc/internal/platform/rest/retrievehdl"
	"words-factory-example-svc/internal/platform/speech"
)

func NewRetrieveSpeech(config *viper.Viper, logger *slog.Logger) http.Handler {
	// Build factory -  Provider
	wordsQuantity, _ := speech.NewWordsQuantity(config.GetString("speech_regex.wordsQuantity"))
	paymentMap := map[string]speech.Processor{
		config.GetString("speech_options.wordsQuantity"): wordsQuantity,
	}

	provider := speech.NewFactory(paymentMap)
	// Service
	retrieveSvc := retrieve.NewService(logger, provider)

	// handler
	retrieveHandler := retrievehdl.NewHandler(logger, retrieveSvc)

	return retrieveHandler
}
