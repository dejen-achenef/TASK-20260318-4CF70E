package handler

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"pharma-compliance-platform/src/backend/internal/fee"
	"pharma-compliance-platform/src/backend/internal/http/middleware"
	"pharma-compliance-platform/src/backend/internal/http/response"
)

type FeeHandler struct{ service *fee.Service }

func NewFeeHandler(service *fee.Service) *FeeHandler { return &FeeHandler{service: service} }

func (h *FeeHandler) List(c *gin.Context) {
	user := middleware.MustUser(c)
	items, err := h.service.List(c.Request.Context(), user.Scopes)
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "FEE_LIST_FAILED", "failed to list fees", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", items)
}

func (h *FeeHandler) Create(c *gin.Context) {
	user := middleware.MustUser(c)
	var req fee.FeeInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "FEE_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	id, err := h.service.Create(c.Request.Context(), user.Scopes, req, user.UserID, requestSource(c))
	if err != nil {
		if strings.Contains(err.Error(), "out of allowed data scope") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "FEE_CREATE_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"id": id})
}

func (h *FeeHandler) Update(c *gin.Context) {
	user := middleware.MustUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "FEE_INVALID_ID", "invalid id", nil)
		return
	}
	var req fee.FeeInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "FEE_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	if err := h.service.Update(c.Request.Context(), user.Scopes, id, req, user.UserID, requestSource(c)); err != nil {
		if err == fee.ErrAuthScopeDenied || strings.Contains(err.Error(), "out of allowed data scope") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		if err == sql.ErrNoRows {
			response.JSON(c, http.StatusNotFound, "FEE_NOT_FOUND", "fee not found", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "FEE_UPDATE_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"updated": true})
}

