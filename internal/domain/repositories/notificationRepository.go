package repositories

import (
	"context"
	"notification/internal/domain/entities"
)

type NotificationRepository interface {
	Create(ctx context.Context, notification *entities.Notification) error
	GetByID(ctx context.Context, id string) (*entities.Notification, error)
	Delete(ctx context.Context, id string) error
	GetPendingNotifications(ctx context.Context) ([]*entities.Notification, error)
}
