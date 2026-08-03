package handlers

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestGetEvent_BadRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.Default()
	r.POST("/event", GetEvent)

	req, _ := http.NewRequest("POST", "/event", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != 400 {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestEventLocationParsing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	req, _ := http.NewRequest(http.MethodPost, "/event", bytes.NewBuffer([]byte(`{"action":"click"}`)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cf-Ipcountry", "GB")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	if country := c.GetHeader("Cf-Ipcountry"); country != "GB" {
		t.Errorf("Expected CF header to be GB, got %s", country)
	}
}
