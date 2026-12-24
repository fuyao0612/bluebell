package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"bluebell/controllers"
	"go.uber.org/zap"
)

// TestRequestValidation 验证可在访问数据库之前结束的请求。
func TestRequestValidation(t *testing.T) {
	router := Setup(zap.NewNop())
	tests := []struct {
		method, path string
		want         controllers.ResCode
	}{
		{http.MethodGet, "/api/v1/posts2?page=0", controllers.CodeInvalidParam},
		{http.MethodGet, "/api/v1/posts2?page_size=51", controllers.CodeInvalidParam},
		{http.MethodGet, "/api/v1/posts2?page=9223372036854775807&page_size=50", controllers.CodeInvalidParam},
		{http.MethodGet, "/api/v1/posts2?community_id=", controllers.CodeInvalidParam},
		{http.MethodGet, "/api/v1/posts2?order=unexpected", controllers.CodeInvalidParam},
		{http.MethodGet, "/api/v1/post/0", controllers.CodeInvalidParam},
		{http.MethodPost, "/api/v1/post", controllers.CodeNeedLogin},
		{http.MethodPost, "/api/v1/vote", controllers.CodeNeedLogin},
	}
	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(tt.method, tt.path, nil))
			var body controllers.ResponseData
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if w.Code != http.StatusOK || body.Code != tt.want {
				t.Fatalf("HTTP %d, JSON code %d, want HTTP 200 and JSON code %d", w.Code, body.Code, tt.want)
			}
		})
	}
}
