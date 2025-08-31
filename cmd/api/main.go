// @title Notification Service API
// @version 1.0
// @description Сервис отложенных уведомлений с поддержкой Redis и RabbitMQ
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
package main

import (
	"context"
	"notification/internal/config"
	"notification/internal/presentation"
	"notification/pkg/logger"
	"os"
	"os/signal"
	"syscall"
)

// @Summary Запуск сервиса уведомлений
// @Description Основная функция для запуска сервиса отложенных уведомлений
// @Tags system
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Router / [get]
func main() {
	config := config.NewConfig()
	log := logger.SetupLogger(config.Env)

	log.Info().Msg("Приложение запущено")

	log.Info().
		Str("env", config.Env).
		Str("port", config.HTTPServer.Port).
		Msg("Конфигурация загружена")

	if config.Storage == "" {
		log.Warn().Msg("Хранилище не настроено")
	}

	server := presentation.NewServer(config, &log)

	go func() {
		log.Info().Str("port", config.HTTPServer.Port).Msg("Сервер запускается")
		if err := server.Start(); err != nil {
			log.Fatal().Err(err).Msg("Ошибка запуска сервера")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Получен сигнал завершения, останавливаем сервер...")

	ctx, cancel := context.WithTimeout(context.Background(), config.HTTPServer.Timeout)
	defer cancel()

	if err := server.Stop(ctx); err != nil {
		log.Error().Err(err).Msg("Ошибка при остановке сервера")
	}

	log.Info().Msg("Сервер остановлен")
}
