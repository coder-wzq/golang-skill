package ginmiddleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() {
	gin.SetMode(gin.ReleaseMode)
}

func setupRouter(middlewares ...gin.HandlerFunc) *gin.Engine {
	r := gin.New()
	r.Use(middlewares...)
	return r
}

// ============================
// RequestID Tests
// ============================

func TestRequestID(t *testing.T) {
	r := setupRouter(RequestID())
	r.GET("/test", func(c *gin.Context) {
		rid := GetRequestID(c)
		c.JSON(200, gin.H{"request_id": rid})
	})

	// 不传 X-Request-ID，自动生成
	w := httptest.NewRecorder()
	req := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)

	if w.Header().Get("X-Request-ID") == "" {
		t.Error("should have X-Request-ID header")
	}

	// 传入自定义 X-Request-ID
	w = httptest.NewRecorder()
	req = http.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Request-ID", "my-rid")
	r.ServeHTTP(w, req)

	if w.Header().Get("X-Request-ID") != "my-rid" {
		t.Errorf("expected 'my-rid', got %q", w.Header().Get("X-Request-ID"))
	}
}

// ============================
// CORS Tests
// ============================

func TestCORS(t *testing.T) {
	r := setupRouter(CORS())
	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})

	w := httptest.NewRecorder()
	req := http.NewRequest("OPTIONS", "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("OPTIONS status = %d, want 204", w.Code)
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("should have CORS header")
	}
}

// ============================
// RateLimit Tests
// ============================

func TestRateLimit(t *testing.T) {
	limiter := NewIPRateLimiter(1, 1) // 1 req/s, burst 1
	r := setupRouter(RateLimit(limiter))
	r.GET("/test", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true})
	})

	// 第一次请求应该成功
	w := httptest.NewRecorder()
	req := http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("first request status = %d, want 200", w.Code)
	}

	// 第二次请求应该被限流
	w = httptest.NewRecorder()
	req = http.NewRequest("GET", "/test", nil)
	r.ServeHTTP(w, req)
	if w.Code != 429 {
		t.Errorf("second request status = %d, want 429", w.Code)
	}
}

// ============================
// Recovery Tests
// ============================

func TestRecovery(t *testing.T) {
	r := setupRouter(Recovery())
	r.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})

	w := httptest.NewRecorder()
	req := http.NewRequest("GET", "/panic", nil)
	r.ServeHTTP(w, req)

	if w.Code != 500 {
		t.Errorf("panic status = %d, want 500", w.Code)
	}

	var body map[string]any
	json.Unmarshal(w.Body.Bytes(), &body)
	if body["message"] != "internal server error" {
		t.Errorf("body = %v", body)
	}
}

// ============================
// ErrorHandler Tests
// ============================

func TestErrorHandler(t *testing.T) {
	r := setupRouter(ErrorHandler())
	r.GET("/error", func(c *gin.Context) {
		c.Error(NewError(400, "invalid params", nil))
	})

	w := httptest.NewRecorder()
	req := http.NewRequest("GET", "/error", nil)
	r.ServeHTTP(w, req)

	if w.Code != 400 {
		t.Errorf("status = %d, want 400", w.Code)
	}

	var body map[string]any
	json.Unmarshal(w.Body.Bytes(), &body)
	if body["message"] != "invalid params" {
		t.Errorf("body = %v", body)
	}
}

// ============================
// 全链路测试：组合所有中间件
// ============================

func TestFullChain(t *testing.T) {
	limiter := NewIPRateLimiter(100, 100)
	r := setupRouter(
		RequestID(),
		Logger(),
		Recovery(),
		CORS(),
		RateLimit(limiter),
		ErrorHandler(),
	)

	r.GET("/api/test", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"request_id": GetRequestID(c),
			"message":    "hello",
		})
	})

	w := httptest.NewRecorder()
	req := http.NewRequest("GET", "/api/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != 200 {
		t.Errorf("status = %d, want 200", w.Code)
	}
	if w.Header().Get("X-Request-ID") == "" {
		t.Error("should have X-Request-ID")
	}
}
