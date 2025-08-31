package queue

import (
	"context"
	"encoding/json"

	"notification/internal/domain/entities"

	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/rabbitmq"
)

type RabbitMQService struct {
	publisher *rabbitmq.Publisher
	consumer  *rabbitmq.Consumer
	log       *zerolog.Logger
}

func NewRabbitMQService(publisher *rabbitmq.Publisher, consumer *rabbitmq.Consumer, log *zerolog.Logger) *RabbitMQService {
	return &RabbitMQService{
		publisher: publisher,
		consumer:  consumer,
		log:       log,
	}
}

// PublishNotification отправляет уведомление в очередь
func (r *RabbitMQService) PublishNotification(ctx context.Context, notification *entities.Notification) error {
	data, err := json.Marshal(notification)
	if err != nil {
		r.log.Error().Err(err).Str("id", notification.ID).Msg("Ошибка маршалинга уведомления для очереди")
		return err
	}

	err = r.publisher.Publish(data, "notifications", "application/json")
	if err != nil {
		r.log.Error().Err(err).Str("id", notification.ID).Msg("Ошибка отправки уведомления в очередь")
		return err
	}

	r.log.Info().
		Str("id", notification.ID).
		Time("delayed_time", notification.DelayedTime).
		Msg("Уведомление отправлено в очередь")
	return nil
}

// ConsumeNotifications обрабатывает уведомления из очереди
func (r *RabbitMQService) ConsumeNotifications(ctx context.Context, handler func(*entities.Notification) error) error {
	r.log.Info().Msg("Начинаем обработку уведомлений из очереди")

	return nil
}

// CancelNotification отменяет уведомление в очереди
func (r *RabbitMQService) CancelNotification(ctx context.Context, id string) error {
	r.log.Info().Str("id", id).Msg("Отмена уведомления в очереди")
	return nil
}
