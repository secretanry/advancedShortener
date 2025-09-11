package middlewares

import (
	"github.com/gin-gonic/gin"

	"base/modules/context"
)

func ApiContextMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("ApiContext", &context.ApiContext{Context: c})
		c.Next()
	}
}
