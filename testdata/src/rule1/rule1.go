package rule1

import (
	"log/slog"

	"go.uber.org/zap"
)

var logger, _ = zap.NewProduction()
var sugar = logger.Sugar()

func bad() {
	slog.Info("Starting server on port 8080")   // want "log message should start with a lowercase letter"
	slog.Error("Failed to connect to database") // want "log message should start with a lowercase letter"

	logger.Info("Starting server on port 8080")  // want "log message should start with a lowercase letter"
	sugar.Error("Failed to connect to database") // want "log message should start with a lowercase letter"
}

func good() {
	slog.Info("starting server on port 8080")
	slog.Error("failed to connect to database")

	logger.Info("starting server on port 8080")
	sugar.Error("failed to connect to database")
}
