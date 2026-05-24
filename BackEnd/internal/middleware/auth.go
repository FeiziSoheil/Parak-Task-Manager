package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"geo-task-manager/internal/domain"
	"geo-task-manager/internal/shared/constants"
	apperrors "geo-task-manager/internal/shared/errors"
	"geo-task-manager/internal/shared/ginutil"
	"geo-task-manager/pkg/token"
)

func Auth(tokenSvc *token.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			ginutil.AbortError(c, apperrors.New(apperrors.CodeUnauthorized, "missing authorization header", http.StatusUnauthorized))
			return
		}
		parts := strings.SplitN(header, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			ginutil.AbortError(c, apperrors.New(apperrors.CodeUnauthorized, "invalid authorization format", http.StatusUnauthorized))
			return
		}
		claims, err := tokenSvc.Parse(parts[1])
		if err != nil {
			ginutil.AbortError(c, apperrors.New(apperrors.CodeUnauthorized, "invalid or expired token", http.StatusUnauthorized))
			return
		}
		c.Set(constants.ContextKeyUserID, claims.UserID)
		c.Set(constants.ContextKeyRole, string(claims.Role))
		c.Set(constants.ContextKeyEmail, claims.Email)
		c.Next()
	}
}

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get(constants.ContextKeyRole)
		if role != string(domain.RoleAdmin) {
			ginutil.AbortError(c, apperrors.New(apperrors.CodeForbidden, "admin access required", http.StatusForbidden))
			return
		}
		c.Next()
	}
}

func GetUserID(c *gin.Context) string {
	id, _ := c.Get(constants.ContextKeyUserID)
	if s, ok := id.(string); ok {
		return s
	}
	return ""
}

func GetRole(c *gin.Context) domain.Role {
	role, _ := c.Get(constants.ContextKeyRole)
	if s, ok := role.(string); ok {
		return domain.Role(s)
	}
	return ""
}

// GetActor returns the authenticated user as a domain Actor for usecase authorization.
func GetActor(c *gin.Context) domain.Actor {
	return domain.Actor{
		UserID: GetUserID(c),
		Role:   GetRole(c),
	}
}
