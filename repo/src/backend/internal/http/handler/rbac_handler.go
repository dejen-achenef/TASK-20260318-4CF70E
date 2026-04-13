package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pharma-compliance-platform/src/backend/internal/http/middleware"
	"pharma-compliance-platform/src/backend/internal/http/response"
	"pharma-compliance-platform/src/backend/internal/rbac"
)

type RBACHandler struct {
	rbacService *rbac.Service
}

func NewRBACHandler(rbacService *rbac.Service) *RBACHandler {
	return &RBACHandler{rbacService: rbacService}
}

func (h *RBACHandler) Menus(c *gin.Context) {
	user := middleware.MustUser(c)
	menus := h.rbacService.AuthorizedMenus(user)
	response.JSON(c, http.StatusOK, "OK", "success", menus)
}

func (h *RBACHandler) EffectiveScope(c *gin.Context) {
	user := middleware.MustUser(c)
	response.JSON(c, http.StatusOK, "OK", "success", h.rbacService.EffectiveScope(user))
}

func (h *RBACHandler) UpdateUserRoles(c *gin.Context) {
	user := middleware.MustUser(c)
	targetUserID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "RBAC_INVALID_USER_ID", "invalid user id", nil)
		return
	}
	var req struct {
		RoleIDs []int64 `json:"role_ids"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "RBAC_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	roleIDs := rbac.NormalizeRoleIDs(req.RoleIDs)
	if err := h.rbacService.UpdateUserRoles(c.Request.Context(), targetUserID, roleIDs, user.UserID, requestSource(c)); err != nil {
		response.JSON(c, http.StatusBadRequest, "RBAC_UPDATE_ROLES_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"updated": true})
}
