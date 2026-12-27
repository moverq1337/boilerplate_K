package middleware

import (
	"github.com/crm-boilerplate/backend/internal/delivery/http/response"
	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/gin-gonic/gin"
)

func RequirePermission(perm domain.Permission) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetUserRole(c)
		if !domain.HasPermission(role, perm) {
			response.Error(c, domain.ErrForbidden)
			c.Abort()
			return
		}
		c.Next()
	}
}
