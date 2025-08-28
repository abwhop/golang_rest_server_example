package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"net/http"
)

// BaseController содержит общие методы для всех контроллеров
type BaseController struct {
	logger *logrus.Logger
}

// GetAuthData извлекает данные аутентификации из контекста
func (controller *BaseController) getAuthData(c *gin.Context) string {
	userName, exists := c.Get("user")
	if !exists {
		c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"success": false, "error": "Unauthorized: authentication data not found"})
		return ""
	}

	return userName.(string)
}
