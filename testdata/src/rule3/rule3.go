package rule3

import (
	"log/slog"

	"go.uber.org/zap"
)

var logger, _ = zap.NewProduction()
var sugar = logger.Sugar()

func bad() {
	slog.Info("server started! 🚀")                  // want "log message should contain only english letters and digits, without special characters or emojis"
	slog.Error("connection failed!!!")              // want "log message should contain only english letters and digits, without special characters or emojis"
	slog.Warn("warning: something went wrong...\n") // want "log message should contain only english letters and digits, without special characters or emojis"
	slog.Info("service started 🔥")                  // want "log message should contain only english letters and digits, without special characters or emojis"

	logger.Info("server started! 🚀")                  // want "log message should contain only english letters and digits, without special characters or emojis"
	sugar.Error("connection failed!!!")               // want "log message should contain only english letters and digits, without special characters or emojis"
	logger.Warn("warning: something went wrong...\n") // want "log message should contain only english letters and digits, without special characters or emojis"
	logger.Info("service started 🔥")                  // want "log message should contain only english letters and digits, without special characters or emojis"
}

func good() {
	slog.Info("server started")
	slog.Error("connection failed")
	slog.Warn("something went wrong")

	logger.Info("server started")
	logger.Warn("something went wrong")
}
