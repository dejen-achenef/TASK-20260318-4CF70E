package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"pharma-compliance-platform/src/backend/internal/caseflow"
	"pharma-compliance-platform/src/backend/internal/http/middleware"
	"pharma-compliance-platform/src/backend/internal/http/response"
)

type CaseFlowHandler struct{ service *caseflow.Service }

func NewCaseFlowHandler(service *caseflow.Service) *CaseFlowHandler { return &CaseFlowHandler{service: service} }

func (h *CaseFlowHandler) Create(c *gin.Context) {
	user := middleware.MustUser(c)
	var in caseflow.CaseCreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.JSON(c, http.StatusBadRequest, "CASE_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	item, duplicateBlocked, err := h.service.Create(c.Request.Context(), user.Scopes, user.UserID, in, requestSource(c))
	if err != nil {
		if strings.Contains(err.Error(), "out of allowed data scope") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "CASE_CREATE_FAILED", err.Error(), nil)
		return
	}
	if duplicateBlocked {
		response.JSON(c, http.StatusConflict, "CASE_DUPLICATE_SUBMISSION", "duplicate payload blocked within 5 minutes", item)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", item)
}

func (h *CaseFlowHandler) List(c *gin.Context) {
	user := middleware.MustUser(c)
	var q caseflow.CaseSearchQuery
	_ = c.ShouldBindQuery(&q)
	items, err := h.service.List(c.Request.Context(), user.Scopes, q)
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "CASE_LIST_FAILED", "failed to list cases", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", items)
}

func (h *CaseFlowHandler) Get(c *gin.Context) {
	user := middleware.MustUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "CASE_INVALID_ID", "invalid id", nil)
		return
	}
	item, err := h.service.GetDetail(c.Request.Context(), user.Scopes, id)
	if err != nil {
		if caseflow.IsNotFound(err) {
			response.JSON(c, http.StatusNotFound, "CASE_NOT_FOUND", "case not found", nil)
			return
		}
		response.JSON(c, http.StatusInternalServerError, "CASE_GET_FAILED", "failed to load case", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", item)
}

func (h *CaseFlowHandler) Assign(c *gin.Context) {
	user := middleware.MustUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "CASE_INVALID_ID", "invalid id", nil)
		return
	}
	var in caseflow.CaseAssignInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.JSON(c, http.StatusBadRequest, "CASE_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	if err := h.service.Assign(c.Request.Context(), user.Scopes, user.UserID, id, in, requestSource(c)); err != nil {
		if strings.Contains(err.Error(), "out of allowed data scope") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "CASE_ASSIGN_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"assigned": true})
}

func (h *CaseFlowHandler) ChangeStatus(c *gin.Context) {
	user := middleware.MustUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "CASE_INVALID_ID", "invalid id", nil)
		return
	}
	var in caseflow.CaseStatusInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.JSON(c, http.StatusBadRequest, "CASE_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	if err := h.service.ChangeStatus(c.Request.Context(), user.Scopes, user.UserID, id, in, requestSource(c)); err != nil {
		if strings.Contains(err.Error(), "out of allowed data scope") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "CASE_STATUS_INVALID_TRANSITION", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"updated": true})
}

func (h *CaseFlowHandler) AddRecord(c *gin.Context) {
	user := middleware.MustUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "CASE_INVALID_ID", "invalid id", nil)
		return
	}
	var in caseflow.CaseRecordInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.JSON(c, http.StatusBadRequest, "CASE_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	if err := h.service.AddRecord(c.Request.Context(), user.Scopes, user.UserID, id, in, requestSource(c)); err != nil {
		if strings.Contains(err.Error(), "out of allowed data scope") || strings.Contains(err.Error(), "linkage not allowed") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "CASE_RECORD_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"created": true})
}
