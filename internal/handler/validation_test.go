package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/zoowen/go-stc/internal/model"
)

func TestBindJSONErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)
	tests := []struct{ name, body, want string }{
		{"missing fields", `{}`,
			`{"success":false,"message":"validation failed","errors":{"email":"is required","name":"is required","password":"is required"}}`},
		{"invalid values", `{"name":"Budi","email":"x","password":"1"}`,
			`{"success":false,"message":"validation failed","errors":{"email":"must be a valid email address","password":"must be at least 8 characters"}}`},
		{"wrong type", `{"name":123}`,
			`{"success":false,"message":"validation failed","errors":{"name":"has an invalid type"}}`},
		{"malformed JSON", `{"name":`,
			`{"success":false,"message":"invalid JSON body","errors":null}`},
		{"empty body", ``,
			`{"success":false,"message":"invalid JSON body","errors":null}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body))

			var req model.RegisterRequest
			if bindJSON(c, &req) {
				t.Fatal("bindJSON succeeded, want failure")
			}
			if w.Code != http.StatusUnprocessableEntity {
				t.Errorf("status = %d, want 422", w.Code)
			}
			if got := w.Body.String(); got != tt.want {
				t.Errorf("body = %s\nwant   %s", got, tt.want)
			}
		})
	}
}
