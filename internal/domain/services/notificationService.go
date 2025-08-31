package services

import (
	"context"
	"notification/internal/application/dto/request"
	"notification/internal/application/dto/response"
)

type NotificationService interface {
	CreateNotification(ctx context.Context, req *request.Notification) (*response.CreateNotificationResponse, error)
	GetNotificationStatus(ctx context.Context, id string) (*response.NotificationStatus, error)
	DeleteNotification(ctx context.Context, id string) error
	ProcessPendingNotifications(ctx context.Context) error
}
