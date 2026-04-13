package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequestSourceFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/v1/cases/:id/status", func(c *gin.Context) {
		c.Set("request_id", "req-xyz")
		got := requestSource(c)
		want := "192.0.2.1|/api/v1/cases/:id/status|req-xyz"
		if got != want {
			t.Fatalf("unexpected request source: %s", got)
		}
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/cases/7/status", nil)
	req.RemoteAddr = "192.0.2.1:1234"
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", w.Code)
	}
}

func TestRequestSourceSupportsLongValues(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	longReqID := strings.Repeat("r", 180)
	router.POST("/api/v1/audit-logs/export", func(c *gin.Context) {
		c.Set("request_id", longReqID)
		got := requestSource(c)
		if len(got) < 200 {
			t.Fatalf("expected long request source string, got len=%d", len(got))
		}
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/audit-logs/export", nil)
	req.RemoteAddr = "192.0.2.1:1234"
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("unexpected status: %d", w.Code)
	}
}
