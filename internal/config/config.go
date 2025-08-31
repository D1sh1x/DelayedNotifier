package config

import (
	"fmt"
	"time"

	"log"

	"github.com/wb-go/wbf/config"
)

// Config представляет структуру конфигурации приложения
type Config struct {
	Env        string     `yaml:"env"`
	Storage    string     `yaml:"storage"`
	HTTPServer HTTPServer `yaml:"http_server"`
	Redis      Redis      `yaml:"redis"`
	RabbitMQ   RabbitMQ   `yaml:"rabbitmq"`
}

// HTTPServer содержит настройки HTTP сервера
type HTTPServer struct {
	Port        string        `yaml:"port"`
	Timeout     time.Duration `yaml:"timeout"`
	IdleTimeout time.Duration `yaml:"idle_timeout"`
}

// Redis содержит настройки Redis
type Redis struct {
	Addr     string `yaml:"addr"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

// RabbitMQ содержит настройки RabbitMQ
type RabbitMQ struct {
	URL      string `yaml:"url"`
	Exchange string `yaml:"exchange"`
	Queue    string `yaml:"queue"`
}

// New создает новый экземпляр конфигурации, загружая данные из файла
func NewConfig() *Config {

	cfg := config.New()

	if err := cfg.Load("./config/config.yaml"); err != nil {
		log.Fatal("Ошибка загрузки конфигурации: " + err.Error())
	}

	appConfig := &Config{}

	appConfig.Env = cfg.GetString("env")
	appConfig.Storage = cfg.GetString("storage")

	appConfig.HTTPServer.Port = cfg.GetString("http_server.port")

	if timeoutStr := cfg.GetString("http_server.timeout"); timeoutStr != "" {
		if timeout, err := time.ParseDuration(timeoutStr); err == nil {
			appConfig.HTTPServer.Timeout = timeout
		}
	}

	if idleTimeoutStr := cfg.GetString("http_server.idle_timeout"); idleTimeoutStr != "" {
		if idleTimeout, err := time.ParseDuration(idleTimeoutStr); err == nil {
			appConfig.HTTPServer.IdleTimeout = idleTimeout
		}
	}

	// Загружаем настройки Redis
	appConfig.Redis.Addr = cfg.GetString("redis.addr")
	appConfig.Redis.Password = cfg.GetString("redis.password")
	appConfig.Redis.DB = 0 // По умолчанию используем DB 0

	// Загружаем настройки RabbitMQ
	appConfig.RabbitMQ.URL = cfg.GetString("rabbitmq.url")
	appConfig.RabbitMQ.Exchange = cfg.GetString("rabbitmq.exchange")
	appConfig.RabbitMQ.Queue = cfg.GetString("rabbitmq.queue")

	fmt.Printf("Загружена конфигурация: Env=%s, Storage=%s, Port=%s\n",
		appConfig.Env, appConfig.Storage, appConfig.HTTPServer.Port)

	return appConfig
}
