package combo

import (
	"log/slog"

	"go.uber.org/zap"
)

var logger, _ = zap.NewProduction()
var sugar = logger.Sugar()

func bad() {
	password := "secret123"

	slog.Error("Ошибка подключения!!!")                          // want "log message should contain only english letters and digits, without special characters or emojis"
	slog.Info("Server started!")                                 // want "log message should start with a lowercase letter" "log message should contain only english letters and digits, without special characters or emojis"
	slog.Warn("@arning: something went wrong... 🔥\n" + password) // want "log message should contain only english letters and digits, without special characters or emojis" "log message may contain sensitive data: password"
	slog.Warn("@arning: something went wrong... 🔥\n", password)  // want "log message should contain only english letters and digits, without special characters or emojis" "log message may contain sensitive data: password"

	sugar.Error("Ошибка подключения!!!")                                                  // want "log message should contain only english letters and digits, without special characters or emojis"
	logger.Info("Server started!")                                                        // want "log message should start with a lowercase letter" "log message should contain only english letters and digits, without special characters or emojis"
	logger.Warn("@arning: something went wrong... 🔥\n" + password)                        // want "log message should contain only english letters and digits, without special characters or emojis" "log message may contain sensitive data: password"
	logger.Warn("@arning: something went wrong... 🔥\n", zap.String("password", password)) // want "log message should contain only english letters and digits, without special characters or emojis" "log message may contain sensitive data: password"
}
