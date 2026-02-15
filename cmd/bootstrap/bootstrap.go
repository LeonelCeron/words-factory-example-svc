package bootstrap

import (
	"context"
	"github.com/spf13/viper"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"words-factory-example-svc/internal/platform/http/client"
	"words-factory-example-svc/internal/platform/server"
)

func GetViperConfiguration() (config *viper.Viper, err error) {
	config = viper.New()

	// Set up viper to read the config.yaml file
	config.SetConfigName("application") // Config file name without extension
	config.SetConfigType("yaml")        // Config file type
	config.AddConfigPath(".")           // Look for the config.yaml file in the current directory

	// Read the config file
	err = config.ReadInConfig()

	if err != nil {
		log.Fatalf("Error reading config file, %s", err)
		return nil, err
	}

	return config, nil
}

func GetLoggerConfiguration() *slog.Logger {
	// Set up slog logger with JSON handler
	loggerSlog := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     slog.LevelInfo,
		ReplaceAttr: func(gs []string, a slog.Attr) slog.Attr {
			return removeSourceKey(a)
		},
	}))

	return loggerSlog
}

func removeSourceKey(a slog.Attr) slog.Attr {
	if a.Key == slog.SourceKey {
		s := a.Value.Any().(*slog.Source)
		s.File = filepath.Base(s.File)
		s.Function = filepath.Base(s.Function)

		return slog.Any(a.Key, s)
	}

	return a
}

func Run() error {
	// config is used to load configuration from file (yaml)
	config, err := GetViperConfiguration()
	if err != nil {
		return err
	}

	// Get the values, using env variables if present
	owner := config.GetString("owner")
	serverPort := config.GetInt("app.server.port")
	name := config.GetString("app.name")

	logger := GetLoggerConfiguration()

	// Print the configuration values in logs
	logger.Info("Microservice's information", "appName", name, "owner", owner, "serverPort", serverPort)

	httpClient := client.NewHTTPClient()

	serverSetting := &server.Setting{
		Config: config,
		Logger: logger,
		Client: httpClient,
	}

	svc := server.New(serverSetting)

	return svc.Run(context.Background())
}
