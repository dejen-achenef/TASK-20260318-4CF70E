package handler

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"pharma-compliance-platform/src/backend/internal/candidate"
	"pharma-compliance-platform/src/backend/internal/http/middleware"
	"pharma-compliance-platform/src/backend/internal/http/response"
)

type CandidateHandler struct {
	service *candidate.Service
}

func NewCandidateHandler(service *candidate.Service) *CandidateHandler {
	return &CandidateHandler{service: service}
}

func (h *CandidateHandler) Import(c *gin.Context) {
	user := middleware.MustUser(c)
	file, err := c.FormFile("file")
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "CANDIDATE_IMPORT_FILE_REQUIRED", "file is required", nil)
		return
	}
	result, err := h.service.Import(c.Request.Context(), user.Scopes, file, user.UserID, requestSource(c))
	if err != nil {
		if strings.Contains(err.Error(), "AUTH_SCOPE_DENIED") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", result)
			return
		}
		response.JSON(c, http.StatusBadRequest, "CANDIDATE_IMPORT_FAILED", err.Error(), result)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", result)
}

func (h *CandidateHandler) List(c *gin.Context) {
	user := middleware.MustUser(c)
	var q candidate.CandidateListQuery
	_ = c.ShouldBindQuery(&q)
	items, err := h.service.ListWithQuery(c.Request.Context(), user.Scopes, q)
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "CANDIDATE_LIST_FAILED", "failed to list candidates", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", items)
}

func (h *CandidateHandler) Create(c *gin.Context) {
	user := middleware.MustUser(c)
	var req candidate.CandidateInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "CANDIDATE_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	id, err := h.service.Create(c.Request.Context(), user.Scopes, req, user.UserID, requestSource(c))
	if err != nil {
		if err == candidate.ErrAuthScopeDenied || strings.Contains(err.Error(), "out of allowed data scope") || strings.Contains(err.Error(), "AUTH_SCOPE_DENIED") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "CANDIDATE_CREATE_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"id": id})
}

func (h *CandidateHandler) Update(c *gin.Context) {
	user := middleware.MustUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "CANDIDATE_INVALID_ID", "invalid candidate id", nil)
		return
	}
	var req candidate.CandidateInput
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "CANDIDATE_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	if err := h.service.Update(c.Request.Context(), id, user.Scopes, req, user.UserID, requestSource(c)); err != nil {
		if err == candidate.ErrAuthScopeDenied || strings.Contains(err.Error(), "out of allowed data scope") || strings.Contains(err.Error(), "AUTH_SCOPE_DENIED") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "CANDIDATE_UPDATE_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"updated": true})
}

func (h *CandidateHandler) Merge(c *gin.Context) {
	user := middleware.MustUser(c)
	var req candidate.MergeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "CANDIDATE_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	if err := h.service.Merge(c.Request.Context(), user.Scopes, req, user.UserID, requestSource(c)); err != nil {
		if err == candidate.ErrAuthScopeDenied || strings.Contains(err.Error(), "out of allowed data scope") || strings.Contains(err.Error(), "AUTH_SCOPE_DENIED") {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "CANDIDATE_MERGE_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"merged": true})
}

func (h *CandidateHandler) Get(c *gin.Context) {
	user := middleware.MustUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "CANDIDATE_INVALID_ID", "invalid candidate id", nil)
		return
	}
	item, err := h.service.Get(c.Request.Context(), id, user.Scopes)
	if err != nil {
		if err == sql.ErrNoRows {
			response.JSON(c, http.StatusNotFound, "CANDIDATE_NOT_FOUND", "candidate not found", nil)
			return
		}
		response.JSON(c, http.StatusInternalServerError, "CANDIDATE_GET_FAILED", "failed to get candidate", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", item)
}
