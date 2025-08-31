package request

import "time"

// Notification представляет запрос на создание уведомления
// @Description Структура для создания нового уведомления
type Notification struct {
	// @Description Время, когда нужно отправить уведомление
	// @example 2024-01-15T10:30:00Z
	DelayedTime time.Time `json:"delayed_time" binding:"required"`

	// @Description Содержимое уведомления
	// @example Напоминание о встрече
	Content string `json:"content" binding:"required"`

	// @Description Тип уведомления
	// @example email
	Type string `json:"type" binding:"required,oneof=email reminder alert"`
}
