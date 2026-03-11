package rule4

import (
	"log/slog"

	"go.uber.org/zap"
)

var logger, _ = zap.NewProduction()
var sugar = logger.Sugar()

func bad() {
	password := "secret123"
	apiKey := "apikey-123"
	token := "token-xyz"

	slog.Info("user password " + password) // want "log message may contain sensitive data: password"
	slog.Debug("apikey" + apiKey)          // want "log message may contain sensitive data: apikey"
	slog.Info("token " + token)            // want "log message may contain sensitive data: token"
	slog.Info("login attempt",
		"user", "admin",
		"password", password, // want "log message may contain sensitive data: password"
	)

	logger.Info("user password " + password) // want "log message may contain sensitive data: password"
	sugar.Debug("apikey" + apiKey)           // want "log message may contain sensitive data: apikey"
	logger.Info("token " + token)            // want "log message may contain sensitive data: token"
	logger.Info("login attempt",
		zap.String("user", "admin"),
		zap.String("password", password), // want "log message may contain sensitive data: password"
	)
	sugar.Infow("login attempt",
		"user", "admin",
		"password", password, // want "log message may contain sensitive data: password"
	)
}

func good() {
	slog.Info("user password was hashed")
	slog.Debug("apikey was used")
	slog.Info("token")
	slog.Info("login attempt",
		"user", "admin")

	logger.Info("user password was hashed")
	logger.Debug("apikey was used")
	logger.Info("token")
	logger.Info("login attempt",
		zap.String("user", "admin"),
	)
}
