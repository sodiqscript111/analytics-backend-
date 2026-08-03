package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestFetchEvents_NoDatabase(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/events", nil)

	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic when database not initialized, got none")
		}
	}()

	FetchEvents(c)
}
