package presentation

import (
	"net/http"

	"notification/internal/application/dto/request"
	_ "notification/internal/application/dto/response"
	"notification/internal/domain/services"

	"github.com/rs/zerolog"
	"github.com/wb-go/wbf/ginext"
)

type Handler struct {
	log     *zerolog.Logger
	service services.NotificationService
}

func NewHandler(log *zerolog.Logger, service services.NotificationService) *Handler {
	return &Handler{
		log:     log,
		service: service,
	}
}

// SaveNotification создает новое уведомление
// @Summary Создать уведомление
// @Description Создает новое отложенное уведомление
// @Tags notifications
// @Accept json
// @Produce json
// @Param notification body request.Notification true "Данные уведомления"
// @Success 201 {object} response.CreateNotificationResponse
// @Failure 400 {object} map[string]interface{} "Неверный формат данных"
// @Failure 500 {object} map[string]interface{} "Ошибка создания уведомления"
// @Router /notify [post]
func (h *Handler) SaveNotification(c *ginext.Context) {
	h.log.Info().Msg("Создание нового уведомления")

	var req request.Notification
	if err := c.ShouldBindJSON(&req); err != nil {
		h.log.Error().Err(err).Msg("Ошибка парсинга JSON")
		c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный формат данных",
		})
		return
	}

	// Создаем уведомление через сервис
	response, err := h.service.CreateNotification(c.Request.Context(), &req)
	if err != nil {
		h.log.Error().Err(err).Msg("Ошибка создания уведомления")
		c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка создания уведомления",
		})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// DeleteNotification удаляет уведомление по ID
// @Summary Удалить уведомление
// @Description Удаляет уведомление по указанному ID
// @Tags notifications
// @Accept json
// @Produce json
// @Param id path string true "ID уведомления"
// @Success 200 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{} "Ошибка удаления уведомления"
// @Router /notify/{id} [delete]
func (h *Handler) DeleteNotification(c *ginext.Context) {
	id := c.Param("id")
	h.log.Info().Str("id", id).Msg("Удаление уведомления")

	err := h.service.DeleteNotification(c.Request.Context(), id)
	if err != nil {
		h.log.Error().Err(err).Str("id", id).Msg("Ошибка удаления уведомления")
		c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка удаления уведомления",
		})
		return
	}

	c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Уведомление удалено",
		"id":      id,
	})
}

// GetStatusNotification получает статус уведомления по ID
// @Summary Получить статус уведомления
// @Description Получает статус уведомления по указанному ID
// @Tags notifications
// @Accept json
// @Produce json
// @Param id path string true "ID уведомления"
// @Success 200 {object} response.NotificationStatus
// @Failure 404 {object} map[string]interface{} "Уведомление не найдено"
// @Router /notify/{id} [get]
func (h *Handler) GetStatusNotification(c *ginext.Context) {
	id := c.Param("id")
	h.log.Info().Str("id", id).Msg("Получение статуса уведомления")

	status, err := h.service.GetNotificationStatus(c.Request.Context(), id)
	if err != nil {
		h.log.Error().Err(err).Str("id", id).Msg("Ошибка получения статуса уведомления")
		c.JSON(http.StatusNotFound, map[string]interface{}{
			"error": "Уведомление не найдено",
		})
		return
	}

	c.JSON(http.StatusOK, status)
}
