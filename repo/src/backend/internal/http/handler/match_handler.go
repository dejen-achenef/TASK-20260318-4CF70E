package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pharma-compliance-platform/src/backend/internal/http/middleware"
	"pharma-compliance-platform/src/backend/internal/http/response"
	"pharma-compliance-platform/src/backend/internal/match"
)

type MatchHandler struct {
	service *match.Service
}

func NewMatchHandler(service *match.Service) *MatchHandler {
	return &MatchHandler{service: service}
}

func (h *MatchHandler) MatchCandidates(c *gin.Context) {
	user := middleware.MustUser(c)
	var req match.CandidateMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "MATCH_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	items, err := h.service.MatchCandidates(c.Request.Context(), user.Scopes, req)
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "MATCH_CANDIDATES_FAILED", "failed to match candidates", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", items)
}

func (h *MatchHandler) MatchPositions(c *gin.Context) {
	user := middleware.MustUser(c)
	var req match.PositionMatchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "MATCH_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	items, err := h.service.MatchPositions(c.Request.Context(), user.Scopes, req)
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "MATCH_POSITIONS_FAILED", "failed to match positions", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", items)
}

func (h *MatchHandler) RecommendCandidates(c *gin.Context) {
	user := middleware.MustUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "MATCH_INVALID_ID", "invalid id", nil)
		return
	}
	items, err := h.service.RecommendCandidates(c.Request.Context(), user.Scopes, id)
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "RECOMMEND_CANDIDATES_FAILED", "failed to recommend candidates", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", items)
}

func (h *MatchHandler) RecommendPositions(c *gin.Context) {
	user := middleware.MustUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "MATCH_INVALID_ID", "invalid id", nil)
		return
	}
	items, err := h.service.RecommendPositions(c.Request.Context(), user.Scopes, id)
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "RECOMMEND_POSITIONS_FAILED", "failed to recommend positions", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", items)
}
