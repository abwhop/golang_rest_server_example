package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"time"
)

type LoggerController struct {
	logger *logrus.Logger
}

func NewLoggerController(logger *logrus.Logger) *LoggerController {
	return &LoggerController{logger: logger}
}

func (l *LoggerController) GinLogger(c *gin.Context) {
	startTime := time.Now()
	c.Next()
	statusCode := c.Writer.Status()
	// Извлекаем IP-адрес
	clientIP := c.Request.Header.Get("X-Forwarded-For")
	if clientIP == "" {
		clientIP = c.ClientIP()
	}
	// Строим лог с использованием logrus
	entry := l.logger.WithFields(logrus.Fields{
		"status":     statusCode,
		"latency":    time.Since(startTime).String(),
		"ip":         clientIP,
		"method":     c.Request.Method,
		"path":       c.Request.URL.Path,
		"parameters": c.Request.URL.Query(),
		"reqId":      c.Request.Header.Get("x-request-id"),
	})

	// Логируем ошибку, если статус 4xx или 5xx
	if len(c.Errors) > 0 {
		for _, e := range c.Errors.Errors() {
			entry.Error(e)
		}
		return
	}

	// Логируем обычные запросы
	if statusCode >= 500 {
		entry.Error("request handled with server error")
	} else if statusCode >= 400 {
		entry.Warn("request handled with client error")
	} else {
		entry.Info("request handled")
	}
}
