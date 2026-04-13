package handler

import (
	"database/sql"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"pharma-compliance-platform/src/backend/internal/audit"
	"pharma-compliance-platform/src/backend/internal/fileplatform"
	"pharma-compliance-platform/src/backend/internal/http/middleware"
	"pharma-compliance-platform/src/backend/internal/http/response"
)

type FileAuditHandler struct {
	fileService  *fileplatform.Service
	auditService *audit.Service
}

func NewFileAuditHandler(fileService *fileplatform.Service, auditService *audit.Service) *FileAuditHandler {
	return &FileAuditHandler{fileService: fileService, auditService: auditService}
}

func (h *FileAuditHandler) UploadInit(c *gin.Context) {
	user := middleware.MustUser(c)
	var req fileplatform.UploadInitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "FILE_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	out, err := h.fileService.UploadInit(c.Request.Context(), req, user.UserID, user.Scopes)
	if err != nil {
		if err == fileplatform.ErrAuthScopeDenied {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "FILE_UPLOAD_INIT_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", out)
}

func (h *FileAuditHandler) UploadChunk(c *gin.Context) {
	user := middleware.MustUser(c)
	uploadID := c.PostForm("upload_id")
	chunkIndex, _ := strconv.Atoi(c.PostForm("chunk_index"))
	file, _, err := c.Request.FormFile("chunk")
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "FILE_CHUNK_REQUIRED", "chunk file is required", nil)
		return
	}
	defer file.Close()
	if err := h.fileService.UploadChunk(c.Request.Context(), uploadID, chunkIndex, file, user.UserID); err != nil {
		if err == fileplatform.ErrAuthScopeDenied {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "upload session access denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "FILE_UPLOAD_CHUNK_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"received": true})
}

func (h *FileAuditHandler) UploadComplete(c *gin.Context) {
	user := middleware.MustUser(c)
	var req struct {
		UploadID string `json:"upload_id"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.JSON(c, http.StatusBadRequest, "FILE_INVALID_REQUEST", "invalid request body", nil)
		return
	}
	out, err := h.fileService.Complete(c.Request.Context(), req.UploadID, user.UserID, user.Scopes)
	if err != nil {
		if err == fileplatform.ErrAuthScopeDenied {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "upload session or scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "FILE_UPLOAD_COMPLETE_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", out)
}

func (h *FileAuditHandler) GetFile(c *gin.Context) {
	user := middleware.MustUser(c)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "FILE_INVALID_ID", "invalid file id", nil)
		return
	}
	out, err := h.fileService.GetFile(c.Request.Context(), id, user.Scopes)
	if err != nil {
		if err == sql.ErrNoRows {
			response.JSON(c, http.StatusNotFound, "FILE_NOT_FOUND", "file not found", nil)
			return
		}
		response.JSON(c, http.StatusInternalServerError, "FILE_GET_FAILED", "failed to get file", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", out)
}

func (h *FileAuditHandler) Import(c *gin.Context) {
	user := middleware.MustUser(c)
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		response.JSON(c, http.StatusBadRequest, "FILE_IMPORT_FILE_REQUIRED", "backup file required", nil)
		return
	}
	defer file.Close()
	stats, err := h.fileService.ImportBackup(c.Request.Context(), file, user.UserID, user.Scopes)
	if err != nil {
		if err.Error() == "file reference out of allowed data scope" {
			response.JSON(c, http.StatusForbidden, "AUTH_SCOPE_DENIED", "data scope denied", nil)
			return
		}
		response.JSON(c, http.StatusBadRequest, "FILE_IMPORT_FAILED", err.Error(), nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", stats)
}

func (h *FileAuditHandler) Export(c *gin.Context) {
	user := middleware.MustUser(c)
	path, err := h.fileService.ExportBackup(c.Request.Context(), user.UserID, user.Scopes)
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "FILE_EXPORT_FAILED", "failed to export backup", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"path": path})
}

func (h *FileAuditHandler) ListAuditLogs(c *gin.Context) {
	user := middleware.MustUser(c)
	actorID, _ := strconv.ParseInt(c.Query("actor_user_id"), 10, 64)
	items, err := h.auditService.Query(c.Request.Context(), audit.Query{
		EntityType: c.Query("entity_type"),
		Action:     c.Query("action"),
		Source:     c.Query("source"),
		ActorUserID: actorID,
		Scope:      user.Scopes,
	})
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "AUDIT_LOGS_QUERY_FAILED", "failed to query audit logs", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", items)
}

func (h *FileAuditHandler) ExportAuditLogs(c *gin.Context) {
	user := middleware.MustUser(c)
	actorID, _ := strconv.ParseInt(c.Query("actor_user_id"), 10, 64)
	path, err := h.auditService.ExportCSV(c.Request.Context(), audit.Query{
		EntityType: c.Query("entity_type"),
		Action:     c.Query("action"),
		Source:     c.Query("source"),
		ActorUserID: actorID,
		Scope:      user.Scopes,
	}, "./storage/exports")
	if err != nil {
		response.JSON(c, http.StatusInternalServerError, "AUDIT_LOGS_EXPORT_FAILED", "failed to export audit logs", nil)
		return
	}
	response.JSON(c, http.StatusOK, "OK", "success", gin.H{"path": path})
}
