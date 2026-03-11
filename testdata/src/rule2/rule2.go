package rule2

import (
	"log/slog"

	"go.uber.org/zap"
)

var logger, _ = zap.NewProduction()
var sugar = logger.Sugar()

func bad() {
	slog.Info("запуск сервера")                    // want "log message should contain only english letters and digits, without special characters or emojis"
	slog.Error("ошибка подключения к базе данных") // want "log message should contain only english letters and digits, without special characters or emojis"

	logger.Info("запуск сервера")                   // want "log message should contain only english letters and digits, without special characters or emojis"
	sugar.Error("ошибка подключения к базе данных") // want "log message should contain only english letters and digits, without special characters or emojis"
}

func good() {
	slog.Info("server started")
	slog.Error("failed to connect to database")

	logger.Info("server started")
	sugar.Error("failed to connect to database")
}
