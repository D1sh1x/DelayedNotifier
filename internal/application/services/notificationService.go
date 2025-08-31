package services

import (
	"context"
	"fmt"
	"time"

	"notification/internal/application/dto/request"
	"notification/internal/application/dto/response"
	"notification/internal/domain/entities"
	"notification/internal/domain/repositories"
	"notification/internal/domain/services"
	"notification/internal/infrastructure/queue"

	"github.com/rs/zerolog"
)

type NotificationServiceImpl struct {
	repo  repositories.NotificationRepository
	queue *queue.RabbitMQService
	log   *zerolog.Logger
}

func NewNotificationService(repo repositories.NotificationRepository, queue *queue.RabbitMQService, log *zerolog.Logger) services.NotificationService {
	return &NotificationServiceImpl{
		repo:  repo,
		queue: queue,
		log:   log,
	}
}

// CreateNotification создает новое уведомление
func (s *NotificationServiceImpl) CreateNotification(ctx context.Context, req *request.Notification) (*response.CreateNotificationResponse, error) {

	notification := &entities.Notification{
		ID:          generateID(),
		DelayedTime: req.DelayedTime,
		Content:     req.Content,
		Type:        req.Type,
	}

	err := s.repo.Create(ctx, notification)
	if err != nil {
		s.log.Error().Err(err).Str("id", notification.ID).Msg("Ошибка сохранения уведомления")
		return nil, err
	}

	err = s.queue.PublishNotification(ctx, notification)
	if err != nil {
		s.log.Error().Err(err).Str("id", notification.ID).Msg("Ошибка отправки уведомления в очередь")
	}

	s.log.Info().
		Str("id", notification.ID).
		Time("delayed_time", notification.DelayedTime).
		Msg("Уведомление создано")

	return &response.CreateNotificationResponse{
		ID:      notification.ID,
		Message: "Уведомление создано успешно",
	}, nil
}

// GetNotificationStatus получает статус уведомления
func (s *NotificationServiceImpl) GetNotificationStatus(ctx context.Context, id string) (*response.NotificationStatus, error) {
	notification, err := s.repo.GetByID(ctx, id)
	if err != nil {
		s.log.Error().Err(err).Str("id", id).Msg("Ошибка получения уведомления")
		return nil, err
	}

	status := "pending"
	if time.Now().After(notification.DelayedTime) {
		status = "ready"
	}

	return &response.NotificationStatus{
		ID:     notification.ID,
		Status: status,
	}, nil
}

// DeleteNotification удаляет уведомление
func (s *NotificationServiceImpl) DeleteNotification(ctx context.Context, id string) error {

	err := s.queue.CancelNotification(ctx, id)
	if err != nil {
		s.log.Error().Err(err).Str("id", id).Msg("Ошибка отмены уведомления в очереди")
	}

	err = s.repo.Delete(ctx, id)
	if err != nil {
		s.log.Error().Err(err).Str("id", id).Msg("Ошибка удаления уведомления")
		return err
	}

	s.log.Info().Str("id", id).Msg("Уведомление удалено")
	return nil
}

// ProcessPendingNotifications обрабатывает pending уведомления
func (s *NotificationServiceImpl) ProcessPendingNotifications(ctx context.Context) error {
	s.log.Info().Msg("Начинаем обработку pending уведомлений")

	notifications, err := s.repo.GetPendingNotifications(ctx)
	if err != nil {
		s.log.Error().Err(err).Msg("Ошибка получения pending уведомлений")
		return err
	}

	for _, notification := range notifications {
		if time.Now().After(notification.DelayedTime) {
			s.log.Info().
				Str("id", notification.ID).
				Msg("Отправляем уведомление")

			s.sendNotification(notification)
		}
	}

	return nil
}

// sendNotification отправляет уведомление (заглушка)
func (s *NotificationServiceImpl) sendNotification(notification *entities.Notification) {
	s.log.Info().
		Str("id", notification.ID).
		Str("type", notification.Type).
		Str("content", notification.Content).
		Msg("Уведомление отправлено")
}

// generateID генерирует уникальный ID
func generateID() string {
	return fmt.Sprintf("notif_%d", time.Now().UnixNano())
}
