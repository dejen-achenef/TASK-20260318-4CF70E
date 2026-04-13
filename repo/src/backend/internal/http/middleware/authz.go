package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"pharma-compliance-platform/src/backend/internal/auth"
	"pharma-compliance-platform/src/backend/internal/http/response"
	"pharma-compliance-platform/src/backend/internal/rbac"
)

const userContextKey = "user_context"

func AuthContext(authService *auth.Service, rbacService *rbac.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearerToken(c.GetHeader("Authorization"))
		if token == "" {
			response.JSON(c, http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required", nil)
			c.Abort()
			return
		}

		userID, err := authService.ValidateToken(c.Request.Context(), token)
		if err != nil {
			response.JSON(c, http.StatusUnauthorized, "AUTH_TOKEN_INVALID", "token expired or revoked", nil)
			c.Abort()
			return
		}

		user, err := rbacService.BuildUserContext(c.Request.Context(), userID)
		if err != nil {
			response.JSON(c, http.StatusUnauthorized, "AUTH_USER_CONTEXT_FAILED", "unable to build user context", nil)
			c.Abort()
			return
		}

		c.Set(userContextKey, user)
		c.Next()
	}
}

func bearerToken(header string) string {
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}

func RequirePermission(rbacService *rbac.Service, permission string, requiresScope bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := c.Get(userContextKey)
		if !ok {
			response.JSON(c, http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required", nil)
			c.Abort()
			return
		}

		user := raw.(*rbac.UserContext)
		if !rbacService.HasPermission(user, permission) {
			response.JSON(c, http.StatusForbidden, "AUTH_ROLE_DENIED", "role permission denied", nil)
			c.Abort()
			return
		}

		if requiresScope && user.Scopes.IsEmpty() {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			c.Abort()
			return
		}
		c.Next()
	}
}

func MustUser(c *gin.Context) *rbac.UserContext {
	raw, _ := c.Get(userContextKey)
	return raw.(*rbac.UserContext)
}
