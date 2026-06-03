package middleware

import (
	"time"
	"github.com/gin-gonic/gin"
	"shuttle-bus-management/src/utils"
)

func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()
		
		c.Next()
		
		endTime := time.Now()
		latency := endTime.Sub(startTime)
		
		statusCode := c.Writer.Status()
		method := c.Request.Method
		path := c.Request.URL.Path
		
		utils.TruncateString(path, 50)
		
		if statusCode >= 400 {
			utils.TruncateString(path, 50)
		}
	}
}

func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Operator, X-Batch-ID")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	}
}

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				c.JSON(500, gin.H{
					"error": "internal server error",
				})
			}
		}()
		c.Next()
	}
}

func RequestTimer() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		duration := time.Since(start)
		
		if duration > 5*time.Second {
		}
	}
}
