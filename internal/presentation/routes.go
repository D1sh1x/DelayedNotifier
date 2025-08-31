package presentation

import (
	"net/http"
	"notification/internal/infrastructure/factory"

	_ "notification/docs" // Импортируем сгенерированную документацию

	"github.com/rs/zerolog"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/wb-go/wbf/ginext"
)

func InitRoutes(router *ginext.Engine, log *zerolog.Logger, factory *factory.DependencyFactory) {

	// Создаем сервис уведомлений
	notificationService := factory.CreateNotificationService()

	// Создаем хендлер
	h := NewHandler(log, notificationService)

	// Health check endpoint
	router.GET("/health", func(c *ginext.Context) {
		c.JSON(http.StatusOK, map[string]interface{}{
			"status":  "ok",
			"service": "notification-service",
		})
	})

	// Swagger UI
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Маршруты для уведомлений
	router.GET("/notify/:id", h.GetStatusNotification)
	router.POST("/notify", h.SaveNotification)
	router.DELETE("/notify/:id", h.DeleteNotification)
}
