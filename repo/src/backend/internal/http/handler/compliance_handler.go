package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"pharma-compliance-platform/src/backend/internal/compliance"
	"pharma-compliance-platform/src/backend/internal/http/middleware"
	"pharma-compliance-platform/src/backend/internal/http/response"
)

type ComplianceHandler struct {
	service *compliance.Service
}

func NewComplianceHandler(service *compliance.Service) *ComplianceHandler {
	return &ComplianceHandler{service: service}
}

func (h *ComplianceHandler) ListQualifications(c *gin.Context) {
	user := middleware.MustUser(c)
	items, err := h.service.ListQualifications(c.Request.Context(), user.Scopes)
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "QUALIFICATIONS_LIST_FAILED", "failed to list qualifications", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", items)
}

func (h *ComplianceHandler) CreateQualification(c *gin.Context) {
	user := middleware.MustUser(c)
	var req compliance.QualificationInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "QUALIFICATIONS_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	id, err := h.service.CreateQualification(c.Request.Context(), user.Scopes, req, user.UserID, requestSource(c))
	if err != nil {
		if strings.Contains(err.Error(), "out of allowed data scope") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "QUALIFICATIONS_CREATE_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"id": id})
}

func (h *ComplianceHandler) UpdateQualification(c *gin.Context) {
	user := middleware.MustUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "QUALIFICATIONS_INVALID_ID", "invalid id", nil)
		return
	}
	var req compliance.QualificationInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "QUALIFICATIONS_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	if err := h.service.UpdateQualification(c.Request.Context(), user.Scopes, id, req, user.UserID, requestSource(c)); err != nil {
		if strings.Contains(err.Error(), "out of allowed data scope") || strings.Contains(err.Error(), "AUTH_SCOPE_DENIED") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "QUALIFICATIONS_UPDATE_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"updated": true})
}

func (h *ComplianceHandler) DeactivateQualification(c *gin.Context) {
	user := middleware.MustUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "QUALIFICATIONS_INVALID_ID", "invalid id", nil)
		return
	}
	if err := h.service.DeactivateQualification(c.Request.Context(), user.Scopes, id, user.UserID, requestSource(c)); err != nil {
		if strings.Contains(err.Error(), "out of allowed data scope") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "QUALIFICATIONS_DEACTIVATE_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"deactivated": true})
}

func (h *ComplianceHandler) ComplianceAlerts(c *gin.Context) {
	user := middleware.MustUser(c)
	items, err := h.service.ListAlerts(c.Request.Context(), user.Scopes)
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "COMPLIANCE_ALERTS_FAILED", "failed to list alerts", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", items)
}

func (h *ComplianceHandler) RestrictionCheck(c *gin.Context) {
	user := middleware.MustUser(c)
	var req compliance.RestrictionCheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "RESTRICTION_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	result, err := h.service.CheckRestrictions(c.Request.Context(), user.Scopes, req, user.UserID)
	if err != nil {
		if strings.Contains(err.Error(), "out of allowed data scope") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "RESTRICTION_CHECK_FAILED", err.Error(), nil)
		return
	}
	if !result.Allowed {
		response.JSON(c, http.StatusForbidden, "RESTRICTION_VIOLATION", "restriction violated", result)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", result)
}
