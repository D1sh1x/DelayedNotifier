package factory

import (
	appServices "notification/internal/application/services"
	"notification/internal/config"
	domainRepos "notification/internal/domain/repositories"
	domainServices "notification/internal/domain/services"
	"notification/internal/infrastructure/queue"
	infraRepos "notification/internal/infrastructure/repositories"

	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/rabbitmq"
	"github.com/wb-go/wbf/redis"
)

// DependencyFactory создает и настраивает все зависимости приложения
type DependencyFactory struct {
	cfg *config.Config
	log *zerolog.Logger
}

func NewDependencyFactory(cfg *config.Config, log *zerolog.Logger) *DependencyFactory {
	return &DependencyFactory{
		cfg: cfg,
		log: log,
	}
}

// CreateRedisClient создает клиент Redis
func (f *DependencyFactory) CreateRedisClient() *redis.Client {
	client := redis.New(f.cfg.Redis.Addr, f.cfg.Redis.Password, f.cfg.Redis.DB)
	f.log.Info().Str("addr", f.cfg.Redis.Addr).Msg("Redis клиент создан")
	return client
}

// CreateRabbitMQConnection создает подключение к RabbitMQ
func (f *DependencyFactory) CreateRabbitMQConnection() (*rabbitmq.Connection, error) {
	conn, err := rabbitmq.Connect(f.cfg.RabbitMQ.URL, 3, 5)
	if err != nil {
		f.log.Error().Err(err).Str("url", f.cfg.RabbitMQ.URL).Msg("Ошибка подключения к RabbitMQ")
		return nil, err
	}

	f.log.Info().Str("url", f.cfg.RabbitMQ.URL).Msg("Подключение к RabbitMQ установлено")
	return conn, nil
}

// CreateRabbitMQPublisher создает publisher для RabbitMQ
func (f *DependencyFactory) CreateRabbitMQPublisher(conn *rabbitmq.Connection) *rabbitmq.Publisher {
	ch, err := conn.Channel()
	if err != nil {
		f.log.Error().Err(err).Msg("Ошибка создания канала RabbitMQ")
		return nil
	}

	publisher := rabbitmq.NewPublisher(ch, f.cfg.RabbitMQ.Exchange)
	f.log.Info().Str("exchange", f.cfg.RabbitMQ.Exchange).Msg("RabbitMQ publisher создан")
	return publisher
}

// CreateRabbitMQConsumer создает consumer для RabbitMQ
func (f *DependencyFactory) CreateRabbitMQConsumer(conn *rabbitmq.Connection) *rabbitmq.Consumer {
	ch, err := conn.Channel()
	if err != nil {
		f.log.Error().Err(err).Msg("Ошибка создания канала RabbitMQ")
		return nil
	}

	config := rabbitmq.NewConsumerConfig(f.cfg.RabbitMQ.Queue)
	consumer := rabbitmq.NewConsumer(ch, config)
	f.log.Info().Str("queue", f.cfg.RabbitMQ.Queue).Msg("RabbitMQ consumer создан")
	return consumer
}

// CreateNotificationRepository создает репозиторий уведомлений
func (f *DependencyFactory) CreateNotificationRepository() domainRepos.NotificationRepository {
	redisClient := f.CreateRedisClient()
	return infraRepos.NewRedisNotificationRepository(redisClient, f.log)
}

// CreateRabbitMQService создает сервис для работы с RabbitMQ
func (f *DependencyFactory) CreateRabbitMQService() *queue.RabbitMQService {
	conn, err := f.CreateRabbitMQConnection()
	if err != nil {
		f.log.Error().Err(err).Msg("Не удалось создать RabbitMQ сервис")
		return nil
	}

	publisher := f.CreateRabbitMQPublisher(conn)
	consumer := f.CreateRabbitMQConsumer(conn)

	return queue.NewRabbitMQService(publisher, consumer, f.log)
}

// CreateNotificationService создает сервис уведомлений
func (f *DependencyFactory) CreateNotificationService() domainServices.NotificationService {
	repo := f.CreateNotificationRepository()
	queueService := f.CreateRabbitMQService()

	return appServices.NewNotificationService(repo, queueService, f.log)
}
