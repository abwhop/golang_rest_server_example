package controller

import (
	"context"
	"email-send/internal/model"
	"email-send/internal/service"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"net/http"
)

// MailController обрабатывает запросы, связанные с наградами
type MailController struct {
	BaseController
	service IMailService
}

// IMailService интерфейс для работы с наградами
type IMailService interface {
	SendMailToUser(ctx context.Context, message *model.IncomingMessage) error
}

// NewMailController создает новый контроллер для наград
func NewMailController(service IMailService, lg *logrus.Logger) *MailController {
	return &MailController{
		BaseController: BaseController{
			logger: lg,
		},
		service: service,
	}
}

// SendUserMail обрабатывает GET запрос на получение наград пользователя
func (controller *MailController) SendUserMail(c *gin.Context) {
	var message *model.IncomingMessage
	if err := c.ShouldBindJSON(&message); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "Ошибка обработки запроса"})
		return
	}
	if message == nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false})
	}

	err := controller.service.SendMailToUser(c.Request.Context(), message)
	if err != nil {
		controller.HandleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "error": nil})
}

// HandleError обрабатывает ошибки и возвращает соответствующий HTTP-статус
func (controller *BaseController) HandleError(c *gin.Context, err error) {
	controller.logger.Error(err)
	switch {
	case errors.Is(err, context.Canceled):
		c.AbortWithStatusJSON(http.StatusRequestTimeout, gin.H{"success": false, "error": "Превышено время ожидания от смежных систем"})
		return
	case errors.Is(err, service.ErrSendEmail):
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Ошибка отправки письма"})
		return
	case errors.Is(err, service.ErrGetUser):
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Ошибка получения данных пользователя"})
		return
	case errors.Is(err, service.ErrUserNotFound):
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"success": false, "error": "Данные пользователя не найдены"})
		return
	case errors.Is(err, service.ErrSystemNotFound):
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{"success": false, "error": "Данные системы не найдены"})
		return
	}
	c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": "Внутренняя ошибка сервера"})
	return
}
