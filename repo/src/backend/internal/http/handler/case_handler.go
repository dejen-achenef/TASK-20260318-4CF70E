package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"pharma-compliance-platform/src/backend/internal/http/middleware"
	"pharma-compliance-platform/src/backend/internal/http/response"
	"pharma-compliance-platform/src/backend/internal/rbac"
)

type CaseHandler struct {
	rbacService *rbac.Service
}

func NewCaseHandler(rbacService *rbac.Service) *CaseHandler {
	return &CaseHandler{rbacService: rbacService}
}

func (h *CaseHandler) List(c *gin.Context) {
	user := middleware.MustUser(c)
	records, err := h.rbacService.ListCases(c.Request.Context(), user)
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "CASE_LIST_FAILED", "failed to fetch cases", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", records)
}
