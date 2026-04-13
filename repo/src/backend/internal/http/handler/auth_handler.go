package handler

import (
	"errors"
	"net/http"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"

	"pharma-compliance-platform/src/backend/internal/auth"
	"pharma-compliance-platform/src/backend/internal/http/middleware"
	"pharma-compliance-platform/src/backend/internal/http/response"
)

type AuthHandler struct {
	authService *auth.Service
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewAuthHandler(authService *auth.Service) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "AUTH_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	result, err := h.authService.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, auth.ErrPasswordTooShort):
			response.JSON(c, http.StatusBadRequest, "AUTH_PASSWORD_TOO_SHORT", "password must be at least 8 characters", nil)
		case errors.Is(err, auth.ErrInvalidCreds):
			response.JSON(c, http.StatusUnauthorized, "AUTH_INVALID_CREDENTIALS", "invalid username or password", nil)
		default:
			response.JSON(c, http.StatusInternalServerError, "AUTH_LOGIN_FAILED", "login failed", nil)
		}
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", result)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	token := extractBearerToken(c.GetHeader("Authorization"))
	if token == "" {
		response.JSON(c, http.StatusUnauthorized, "AUTH_REQUIRED", "authentication required", nil)
		return
	}
	if err := h.authService.Logout(c.Request.Context(), token); err != nil {
		response.JSON(c, http.StatusInternalServerError, "AUTH_LOGOUT_FAILED", "logout failed", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"revoked": true})
}

func (h *AuthHandler) Me(c *gin.Context) {
	user := middleware.MustUser(c)
	current, err := h.authService.CurrentUser(c.Request.Context(), user.UserID)
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "AUTH_ME_FAILED", "failed to fetch current user", nil)
		return
	}
	perms := make([]string, 0, len(user.Permissions))
	for code := range user.Permissions {
		perms = append(perms, code)
	}
	sort.Strings(perms)
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{
		"user_id":          current.UserID,
		"username":         current.Username,
		"phone":            current.PhoneMasked,
		"id_number":        current.IDNumberMasked,
		"roles":            user.Roles,
		"permissions":      perms,
		"effective_scope":  user.Scopes,
	})
}

func extractBearerToken(header string) string {
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
