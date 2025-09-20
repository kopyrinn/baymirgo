package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/Olzzhas/baimir-go/pkg/logger"
)

// Logger middleware logs HTTP requests
func Logger(logger *logger.Logger) gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		fields := map[string]interface{}{
			"timestamp":   param.TimeStamp.Format(time.RFC3339),
			"status":      param.StatusCode,
			"latency":     param.Latency.String(),
			"client_ip":   param.ClientIP,
			"method":      param.Method,
			"path":        param.Path,
			"user_agent":  param.Request.UserAgent(),
			"error":       param.ErrorMessage,
		}

		loggerWithFields := logger.WithFields(fields)

		if param.StatusCode >= 500 {
			loggerWithFields.Error("HTTP request completed with server error")
		} else if param.StatusCode >= 400 {
			loggerWithFields.Warn("HTTP request completed with client error")
		} else {
			loggerWithFields.Info("HTTP request completed")
		}

		return ""
	})
}
