package response

// NotificationStatus представляет статус уведомления
// @Description Структура статуса уведомления
type NotificationStatus struct {
	// @Description Уникальный идентификатор уведомления
	// @example notif_1705312200000000000
	ID string `json:"id"`

	// @Description Статус уведомления (pending, ready)
	// @example pending
	Status string `json:"status"`
}

// CreateNotificationResponse представляет ответ на создание уведомления
// @Description Структура ответа при создании уведомления
type CreateNotificationResponse struct {
	// @Description Уникальный идентификатор созданного уведомления
	// @example notif_1705312200000000000
	ID string `json:"id"`

	// @Description Сообщение о результате операции
	// @example Уведомление создано успешно
	Message string `json:"message"`
}
