package logger

import (
	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/zlog"
)

// Err создает поле ошибки для zerolog
func Err(err error) interface{} {
	if err != nil {
		return map[string]interface{}{
			"error": err.Error(),
		}
	}
	return nil
}

// SetupLogger инициализирует логгер в зависимости от окружения
func SetupLogger(env string) zerolog.Logger {

	zlog.Init()

	switch env {
	case "local":
		zlog.Logger = zlog.Logger.Level(zerolog.DebugLevel)
	case "dev":
		zlog.Logger = zlog.Logger.Level(zerolog.DebugLevel)
	case "prod":
		zlog.Logger = zlog.Logger.Level(zerolog.InfoLevel)
	default:
		zlog.Logger = zlog.Logger.Level(zerolog.InfoLevel)
	}

	return zlog.Logger
}
