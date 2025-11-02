package middleware

import (
	"fmt"
	"gocode/task04/logger"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var (
	ErrUnauthorized = fmt.Errorf("unauthorized")
	ErrForbidden    = fmt.Errorf("forbidden")
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				logger.Error("系统发生 panic", map[string]interface{}{
					"error":  fmt.Sprintf("%v", err),
					"path":   c.Request.URL.Path,
					"method": c.Request.Method,
					"ip":     c.ClientIP(),
				})
				c.JSON(http.StatusInternalServerError, gin.H{"error": "系统内部错误，请稍后重试"})
			}
		}()
		c.Next()

		if len(c.Errors) > 0 {
			for _, e := range c.Errors {
				logger.Error("请求处理失败", map[string]interface{}{
					"error":  e.Error(),
					"path":   c.Request.URL.Path,
					"method": c.Request.Method,
					"status": c.Writer.Status(),
				})

				switch e.Err {
				case gorm.ErrRecordNotFound:
					c.JSON(http.StatusNotFound, gin.H{"error": "资源不存在"})
				case ErrUnauthorized:
					c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录或登录已过期"})
				case ErrForbidden:
					c.JSON(http.StatusForbidden, gin.H{"error": "没有权限"})
				default:
					c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器处理失败"})
				}
				return
			}
		}
	}
}
