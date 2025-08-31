package repositories

import (
	"context"
	"encoding/json"
	"fmt"

	"notification/internal/domain/entities"
	"notification/internal/domain/repositories"

	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/redis"
)

type RedisNotificationRepository struct {
	client *redis.Client
	log    *zerolog.Logger
}

func NewRedisNotificationRepository(client *redis.Client, log *zerolog.Logger) repositories.NotificationRepository {
	return &RedisNotificationRepository{
		client: client,
		log:    log,
	}
}

func (r *RedisNotificationRepository) Create(ctx context.Context, notification *entities.Notification) error {
	key := fmt.Sprintf("notification:%s", notification.ID)

	data, err := json.Marshal(notification)
	if err != nil {
		r.log.Error().Err(err).Str("id", notification.ID).Msg("Ошибка маршалинга уведомления")
		return err
	}

	err = r.client.Set(ctx, key, string(data))
	if err != nil {
		r.log.Error().Err(err).Str("id", notification.ID).Msg("Ошибка сохранения уведомления в Redis")
		return err
	}

	r.log.Info().Str("id", notification.ID).Msg("Уведомление сохранено в Redis")
	return nil
}

func (r *RedisNotificationRepository) GetByID(ctx context.Context, id string) (*entities.Notification, error) {
	key := fmt.Sprintf("notification:%s", id)

	data, err := r.client.Get(ctx, key)
	if err != nil {
		r.log.Error().Err(err).Str("id", id).Msg("Ошибка получения уведомления из Redis")
		return nil, err
	}

	var notification entities.Notification
	err = json.Unmarshal([]byte(data), &notification)
	if err != nil {
		r.log.Error().Err(err).Str("id", id).Msg("Ошибка анмаршалинга уведомления")
		return nil, err
	}

	return &notification, nil
}

func (r *RedisNotificationRepository) Update(ctx context.Context, notification *entities.Notification) error {
	return r.Create(ctx, notification)
}

func (r *RedisNotificationRepository) Delete(ctx context.Context, id string) error {
	key := fmt.Sprintf("notification:%s", id)

	err := r.client.Set(ctx, key, "")
	if err != nil {
		r.log.Error().Err(err).Str("id", id).Msg("Ошибка удаления уведомления из Redis")
		return err
	}

	r.log.Info().Str("id", id).Msg("Уведомление удалено из Redis")
	return nil
}

func (r *RedisNotificationRepository) GetPendingNotifications(ctx context.Context) ([]*entities.Notification, error) {

	r.log.Info().Msg("Получение pending уведомлений из Redis (упрощенная реализация)")
	return []*entities.Notification{}, nil
}
